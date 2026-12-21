# reasonr.dev

The site of ReasonR: the landing page, the portal of the documentation and the repositories' status.

- **The portal** (`/docs/`) is [Astro Starlight](https://starlight.astro.build) over [reasonr-docs](https://github.com/reasonr-lang/reasonr-docs) as it is: `scripts/sync-docs.mjs` copies each page to its address — the repository's path without the folders' order prefixes and without `.md` (`02-language/aggregates.md` is `/docs/language/aggregates/`), the page's first heading its title, its links rewritten — and the language's grammar from the compiler highlights the code. The search is Pagefind's, static.
- **The landing page** is `src/pages/index.astro`; **the status page** `src/pages/status.astro` shows every repository's badges.
- **The status** (`cmd/status`): each repository's CI writes its coverage, its tests and its model's coverage as [shields.io endpoint](https://shields.io/badges/endpoint-badge) JSON to this repository's branch `status`, `<repo>/coverage.json`; on a pull request it fails a drop of the coverage against main's or less than 90 % of the changed lines covered.

```sh
npm ci
DOCS=../reasonr-docs GRAMMAR=../reasonr-compiler/vscode/syntaxes/reasonr.tmLanguage.json npm run dev
go test ./...
```

The workflow `pages` builds the site from a ref of the documentation (a release's tag) and deploys it to GitHub Pages.
