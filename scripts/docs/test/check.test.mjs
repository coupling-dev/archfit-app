import assert from 'node:assert/strict';
import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { missingInboundAnchors, validateMarkdown } from '../check.mjs';

test('reports a missing page, anchor, or figure, and a link out of the repository', async () => {
  const root = await mkdtemp(path.join(os.tmpdir(), 'archfit-app-docs-'));
  try {
    await mkdir(path.join(root, 'docs'));
    await writeFile(path.join(root, 'docs', 'target.md'), '# Present\n');
    const source = [
      '[page](missing.md) [anchor](target.md#absent) [kept](target.md#present) [outside](../../../tmp/private)',
      '',
      '<picture><img src="assets/gone-light.svg" alt="x"></picture>',
    ].join('\n');
    assert.deepEqual(await validateMarkdown(source, 'docs/source.md', root), [
      'docs/source.md:1: link target does not exist: missing.md',
      'docs/source.md:1: anchor does not exist in docs/target.md: #absent',
      'docs/source.md:1: link target escapes the repository: ../../../tmp/private',
      'docs/source.md:3: link target does not exist: assets/gone-light.svg',
    ]);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
});

test('reports an anchor or a page that outside links need', () => {
  const inbound = { 'docs/guide.md': ['kept', 'gone'], 'docs/deleted.md': ['any'] };
  const errors = missingInboundAnchors({ 'docs/guide.md': '# Guide\n\n## Kept\n' }, inbound);
  assert.deepEqual(errors, [
    'docs/guide.md: anchor #gone is gone; the App or another repository links to it',
    'docs/deleted.md: missing; other repositories and the App link to it',
  ]);
});
