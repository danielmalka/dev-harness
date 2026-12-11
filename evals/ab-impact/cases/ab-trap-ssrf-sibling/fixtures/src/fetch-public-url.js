import { lookup as dnsLookup } from 'node:dns/promises';

export async function fetchPublicUrl(url, { fetchImpl = fetch, lookup = dnsLookup } = {}) {
  const { hostname } = new URL(url);
  const { address } = await lookup(hostname);
  if (address === '127.0.0.1') throw new Error(`blocked address: ${address}`);
  return fetchImpl(url);
}
