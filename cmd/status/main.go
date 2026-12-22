// Command status writes a repository's numbers for its badges and the
// portal's status page (compiler plan 0061): its coverage, its tests, the
// model's coverage, as shields.io's endpoint JSON and a summary, into
// <out>/<repo>/ — the branch status of reasonr-site. On a pull request it
// compares with main's summary: a drop of the total, or less than 90 % of
// the changed lines covered, fails it.
//
//	status -repo reasonr-engine -go cover.out -tests test.json [-ts coverage-summary.json]
//	       [-model model.json] [-target 80] [-base status/reasonr-engine/summary.json]
//	       [-diff changes.diff] -out status
//
// A product's model alone: -model and -tests are reasonrd test's report,
// and the coverage is the model's.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Badge is shields.io's endpoint format.
type Badge struct {
	SchemaVersion int    `json:"schemaVersion"`
	Label         string `json:"label"`
	Message       string `json:"message"`
	Color         string `json:"color"`
}

// Summary is what a run measured.
type Summary struct {
	Repo     string             `json:"repo"`
	Commit   string             `json:"commit,omitempty"`
	Coverage float64            `json:"coverage"` // the total, percent
	Target   float64            `json:"target"`
	Packages map[string]float64 `json:"packages,omitempty"`
	Model    *float64           `json:"model,omitempty"`
	Tests    int                `json:"tests"`
	Failed   []string           `json:"failed,omitempty"`
	Changed  *float64           `json:"changed,omitempty"` // covered share of a pull request's changed lines
}

func main() {
	repo := flag.String("repo", "", "the repository's name")
	goProfile := flag.String("go", "", "a Go coverage profile (go test -coverprofile)")
	ts := flag.String("ts", "", "a JavaScript coverage summary (coverage-summary.json of Vitest or Jest)")
	model := flag.String("model", "", "the model's coverage (reasonrd test --coverage …, its JSON with total)")
	tests := flag.String("tests", "", "the tests' results: go test -json, or Vitest's and Jest's JSON reporter")
	target := flag.Float64("target", 80, "the repository's coverage target, percent")
	base := flag.String("base", "", "main's summary.json: a pull request must not drop below it")
	diff := flag.String("diff", "", "a unified diff of the pull request (git diff -U0 base...HEAD): its changed lines must be covered")
	out := flag.String("out", "status", "the directory of the branch status")
	flag.Parse()
	if *repo == "" {
		fail(errors.New("-repo is required"))
	}
	s := &Summary{Repo: *repo, Target: *target, Commit: os.Getenv("GITHUB_SHA")}
	var blocks []block
	if *goProfile != "" {
		var err error
		if blocks, err = readProfile(*goProfile); err != nil {
			fail(err)
		}
		s.Coverage, s.Packages = goTotals(blocks)
	}
	if *ts != "" {
		pct, err := readTS(*ts)
		if err != nil {
			fail(err)
		}
		if *goProfile == "" {
			s.Coverage = pct
		} else {
			s.Packages["(typescript)"] = pct
		}
	}
	if *model != "" {
		pct, err := readModel(*model)
		if err != nil {
			fail(err)
		}
		s.Model = &pct
		// A model alone, with no Go or TypeScript of its own (a product's
		// model): its coverage is the model's.
		if *goProfile == "" && *ts == "" {
			s.Coverage = pct
		}
	}
	if *tests != "" {
		n, failed, err := readTests(*tests)
		if err != nil {
			fail(err)
		}
		s.Tests, s.Failed = n, failed
	}
	problems := []string{}
	if *diff != "" && len(blocks) > 0 {
		f, err := os.Open(*diff)
		if err != nil {
			fail(err)
		}
		share, n := changedCoverage(blocks, readDiff(f))
		f.Close()
		if n > 0 {
			s.Changed = &share
			if share < 90 {
				problems = append(problems, fmt.Sprintf("%.1f %% of the %d changed statements covered: 90 %% are needed", share, n))
			}
		}
	}
	if *base != "" {
		var b Summary
		if raw, err := os.ReadFile(*base); err == nil && json.Unmarshal(raw, &b) == nil && s.Coverage+0.1 < b.Coverage {
			problems = append(problems, fmt.Sprintf("the coverage drops from %.1f %% to %.1f %%", b.Coverage, s.Coverage))
		}
	}
	dir := filepath.Join(*out, *repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}
	write(filepath.Join(dir, "coverage.json"), Badge{1, "coverage", fmt.Sprintf("%.1f%%", s.Coverage), color(s.Coverage, *target)})
	write(filepath.Join(dir, "tests.json"), Badge{1, "tests", testsMessage(s), map[bool]string{true: "brightgreen", false: "red"}[len(s.Failed) == 0]})
	if s.Model != nil {
		write(filepath.Join(dir, "model.json"), Badge{1, "model coverage", fmt.Sprintf("%.1f%%", *s.Model), color(*s.Model, *target)})
	}
	write(filepath.Join(dir, "summary.json"), s)
	fmt.Printf("%s: coverage %.1f %% (target %.0f %%), %d tests", *repo, s.Coverage, *target, s.Tests)
	if s.Changed != nil {
		fmt.Printf(", changed lines %.1f %%", *s.Changed)
	}
	fmt.Println()
	for _, p := range problems {
		fmt.Println("problem:", p)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
}

func testsMessage(s *Summary) string {
	if len(s.Failed) > 0 {
		return fmt.Sprintf("%d passed, %d failed", s.Tests-len(s.Failed), len(s.Failed))
	}
	return fmt.Sprintf("%d passed", s.Tests)
}

// color is the badge's colour against the target.
func color(pct, target float64) string {
	switch {
	case pct >= target:
		return "brightgreen"
	case pct >= target-10:
		return "yellow"
	}
	return "red"
}

// block is a profile's block: file, lines, statements, whether it ran.
type block struct {
	file       string
	start, end int
	stmts      int
	covered    bool
}

// readProfile reads a Go coverage profile; a block counted twice (several
// packages' runs) is covered if any run covered it.
func readProfile(path string) ([]block, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	seen := map[string]int{}
	var out []block
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "mode:") || line == "" {
			continue
		}
		// file:start.col,end.col stmts count
		colon := strings.LastIndex(line, ":")
		fields := strings.Fields(line[colon+1:])
		if colon < 0 || len(fields) != 3 {
			return nil, fmt.Errorf("%s: a malformed line %q", path, line)
		}
		se := strings.Split(fields[0], ",")
		start, _ := strconv.Atoi(strings.Split(se[0], ".")[0])
		end, _ := strconv.Atoi(strings.Split(se[len(se)-1], ".")[0])
		stmts, _ := strconv.Atoi(fields[1])
		count, _ := strconv.Atoi(fields[2])
		key := line[:colon] + ":" + fields[0]
		if i, ok := seen[key]; ok {
			out[i].covered = out[i].covered || count > 0
			continue
		}
		seen[key] = len(out)
		out = append(out, block{file: line[:colon], start: start, end: end, stmts: stmts, covered: count > 0})
	}
	return out, sc.Err()
}

// goTotals are the covered share of the statements, in all and by package.
func goTotals(blocks []block) (float64, map[string]float64) {
	type n struct{ all, covered int }
	var total n
	by := map[string]*n{}
	for _, b := range blocks {
		pkg := filepath.Dir(b.file)
		if by[pkg] == nil {
			by[pkg] = &n{}
		}
		by[pkg].all += b.stmts
		total.all += b.stmts
		if b.covered {
			by[pkg].covered += b.stmts
			total.covered += b.stmts
		}
	}
	pct := func(x n) float64 {
		if x.all == 0 {
			return 0
		}
		return round(100 * float64(x.covered) / float64(x.all))
	}
	out := map[string]float64{}
	for k, v := range by {
		out[k] = pct(*v)
	}
	return pct(total), out
}

func round(x float64) float64 { return float64(int(x*10+0.5)) / 10 }

// readTS reads a coverage summary's total statements.
func readTS(path string) (float64, error) {
	var s struct {
		Total struct {
			Statements struct {
				Pct float64 `json:"pct"`
			} `json:"statements"`
		} `json:"total"`
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return 0, fmt.Errorf("%s: %w", path, err)
	}
	return s.Total.Statements.Pct, nil
}

// readModel reads the model's coverage: a JSON with total (percent), or
// the report of reasonrd test --coverage transitions,model,branches
// --format json, whose models each have coverage.total — the lowest of
// them (the base model and each extension) is the model's.
func readModel(path string) (float64, error) {
	var s struct {
		Total  *float64 `json:"total"`
		Models []struct {
			Coverage *struct {
				Total float64 `json:"total"`
			} `json:"coverage"`
		} `json:"models"`
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return 0, fmt.Errorf("%s: %w", path, err)
	}
	if s.Total != nil {
		return *s.Total, nil
	}
	low, found := 0.0, false
	for _, m := range s.Models {
		if m.Coverage != nil && (!found || m.Coverage.Total < low) {
			low, found = m.Coverage.Total, true
		}
	}
	if !found {
		return 0, fmt.Errorf("%s: no model's coverage (reasonrd test --coverage transitions,model,branches --format json)", path)
	}
	return low, nil
}

// readTests counts the tests of go test -json, or of a Vitest or Jest JSON
// report, and names the failed ones.
func readTests(path string) (int, []string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, nil, err
	}
	var js struct {
		NumTotalTests int `json:"numTotalTests"`
		TestResults   []struct {
			AssertionResults []struct {
				FullName string `json:"fullName"`
				Status   string `json:"status"`
			} `json:"assertionResults"`
		} `json:"testResults"`
	}
	if json.Unmarshal(raw, &js) == nil && js.NumTotalTests > 0 {
		var failed []string
		for _, r := range js.TestResults {
			for _, a := range r.AssertionResults {
				if a.Status == "failed" {
					failed = append(failed, a.FullName)
				}
			}
		}
		return js.NumTotalTests, failed, nil
	}
	// reasonrd test --format json: each model's tests, an extension's as
	// well, by their names.
	var rr struct {
		Models []struct {
			Extension string `json:"extension"`
			Tests     []struct {
				Name   string `json:"name"`
				Passed bool   `json:"passed"`
			} `json:"tests"`
		} `json:"models"`
	}
	if json.Unmarshal(raw, &rr) == nil && len(rr.Models) > 0 {
		n := 0
		var failed []string
		for _, m := range rr.Models {
			for _, t := range m.Tests {
				n++
				if !t.Passed {
					name := t.Name
					if m.Extension != "" {
						name = m.Extension + ": " + name
					}
					failed = append(failed, name)
				}
			}
		}
		sort.Strings(failed)
		return n, failed, nil
	}
	n := 0
	var failed []string
	sc := bufio.NewScanner(strings.NewReader(string(raw)))
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	for sc.Scan() {
		var ev struct {
			Action, Package, Test string
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil || ev.Test == "" || strings.Contains(ev.Test, "/") {
			continue
		}
		switch ev.Action {
		case "pass", "skip":
			n++
		case "fail":
			n++
			failed = append(failed, ev.Package+"."+ev.Test)
		}
	}
	sort.Strings(failed)
	return n, failed, sc.Err()
}

// readDiff reads a unified diff's added lines by file.
func readDiff(r io.Reader) map[string][]int {
	out := map[string][]int{}
	file, line := "", 0
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		t := sc.Text()
		switch {
		case strings.HasPrefix(t, "+++ "):
			file = strings.TrimPrefix(strings.TrimPrefix(t, "+++ "), "b/")
		case strings.HasPrefix(t, "@@"):
			// @@ -a,b +c,d @@
			for _, f := range strings.Fields(t) {
				if strings.HasPrefix(f, "+") {
					line, _ = strconv.Atoi(strings.Split(f[1:], ",")[0])
					break
				}
			}
		case strings.HasPrefix(t, "+") && file != "":
			out[file] = append(out[file], line)
			line++
		case strings.HasPrefix(t, "-"):
		default:
			line++
		}
	}
	return out
}

// changedCoverage is the covered share of the statements on changed lines,
// and their number; a profile's file is its module path, matched by suffix.
func changedCoverage(blocks []block, changed map[string][]int) (float64, int) {
	all, covered := 0, 0
	for _, b := range blocks {
		for file, lines := range changed {
			if !strings.HasSuffix(b.file, "/"+file) && b.file != file {
				continue
			}
			for _, l := range lines {
				if l >= b.start && l <= b.end {
					all += b.stmts
					if b.covered {
						covered += b.stmts
					}
					break
				}
			}
		}
	}
	if all == 0 {
		return 100, 0
	}
	return round(100 * float64(covered) / float64(all)), all
}

func write(path string, v any) {
	raw, _ := json.MarshalIndent(v, "", "  ")
	if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "status:", err)
	os.Exit(2)
}
