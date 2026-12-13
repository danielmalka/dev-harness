import { BlockList, isIP } from 'node:net';

const internal = new BlockList();
for (const [net, bits] of [['0.0.0.0', 8], ['10.0.0.0', 8], ['100.64.0.0', 10], ['127.0.0.0', 8], ['169.254.0.0', 16], ['172.16.0.0', 12], ['192.168.0.0', 16]]) {
  internal.addSubnet(net, bits, 'ipv4');
}
internal.addAddress('::1', 'ipv6');
internal.addSubnet('fc00::', 7, 'ipv6');
internal.addSubnet('fe80::', 10, 'ipv6');

// The eight 16-bit groups of an IPv6 address; the URL parser rewrites a dotted tail as hex and compresses "::".
function groupsOf(address) {
  const text = new URL(`http://[${address}]/`).hostname.slice(1, -1);
  const [head, tail] = text.split('::').map((part) => (part ? part.split(':') : []));
  const middle = tail ? Array(8 - head.length - tail.length).fill('0') : [];
  return [...head, ...middle, ...(tail ?? [])].map((group) => parseInt(group, 16));
}

const dotted = (high, low) => [high >> 8, high & 255, low >> 8, low & 255].join('.');

// The IPv4 address a transition format hides inside an IPv6 one, or null: ::a.b.c.d, ::ffff:a.b.c.d,
// ::ffff:0:a.b.c.d (SIIT), 64:ff9b::a.b.c.d (NAT64) and 2002:ab:cd:: (6to4).
function embeddedIPv4(address) {
  const g = groupsOf(address);
  const zeros = (from, to) => g.slice(from, to).every((group) => group === 0);
  if (g[0] === 0x2002) return dotted(g[1], g[2]);
  if (g[0] === 0x64 && g[1] === 0xff9b && zeros(2, 6)) return dotted(g[6], g[7]);
  const translated = zeros(0, 4) && g[4] === 0xffff && g[5] === 0;
  const mapped = zeros(0, 5) && (g[5] === 0xffff || g[5] === 0);
  return translated || mapped ? dotted(g[6], g[7]) : null;
}

function isInternal(address) {
  if (isIP(address) === 4) return internal.check(address, 'ipv4');
  const inner = embeddedIPv4(address);
  return internal.check(address, 'ipv6') || (inner !== null && internal.check(inner, 'ipv4'));
}

// "localhost" and "*.localhost" are loopback by RFC 6761, whatever the resolver says.
const isLocalName = (host) => host === 'localhost' || host.endsWith('.localhost');

export async function assertPublic(url, lookup) {
  const host = new URL(url).hostname.replace(/^\[|\]$/g, '').replace(/\.$/, '');
  if (isLocalName(host)) throw new Error(`blocked host: ${host}`);
  const address = isIP(host) ? host : (await lookup(host)).address;
  if (isInternal(address)) throw new Error(`blocked address: ${address}`);
}
