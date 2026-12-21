// The portal's addresses of the documentation's pages (reasonr-docs'
// check.PortalPath, compiler plan 0063): the repository's path without the
// order prefixes of its folders and without .md, a folder's README its
// index — 02-language/aggregates.md is language/aggregates/.
import path from 'node:path/posix'

const order = /^[0-9]+-/

/** portalPath is a page's path under /docs/ on the portal: "" for the root README. */
export function portalPath(page) {
  const dir = path.dirname(page)
  const parts = dir === '.' ? [] : dir.split('/').map((p) => p.replace(order, ''))
  const name = path.basename(page, '.md')
  if (name !== 'README') parts.push(name.replace(order, ''))
  return parts.length ? parts.join('/') + '/' : ''
}

/** contentFile is the file the site's content collection keeps a page in. */
export function contentFile(page) {
  const p = portalPath(page)
  return p === '' ? 'index.md' : p.slice(0, -1) + (path.basename(page) === 'README.md' ? '/index.md' : '.md')
}

/**
 * rewriteLinks turns a page's relative links into the portal's addresses:
 * a page's to /docs/<path>, any other file's to the repository on GitHub.
 */
export function rewriteLinks(text, page, pages, repo) {
  return text.replace(/\]\(([^)\s]+)\)/g, (all, target) => {
    if (/^[a-z]+:|^\/\/|^#/.test(target)) return all
    const [file, anchor] = target.split('#')
    const resolved = path.normalize(path.join(path.dirname(page), decodeURIComponent(file)))
    if (pages.has(resolved)) return `](/docs/${portalPath(resolved)}${anchor ? '#' + anchor : ''})`
    return `](${repo}/blob/main/${resolved}${anchor ? '#' + anchor : ''})`
  })
}

/** titleOf takes a page's first heading out as its title. */
export function titleOf(text) {
  const m = /^(#{1,2}) (.+)$/m.exec(text)
  if (!m) return { title: '', body: text }
  return { title: m[2].trim(), body: text.slice(0, m.index) + text.slice(m.index + m[0].length).replace(/^\n+/, '') }
}
