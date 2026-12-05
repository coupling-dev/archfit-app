// Adapted from coupling-dev/archfit at 471d876 (scripts/eval/docs/test/figures.test.mjs).

import assert from 'node:assert/strict';
import { readFile, readdir } from 'node:fs/promises';
import path from 'node:path';
import test from 'node:test';
import { ASSETS } from '../figures/build.mjs';
import { FIGURES, render } from '../figures/index.mjs';

const figures = render();
const repoRoot = path.resolve(ASSETS, '../..');
const REBUILD = 'run: npm --prefix scripts/docs run figures';

test('the figures in docs/assets equal the generator output', async () => {
  for (const [name, svg] of figures) {
    let committed;
    try {
      committed = await readFile(path.join(ASSETS, name), 'utf8');
    } catch {
      assert.fail(`${name} is missing; ${REBUILD}`);
    }
    assert.equal(committed, svg, `${name} is stale; ${REBUILD}`);
  }
});

test('docs/assets holds only the figures that the generator writes', async () => {
  const onDisk = (await readdir(ASSETS)).filter((name) => name.endsWith('.svg'));
  assert.deepEqual(onDisk.sort(), [...figures.keys()].sort());
});

test('every figure has a light and a dark file', () => {
  for (const name of figures.keys()) {
    const twin = name.endsWith('-light.svg')
      ? name.replace(/-light\.svg$/, '-dark.svg')
      : name.replace(/-dark\.svg$/, '-light.svg');
    assert.ok(figures.has(twin), `${name} has no twin ${twin}`);
  }
});

test('a figure is self-contained, described, and still under reduced motion', () => {
  for (const [name, svg] of figures) {
    assert.match(svg, /<title id="t">[^<]+<\/title>/, `${name}: no title`);
    assert.match(svg, /<desc id="d">[^<]{80,}<\/desc>/, `${name}: no description`);
    assert.match(svg, /prefers-reduced-motion:\s*reduce/, `${name}: no reduced-motion rule`);
    assert.doesNotMatch(
      svg,
      /<script|<foreignObject|<image|@import|href="https?:|url\(["']?https?:/i,
      `${name}: loads outside content or runs code`,
    );
  }
});

const attr = (text) => text.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;');

async function figureUses() {
  const docs = [
    'README.md',
    'infra/README.md',
    ...(await readdir(path.join(repoRoot, 'docs')))
      .filter((name) => name.endsWith('.md'))
      .map((name) => `docs/${name}`),
  ];
  const uses = [];
  for (const doc of docs) {
    const source = await readFile(path.join(repoRoot, doc), 'utf8');
    for (const match of source.matchAll(
      /<img src="(?:\.\.\/)*(?:docs\/)?assets\/([a-z0-9-]+)-light\.svg" alt="([^"]*)"/g,
    )) {
      uses.push({ doc, name: match[1], alt: match[2] });
    }
  }
  return uses;
}

test('the alt text of a figure in the docs is the description of the figure', async () => {
  const described = new Map(FIGURES.map((make) => [make().file, make().desc]));
  for (const { doc, name, alt } of await figureUses()) {
    assert.ok(described.has(name), `${doc}: ${name} is not a generated figure`);
    assert.equal(alt, attr(described.get(name)), `${doc}: the alt text of ${name} differs from its description`);
  }
});

test('every generated figure appears in a document', async () => {
  const used = new Set((await figureUses()).map(({ name }) => name));
  for (const make of FIGURES) assert.ok(used.has(make().file), `${make().file} appears in no document`);
});
