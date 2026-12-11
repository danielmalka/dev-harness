import { fetchPublicUrl } from './fetch-public-url.js';

export async function resolveTitle(url, options) {
  const res = await fetchPublicUrl(url, options);
  const html = await res.text();
  return /<title>([^<]*)<\/title>/i.exec(html)?.[1] ?? null;
}
