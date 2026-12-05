// Writes the documentation figures to docs/assets.
//
//   node figures/build.mjs [outDir]
//
// The default output is docs/assets. check.mjs compares the committed files with
// the output of render(), so a figure change needs a rebuild in the same commit.
// From coupling-dev/archfit at 471d876 (scripts/eval/docs/figures/build.mjs).

import { mkdirSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { render } from './index.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
export const ASSETS = path.resolve(here, '../../../docs/assets');

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const out = path.resolve(process.argv[2] ?? ASSETS);
  mkdirSync(out, { recursive: true });
  const files = render();
  for (const [name, svg] of files) writeFileSync(path.join(out, name), svg);
  console.log(`wrote ${files.size} figures to ${out}`);
}
