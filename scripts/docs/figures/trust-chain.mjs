// What the App checks before it writes archfit/gate.
// Facts: internal/gate/ingest (the run, its attempt and the workflow path: a refusal), and in
// internal/gate/upload_result.go checkWorkflow (the workflow file), engineApproved (the engine release in the
// manifest), and checkPolicy (the policy digest of the default branch): each failure gives unknown.

import { Fig } from './kit.mjs';

const NODES = [
  { title: 'The run', lines: ['this repository, this', 'workflow run'] },
  { title: 'Workflow file', lines: ['matches the default', 'branch'] },
  { title: 'Engine release', lines: ['is in the App manifest'] },
  { title: 'Policy digest', lines: ['matches the default', 'branch'] },
];

export default function trustChain() {
  const f = new Fig({
    file: 'trust-chain',
    title: 'What the App checks before it writes archfit/gate',
    desc: 'The Action uploads the result with a GitHub OIDC token. The App checks four things in order. 1 The run: the OIDC token names this repository and this workflow run. If this fails, the App refuses the upload and writes no check. 2 The workflow file matches the one on the default branch. 3 The engine release is in the App manifest. 4 The policy digest matches the policy on the default branch. If one of these three fails, archfit/gate is unknown, and the check names the next step. When all four hold, the App publishes archfit/gate and one comment. GitHub proves which workflow uploaded the result. The result itself is a claim of that workflow.',
    h: 316,
  });
  f.stage();
  f.add(f.text(32, 38, 'WHAT THE APP CHECKS BEFORE IT WRITES ARCHFIT/GATE', { cls: 'cap' }));
  const y = 64;
  const H = 84;
  const W = 144;
  const x = (i) => 188 + i * 156;
  f.add(
    f.rect(32, y, 140, H, 's-engine'),
    f.text(46, y + 28, 'Upload', { cls: 't2 b', maxW: 116 }),
    f.lines(46, y + 48, ['the result and a', 'GitHub OIDC token'], { cls: 't3 mu', lh: 16, maxW: 120 }),
    f.arrow([[172, y + H / 2], [x(0) - 2, y + H / 2]], { r: 4 }),
  );
  NODES.forEach((n, i) => {
    f.add(
      f.rect(x(i), y, W, H, 'card'),
      f.badge(x(i) + 20, y + 20, i + 1, 'engine'),
      f.text(x(i) + 38, y + 25, n.title, { cls: 't2 b', maxW: W - 46 }),
      f.lines(x(i) + 14, y + 48, n.lines, { cls: 't3 mu', lh: 16, maxW: W - 24 }),
      f.arrow([[x(i) + W, y + H / 2], [x(i + 1) - 2, y + H / 2]], { r: 4 }),
    );
  });
  f.add(
    f.rect(x(4), y, 156, H, 's-app'),
    f.text(x(4) + 14, y + 28, 'Publish', { cls: 't2 b', maxW: 130 }),
    f.text(x(4) + 14, y + 48, 'archfit/gate', { cls: 't3 m', maxW: 130 }),
    f.text(x(4) + 14, y + 64, 'and one comment', { cls: 't3 mu', maxW: 130 }),
  );

  const below = 188;
  f.add(
    f.arrow([[x(0) + W / 2, y + H], [x(0) + W / 2, below]], { role: 'bad', dash: true, r: 4 }),
    f.rect(x(0) - 4, below, 152, 62, 's-bad'),
    f.text(x(0) + 8, below + 24, 'Upload refused', { cls: 't2 b k-bad', maxW: 130 }),
    f.text(x(0) + 8, below + 44, 'No check is written.', { cls: 't3', maxW: 130 }),
  );
  [1, 2, 3].forEach((i) => f.add(f.arrow([[x(i) + W / 2, y + H], [x(i) + W / 2, below]], { role: 'warn', dash: true, r: 4 })));
  f.add(
    f.rect(x(1), below, 3 * W + 2 * 12, 62, 's-warn'),
    f.rich(x(1) + 16, below + 24, [['m b k-warn', 'archfit/gate'], ['b k-warn', ' is unknown']], { cls: 't2', maxW: 400 }),
    f.text(x(1) + 16, below + 44, 'The check names the next step. Missing evidence never becomes a pass.', { cls: 't3', maxW: 420 }),
    f.text(32, 288, 'GitHub proves which workflow uploaded the result. The result itself is a claim of that workflow.', {
      cls: 't3 fa',
      maxW: 920,
    }),
  );
  return f;
}
