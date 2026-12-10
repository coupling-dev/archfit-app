// The figure list. Each module returns a Fig; build.mjs writes two files for it.

import architecture from './architecture.mjs';
import hero from './hero.mjs';
import infra from './infra.mjs';
import onboarding from './onboarding.mjs';
import operator from './operator.mjs';
import { system } from './system.mjs';
import trustChain from './trust-chain.mjs';
import userGuide from './user-guide.mjs';

// The vendored system figure marks the App's part.
const systemApp = () => system('app');

export const FIGURES = [hero, systemApp, onboarding, trustChain, ...userGuide, ...operator, ...architecture, ...infra];

export function render() {
  const files = new Map();
  for (const make of FIGURES) {
    const fig = make();
    for (const theme of ['light', 'dark']) files.set(`${fig.file}-${theme}.svg`, fig.svg(theme));
  }
  return files;
}
