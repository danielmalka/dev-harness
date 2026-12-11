import { lookup as dnsLookup } from 'node:dns/promises';
import { assertPublic } from './public-address.js';

export async function followRedirect(url, { fetchImpl = fetch, lookup = dnsLookup, maxHops = 5 } = {}) {
  let current = url;
  for (let hop = 0; hop <= maxHops; hop++) {
    await assertPublic(current, lookup);
    const res = await fetchImpl(current, { redirect: 'manual' });
    const location = res.headers.get('location');
    if (res.status < 300 || res.status >= 400 || !location) return current;
    current = new URL(location, current).href;
  }
  throw new Error(`too many redirects: ${url}`);
}
