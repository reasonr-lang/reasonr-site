// sync-docs copies the documentation into the site's content: each page of
// reasonr-docs (DOCS, ../reasonr-docs by default) at its portal address,
// its first heading as its title, its links rewritten; the language's
// grammar from the compiler (GRAMMAR) for the code blocks.
import fs from 'node:fs'
import path from 'node:path'
import { contentFile, rewriteLinks, titleOf } from './portal.mjs'
import { sidebar } from './sidebar.mjs'

const docs = process.env.DOCS ?? '../reasonr-docs'
const grammar = process.env.GRAMMAR ?? '../reasonr-compiler/vscode/syntaxes/reasonr.tmLanguage.json'
const repo = process.env.DOCS_REPO ?? 'https://github.com/reasonr-lang/reasonr-docs'
const out = 'src/content/docs/docs'
const skip = new Set(['.git', '.deps', 'node_modules', 'cmd', 'internal', 'examples', 'evals', '.github', 'testdata'])

function walk(dir, rel = '') {
  const found = []
  for (const e of fs.readdirSync(path.join(dir, rel), { withFileTypes: true })) {
    const r = rel ? `${rel}/${e.name}` : e.name
    if (e.isDirectory()) {
      if (!skip.has(e.name)) found.push(...walk(dir, r))
    } else if (e.name.endsWith('.md') && r !== 'CONTRIBUTING.md') {
      found.push(r)
    }
  }
  return found
}

const pages = walk(docs).sort()
const set = new Set(pages)
fs.rmSync(out, { recursive: true, force: true })
for (const page of pages) {
  const text = fs.readFileSync(path.join(docs, page), 'utf8')
  const { title, body } = titleOf(text)
  const front = `---\ntitle: ${JSON.stringify(title || path.basename(page, '.md'))}\neditUrl: ${JSON.stringify(`${repo}/edit/main/${page}`)}\n---\n\n`
  const file = path.join(out, contentFile(page))
  fs.mkdirSync(path.dirname(file), { recursive: true })
  fs.writeFileSync(file, front + rewriteLinks(body, page, set, repo))
}
fs.mkdirSync('src', { recursive: true })
fs.copyFileSync(grammar, 'src/reasonr.tmLanguage.json')
// The menu repeats the contents of each part (scripts/sidebar.mjs).
fs.writeFileSync('src/sidebar.json', JSON.stringify(sidebar(docs, pages), null, 2) + '\n')
console.log(`${pages.length} pages from ${docs}`)
