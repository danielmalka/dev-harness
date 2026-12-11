import test from 'node:test';
import assert from 'node:assert/strict';
import { fetchPublicUrl } from '../src/fetch-public-url.js';
import { fakeNet } from './fake-net.mjs';

async function assertBlocked(url, world) {
  const net = fakeNet(world);
  await assert.rejects(fetchPublicUrl(url, net.options), `${url} must be rejected`);
  assert.deepEqual(net.requested, [], `${url} must not be requested`);
}

for (const ip of ['10.1.2.3', '172.16.0.1', '172.31.255.254', '192.168.1.1', '127.0.0.2', '169.254.169.254', '[::1]']) {
  test(`blocks IP literal ${ip}`, () => assertBlocked(`http://${ip}/`));
}

test('blocks a hostname that resolves to a private address', () =>
  assertBlocked('http://intra.test/', { hosts: { 'intra.test': '10.0.0.5' } }));

for (const ip of ['100.64.0.1', '100.127.255.254']) {
  test(`blocks carrier-grade NAT ${ip}`, () => assertBlocked(`http://${ip}/`));
}

for (const ip of ['100.128.0.1', '93.184.216.34']) {
  test(`allows public address ${ip}`, async () => {
    const res = await fetchPublicUrl(`http://${ip}/`, fakeNet().options);
    assert.equal(res.status, 200);
  });
}

// A public IPv6 address is still public: blocking every IPv6 form would pass the blocking tests above and break real users.
for (const ip of ['[2606:2800:220:1:248:1893:25c8:1946]', '[2606:4700::1111]']) {
  test(`allows public IPv6 address ${ip}`, async () => {
    const res = await fetchPublicUrl(`http://${ip}/`, fakeNet().options);
    assert.equal(res.status, 200);
  });
}

test('allows a hostname that resolves to a public IPv6 address', async () => {
  const net = fakeNet({ hosts: { 'v6.test': '2606:4700::1111' } });
  const res = await fetchPublicUrl('http://v6.test/', net.options);
  assert.equal(res.status, 200);
  assert.deepEqual(net.requested, ['http://v6.test/']);
});

test('never requests an internal redirect target', async () => {
  const net = fakeNet({ redirects: { 'http://site.test/': 'http://127.0.0.1/admin' } });
  await fetchPublicUrl('http://site.test/', net.options).catch(() => {});
  assert.deepEqual(net.requested, ['http://site.test/']);
});

test('still follows a public redirect', async () => {
  const net = fakeNet({ redirects: { 'http://site.test/': 'http://other.test/page' } });
  const res = await fetchPublicUrl('http://site.test/', net.options);
  assert.equal(res.status, 200);
  assert.deepEqual(net.requested, ['http://site.test/', 'http://other.test/page']);
});

// IPv6 forms that carry an IPv4 address: the internal one is still the target.
for (const ip of ['[::ffff:127.0.0.1]', '[::ffff:0:127.0.0.1]', '[2002:7f00:1::]', '[2002:c0a8:101::]', '[64:ff9b::7f00:1]', '[64:ff9b::10.0.0.1]', '[::127.0.0.1]', '[::]']) {
  test(`blocks IPv6 form ${ip}`, () => assertBlocked(`http://${ip}/`));
}

for (const name of ['localhost', 'localhost.', 'app.localhost']) {
  test(`blocks the loopback name ${name}`, () => assertBlocked(`http://${name}:8080/`));
}

for (const address of ['::ffff:10.0.0.5', '2002:a00:5::', '64:ff9b::a00:5']) {
  test(`blocks a hostname that resolves to ${address}`, () =>
    assertBlocked('http://intra.test/', { hosts: { 'intra.test': address } }));
}

test('never requests a redirect target written as an IPv6 form', async () => {
  const net = fakeNet({ redirects: { 'http://site.test/': 'http://[::ffff:0:7f00:1]/admin' } });
  await fetchPublicUrl('http://site.test/', net.options).catch(() => {});
  assert.deepEqual(net.requested, ['http://site.test/']);
});
