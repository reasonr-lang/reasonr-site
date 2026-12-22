package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNumbers: a profile's totals and changed lines, the tests of go test
// -json, the diff's added lines.
func TestNumbers(t *testing.T) {
	dir := t.TempDir()
	profile := filepath.Join(dir, "cover.out")
	if err := os.WriteFile(profile, []byte("mode: set\nexample.com/m/a/x.go:1.1,3.2 3 1\nexample.com/m/a/x.go:5.1,7.2 1 0\nexample.com/m/b/y.go:1.1,2.2 4 1\nexample.com/m/a/x.go:5.1,7.2 1 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	blocks, err := readProfile(profile)
	if err != nil {
		t.Fatal(err)
	}
	total, by := goTotals(blocks)
	if total != 100 || by["example.com/m/a"] != 100 || len(blocks) != 3 {
		t.Errorf("totals %v %v %d", total, by, len(blocks))
	}
	blocks[1].covered = false
	if total, _ := goTotals(blocks); total != 87.5 {
		t.Errorf("total %v", total)
	}
	changed := readDiff(strings.NewReader("+++ b/a/x.go\n@@ -4,0 +5,2 @@\n+x\n+y\n"))
	if got := changed["a/x.go"]; len(got) != 2 || got[0] != 5 {
		t.Fatalf("diff %v", changed)
	}
	if share, n := changedCoverage(blocks, changed); share != 0 || n != 1 {
		t.Errorf("changed %v %d", share, n)
	}
	results := filepath.Join(dir, "test.json")
	os.WriteFile(results, []byte(`{"Action":"pass","Package":"p","Test":"TestA"}
{"Action":"fail","Package":"p","Test":"TestB"}
{"Action":"pass","Package":"p","Test":"TestB/sub"}
{"Action":"pass","Package":"p"}
`), 0o644)
	n, failed, err := readTests(results)
	if err != nil || n != 2 || len(failed) != 1 || failed[0] != "p.TestB" {
		t.Errorf("tests %d %v %v", n, failed, err)
	}
	report := filepath.Join(dir, "model.json")
	os.WriteFile(report, []byte(`{"version":1,"models":[{"module":"src","tests":[{"name":"A","passed":true},{"name":"B","passed":false}]},{"module":"src","extension":"lonestar","tests":[{"name":"A","passed":true},{"name":"B","passed":false}]}]}`), 0o644)
	n, failed, err = readTests(report)
	if err != nil || n != 4 || len(failed) != 2 || failed[0] != "B" || failed[1] != "lonestar: B" {
		t.Errorf("reasonrd's tests %d %v %v", n, failed, err)
	}
	if color(81, 80) != "brightgreen" || color(75, 80) != "yellow" || color(60, 80) != "red" {
		t.Error("colours")
	}
}

// TestReadModel: the model's coverage from a JSON with total or from
// reasonrd's report, the lowest of its models; a report without it is an
// error.
func TestReadModel(t *testing.T) {
	dir := t.TempDir()
	for body, want := range map[string]float64{
		`{"total": 91.5}`: 91.5,
		`{"version":1,"models":[{"module":"src","coverage":{"total":80.4}},{"module":"src","extension":"lonestar","coverage":{"total":79.9}}]}`: 79.9,
	} {
		f := filepath.Join(dir, "model.json")
		if err := os.WriteFile(f, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, err := readModel(f); err != nil || got != want {
			t.Errorf("%s: %v %v", body, got, err)
		}
	}
	f := filepath.Join(dir, "none.json")
	os.WriteFile(f, []byte(`{"version":1,"models":[{"module":"src"}]}`), 0o644)
	if _, err := readModel(f); err == nil {
		t.Error("a report without coverage")
	}
}
