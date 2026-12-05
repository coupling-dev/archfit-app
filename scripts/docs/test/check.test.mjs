import assert from 'node:assert/strict';
import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { markdownFindings, missingInboundAnchors, validateMarkdown, walk } from '../check.mjs';

async function withRoot(run) {
  const root = await mkdtemp(path.join(os.tmpdir(), 'archfit-app-docs-'));
  try {
    await run(root);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
}

test('reports malformed YAML and JSON examples', async () => {
  await withRoot(async (root) => {
    const errors = await validateMarkdown('```yaml\na: [\n```\n\n```json\n{bad}\n```', 'README.md', root);
    assert.equal(errors.length, 2);
    assert.match(errors.join('\n'), /README\.md:1:/);
  });
});

test('reports a Mermaid block, because figures replace Mermaid', async () => {
  await withRoot(async (root) => {
    const errors = await validateMarkdown('# Page\n\n```mermaid\nflowchart LR\n  A --> B\n```\n', 'docs/page.md', root);
    assert.deepEqual(errors, ['docs/page.md:3: Mermaid block; draw a figure in scripts/docs/figures instead']);
  });
});

test('reports missing relative files and anchors', async () => {
  await withRoot(async (root) => {
    await mkdir(path.join(root, 'docs'));
    await writeFile(path.join(root, 'docs', 'target.md'), '# Present\n');
    const errors = await validateMarkdown(
      '[file](missing.md) [anchor](target.md#absent) ![image](missing.png) [outside](../../../tmp/private)',
      'docs/source.md',
      root,
    );
    assert.equal(errors.length, 4);
    assert.match(errors.join('\n'), /link target does not exist/);
    assert.match(errors.join('\n'), /anchor does not exist/);
    assert.match(errors.join('\n'), /link target escapes the repository/);
  });
});

test('reports missing files named in raw HTML pictures', async () => {
  await withRoot(async (root) => {
    await mkdir(path.join(root, 'docs'));
    await writeFile(path.join(root, 'docs', 'there.svg'), '<svg/>');
    const html =
      '<p align="center">\n  <picture>\n    <source media="(prefers-color-scheme: dark)" srcset="there.svg">\n    <img src="gone.svg" alt="x">\n  </picture>\n</p>\n\nInline <img src="also-gone.svg" alt="y"> and <img src="https://example.com/a.svg" alt="z">.';
    const errors = await validateMarkdown(html, 'docs/source.md', root);
    assert.equal(errors.length, 2);
    assert.match(errors.join('\n'), /docs\/source\.md:4: link target does not exist: gone\.svg/);
    assert.match(errors.join('\n'), /also-gone\.svg/);
  });
});

test('uses unique GitHub heading slugs, including inline code', async () => {
  await withRoot(async (root) => {
    const errors = await validateMarkdown(
      '# API `<x>`\n\n[valid](#api-x) [second](#api-x-1)\n\n# API `<x>`',
      'README.md',
      root,
    );
    assert.deepEqual(errors, []);
  });
});

test('resolves self anchors from nested Markdown files and accepts folder links', async () => {
  await withRoot(async (root) => {
    await mkdir(path.join(root, 'docs', 'nested'), { recursive: true });
    await mkdir(path.join(root, 'docs', 'reference'));
    const source =
      '# Page\n\n<a id="custom-anchor"></a>\n\n[self](#page) [html](#custom-anchor) [folder](../reference/)';
    const errors = await validateMarkdown(source, 'docs/nested/page.md', root);
    assert.deepEqual(errors, []);
  });
});

test('does not treat links inside code as links', async () => {
  await withRoot(async (root) => {
    const errors = await validateMarkdown(
      '`[inline](missing.md)`\n\n```md\n[block](missing.md)\n```',
      'README.md',
      root,
    );
    assert.deepEqual(errors, []);
  });
});

test('reports an anchor or a page that outside links need', () => {
  const inbound = { 'docs/guide.md': ['kept', 'gone'], 'docs/deleted.md': ['any'] };
  const errors = missingInboundAnchors({ 'docs/guide.md': '# Guide\n\n## Kept\n' }, inbound);
  assert.deepEqual(errors, [
    'docs/guide.md: anchor #gone is gone; the App or another repository links to it',
    'docs/deleted.md: missing; other repositories and the App link to it',
  ]);
});

test('reports Markdown style violations', async () => {
  const findings = await markdownFindings({ 'docs/bad.md': '#Bad\n' }, {});
  assert.ok(findings.some((finding) => finding.includes('MD018')));
});

test('fails when a documentation directory cannot be read', async () => {
  await withRoot(async (root) => {
    const denied = Object.assign(new Error('permission denied'), { code: 'EACCES' });
    await assert.rejects(
      walk(root, () => true, {
        readDirectory: async () => {
          throw denied;
        },
      }),
      /permission denied/,
    );
  });
});
