// reasonr.dev (compiler plan 0063): the landing page at /, the
// documentation's portal at /docs/ (Starlight over reasonr-docs, synced by
// scripts/sync-docs.mjs), the repositories' status at /status/.
import { defineConfig } from 'astro/config'
import starlight from '@astrojs/starlight'
import fs from 'node:fs'

const grammar = JSON.parse(fs.readFileSync('./src/reasonr.tmLanguage.json', 'utf8'))

export default defineConfig({
  site: 'https://reasonr.dev',
  integrations: [
    starlight({
      title: 'ReasonR',
      description: 'A language for the business logic of a product: the model is the single source of the system.',
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/reasonr-lang' }],
      expressiveCode: {
        shiki: { langs: [{ ...grammar, name: 'reasonr', aliases: ['rr'] }] },
      },
      sidebar: [
        { label: 'Getting started', items: [{ autogenerate: { directory: 'docs/getting-started' } }] },
        { label: 'The language', items: [{ autogenerate: { directory: 'docs/language' } }] },
        { label: 'The engine', items: [{ autogenerate: { directory: 'docs/engine' } }] },
        { label: 'The tools', items: [{ autogenerate: { directory: 'docs/tools' } }] },
        { label: 'The modules', items: [{ autogenerate: { directory: 'docs/modules' } }] },
        { label: 'The specification', collapsed: true, items: [{ autogenerate: { directory: 'docs/specification' } }] },
        { label: 'Why', collapsed: true, items: [{ autogenerate: { directory: 'docs/why' } }] },
        { label: 'The guide', collapsed: true, items: [{ autogenerate: { directory: 'docs/guide' } }] },
      ],
    }),
  ],
})
