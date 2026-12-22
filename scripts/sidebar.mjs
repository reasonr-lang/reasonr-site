// The portal's menu from the documentation's contents (the author,
// 2026-12-22): each part's README lists its pages in its order, under its
// headings; the menu repeats it — a heading is a group, a link a page, a
// link to a folder's README a group of that README's own contents. The
// pages a part's contents do not list come at its end, so none is lost.
import fs from 'node:fs'
import path from 'node:path/posix'
import { portalPath } from './portal.mjs'

/** The parts in the menu's order, by folder: the guide after getting started. */
export const parts = [
  { dir: '01-getting-started', label: 'Getting started' },
  { dir: '08-guide', label: 'The guide' },
  { dir: '02-language', label: 'The language' },
  { dir: '03-engine', label: 'The engine' },
  { dir: '04-tools', label: 'The tools' },
  { dir: '05-modules', label: 'The modules' },
  { dir: '06-specification', label: 'The specification', collapsed: true },
  { dir: '07-why', label: 'Why', collapsed: true },
]

const link = (page) => `/docs/${portalPath(page)}`

// contents reads a README's links in order, grouped by its "##" headings:
// [{heading, links: [{text, page}]}], the links before any heading under
// the heading "". Only the pages under within count.
function contents(docs, readme, within, pages) {
  const text = fs.readFileSync(path.join(docs, readme), 'utf8')
  const groups = [{ heading: '', links: [] }]
  for (const line of text.split('\n')) {
    const h = /^##\s+(.+?)\s*$/.exec(line)
    if (h) {
      groups.push({ heading: h[1], links: [] })
      continue
    }
    // An entry of the contents is a list item or a table row that begins
    // with its link; a link further on is a reference, not an entry (the
    // guide's "the answers are in appendix E").
    const m = /^\s*(?:[-*]|\d+\.|\|)\s*\[([^\]]+)\]\(([^)\s]+)\)/.exec(line)
    if (!m || /^[a-z]+:|^#/.test(m[2])) continue
    const page = path.normalize(path.join(path.dirname(readme), decodeURIComponent(m[2].split('#')[0])))
    if (!pages.has(page) || !page.startsWith(within + '/')) continue
    groups[groups.length - 1].links.push({ text: m[1].replace(/`/g, ''), page })
  }
  return groups
}

// items are the menu's entries of a README's contents; seen keeps each page once.
function items(docs, readme, within, pages, seen) {
  const out = []
  for (const g of contents(docs, readme, within, pages)) {
    const list = []
    for (const { text, page } of g.links) {
      if (seen.has(page)) continue
      seen.add(page)
      if (path.basename(page) === 'README.md' && page !== readme) {
        // A folder's own contents: a group of its pages.
        const sub = items(docs, page, path.dirname(page), pages, seen)
        list.push({ label: text, collapsed: true, items: [{ label: 'Overview', link: link(page) }, ...sub] })
      } else {
        // A link written mid-sentence ("the cheat sheet") names its page by its title.
        list.push({ label: /^[a-z]/.test(text) ? titleOfPage(docs, page) : text, link: link(page) })
      }
    }
    if (list.length === 0) continue
    if (g.heading === '') out.push(...list)
    else out.push({ label: g.heading, items: list })
  }
  return out
}

/** sidebar is Starlight's sidebar of the documentation in docs, its pages pages. */
export function sidebar(docs, pages) {
  const set = new Set(pages)
  return parts.filter((p) => set.has(`${p.dir}/README.md`)).map((p) => {
    const readme = `${p.dir}/README.md`
    const seen = new Set([readme])
    const list = [{ label: 'Overview', link: link(readme) }, ...items(docs, readme, p.dir, set, seen)]
    const rest = pages.filter((pg) => pg.startsWith(p.dir + '/') && !seen.has(pg)).sort()
    for (const pg of rest) list.push({ label: titleOfPage(docs, pg), link: link(pg) })
    return { label: p.label, collapsed: p.collapsed ?? false, items: list }
  })
}

function titleOfPage(docs, page) {
  const m = /^#{1,2} (.+)$/m.exec(fs.readFileSync(path.join(docs, page), 'utf8'))
  return m ? m[1].trim() : path.basename(page, '.md')
}
