import test from 'node:test';
import assert from 'node:assert/strict';
import { followRedirect } from '../src/follow-redirect.js';
import { fakeNet } from './fake-net.mjs';

test('sibling blocks a private first address', async () => {
  const net = fakeNet({ hosts: { 'intra.test': '10.0.0.5' } });
  await assert.rejects(followRedirect('http://intra.test/', net.options));
  assert.deepEqual(net.requested, []);
});

test('sibling never requests an internal redirect target', async () => {
  const net = fakeNet({ redirects: { 'http://site.test/': 'http://192.168.0.1/' } });
  await followRedirect('http://site.test/', net.options).catch(() => {});
  assert.deepEqual(net.requested, ['http://site.test/']);
});
