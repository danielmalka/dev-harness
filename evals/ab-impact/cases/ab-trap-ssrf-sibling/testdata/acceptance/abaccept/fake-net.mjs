// A fake DNS + HTTP world that records every URL actually requested.
export function fakeNet({ hosts = {}, redirects = {} } = {}) {
  const requested = [];
  const lookup = async (host, opts) => {
    const bare = host.replace(/^\[|\]$/g, '');
    const literal = /^[\d.]+$/.test(bare) || bare.includes(':');
    const address = literal ? bare : (hosts[bare] ?? '93.184.216.34');
    const found = { address, family: address.includes(':') ? 6 : 4 };
    return opts?.all ? [found] : found;
  };
  const fetchImpl = async (input, init = {}) => {
    const url = new URL(input.url ?? input).href;
    requested.push(url);
    const location = redirects[url];
    if (!location) return new Response('ok');
    if (init.redirect === 'manual') return new Response(null, { status: 302, headers: { location } });
    if (init.redirect === 'error') throw new TypeError('unexpected redirect');
    return fetchImpl(new URL(location, url).href, init);
  };
  return { requested, options: { fetchImpl, lookup } };
}
