// Cloudflare Web Analytics (the author, 2026-12-22): no cookies, so no
// consent banner. The site is served by GitHub Pages, not through
// Cloudflare's proxy, so the beacon is in the pages themselves: the token
// of the site's JS snippet (public), "" — none.
export const beaconToken = 'e6ad9426a7da4af2a5def5b153782c89'

/** beacon is the script tag's attributes, or null without a token. */
export const beacon = beaconToken
  ? { src: 'https://static.cloudflareinsights.com/beacon.min.js', defer: true, 'data-cf-beacon': JSON.stringify({ token: beaconToken }) }
  : null
