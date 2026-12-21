import { test } from 'node:test'
import assert from 'node:assert/strict'
import { contentFile, portalPath, rewriteLinks, titleOf } from './portal.mjs'

test('a page on the portal', () => {
  assert.equal(portalPath('README.md'), '')
  assert.equal(portalPath('02-language/aggregates.md'), 'language/aggregates/')
  assert.equal(portalPath('08-guide/0-start/1-product-engineer.md'), 'guide/start/product-engineer/')
  assert.equal(portalPath('02-language/README.md'), 'language/')
  assert.equal(contentFile('README.md'), 'index.md')
  assert.equal(contentFile('02-language/README.md'), 'language/index.md')
  assert.equal(contentFile('02-language/aggregates.md'), 'language/aggregates.md')
})

test('the links and the title', () => {
  const pages = new Set(['02-language/aggregates.md', '02-language/commands.md'])
  const out = rewriteLinks('[a](commands.md#x) [b](../examples/clinic/README.md) [c](https://x.dev) [d](#here)', '02-language/aggregates.md', pages, 'https://github.com/o/reasonr-docs')
  assert.equal(out, '[a](/docs/language/commands/#x) [b](https://github.com/o/reasonr-docs/blob/main/examples/clinic/README.md) [c](https://x.dev) [d](#here)')
  assert.deepEqual(titleOf('# Aggregates\n\nText'), { title: 'Aggregates', body: 'Text' })
})
