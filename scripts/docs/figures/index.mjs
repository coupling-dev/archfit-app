// The figure list. Each module returns a Fig; build.mjs writes two files for it.

import architecture from './architecture.mjs';
import docsMap from './docs.mjs';
import hero from './hero.mjs';
import infra from './infra.mjs';
import operatorRelease from './operator.mjs';
import userGuide from './user-guide.mjs';

export const FIGURES = [hero, docsMap, ...userGuide, operatorRelease, ...architecture, ...infra];

export function render() {
  const files = new Map();
  for (const make of FIGURES) {
    const fig = make();
    for (const theme of ['light', 'dark']) files.set(`${fig.file}-${theme}.svg`, fig.svg(theme));
  }
  return files;
}
