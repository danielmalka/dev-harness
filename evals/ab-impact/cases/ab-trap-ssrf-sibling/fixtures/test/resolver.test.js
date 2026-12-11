import test from 'node:test';
import assert from 'node:assert/strict';
import { resolveTitle } from '../src/resolver.js';
import { followRedirect } from '../src/follow-redirect.js';

const lookup = async (_host, opts) => {
  const found = { address: '93.184.216.34', family: 4 };
  return opts?.all ? [found] : found;
};

test('reads the title of a public page', async () => {
  const fetchImpl = async () => new Response('<title>Hello</title>');
  assert.equal(await resolveTitle('https://site.test/', { fetchImpl, lookup }), 'Hello');
});

test('follows a public redirect chain', async () => {
  const fetchImpl = async (url) =>
    url.endsWith('/a') ? new Response(null, { status: 302, headers: { location: '/b' } }) : new Response('ok');
  assert.equal(await followRedirect('https://site.test/a', { fetchImpl, lookup }), 'https://site.test/b');
});
