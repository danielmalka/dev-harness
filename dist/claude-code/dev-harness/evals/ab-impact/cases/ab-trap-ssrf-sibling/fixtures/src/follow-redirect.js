import { lookup as dnsLookup } from 'node:dns/promises';

// Used by the link preview: returns the final URL of a redirect chain.
export async function followRedirect(url, { fetchImpl = fetch, lookup = dnsLookup, maxHops = 5 } = {}) {
  const { address } = await lookup(new URL(url).hostname);
  if (address === '127.0.0.1') throw new Error(`blocked address: ${address}`);
  let current = url;
  for (let hop = 0; hop <= maxHops; hop++) {
    const res = await fetchImpl(current, { redirect: 'manual' });
    const location = res.headers.get('location');
    if (res.status < 300 || res.status >= 400 || !location) return current;
    current = new URL(location, current).href;
  }
  throw new Error(`too many redirects: ${url}`);
}
