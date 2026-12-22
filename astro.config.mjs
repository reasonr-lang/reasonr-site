// reasonr.dev (compiler plan 0063): the landing page at /, the
// documentation's portal at /docs/ (Starlight over reasonr-docs, synced by
// scripts/sync-docs.mjs), the repositories' status at /status/.
import { defineConfig } from 'astro/config'
import starlight from '@astrojs/starlight'
import fs from 'node:fs'
import { beacon } from './src/analytics.mjs'

const grammar = JSON.parse(fs.readFileSync('./src/reasonr.tmLanguage.json', 'utf8'))
const sidebar = JSON.parse(fs.readFileSync('./src/sidebar.json', 'utf8'))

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
      // The menu repeats the contents of each part: scripts/sidebar.mjs, written by sync-docs.
      sidebar,
      // Cloudflare Web Analytics on every page of the portal (src/analytics.mjs).
      head: beacon ? [{ tag: 'script', attrs: beacon }] : [],
    }),
  ],
})
