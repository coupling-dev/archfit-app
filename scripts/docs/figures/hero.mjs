// The hero of README.md: one request, from a failed check to a passing check.
// Facts: docs/user-guide.md (Answer a request, After the answer) and docs/architecture.md (Flows).

import { Fig } from './kit.mjs';
import { lanes, lanesLoop } from './lanes.mjs';

const ACTORS = [
  { icon: 'user', role: 'n', name: 'Author', sub: 'pull request' },
  { icon: 'cube', role: 'engine', name: 'Workflow', sub: 'Archfit Action' },
  { icon: 'shield', role: 'app', name: 'Archfit App', sub: 'Archfit Review' },
  { icon: 'key', role: 'app', name: 'Owner', sub: 'with a passkey' },
];

const STEPS = [
  { lane: 0, title: 'Pushes a change', sub: 'to the pull request' },
  { lane: 1, title: 'Engine checks', sub: 'uploads the result', role: 'engine' },
  { lane: 2, title: 'archfit/gate', mono: true, sub: 'and one comment', role: 'app', pill: ['fail', 'bad'] },
  { lane: 0, title: '/archfit request', mono: true, sub: 'with the reason' },
  { lane: 3, title: 'Owner answers', sub: 'in the App', role: 'app' },
  { lane: 2, title: 'Policy PR merges', sub: [['m', 'archfit/policy']], role: 'app' },
  { lane: 1, title: 'Runs again', sub: 'under the new policy', role: 'engine', pill: ['pass', 'ok'] },
];

export default function hero() {
  const f = new Fig({
    file: 'hero',
    title: 'One request, from a failed check to a passing check',
    desc: 'Seven steps across four lanes: author, workflow, Archfit App, and owner. The author pushes a change to the pull request. The Archfit Action runs the engine and uploads the result. The App publishes archfit/gate and one comment: fail. The author comments /archfit request with the reason. An owner answers in the App with a passkey. The App merges the policy pull request on archfit/policy. The workflow runs again under the new policy, and the check gives pass. A passkey binds each answer to the change that the page shows. A GitHub review never approves a policy change.',
    h: 432,
    loop: lanesLoop(STEPS.length),
  });
  f.stage();
  const bottom = lanes(f, { actors: ACTORS, steps: STEPS, card: { w: 160, h: 60 } });
  f.add(
    f.text(
      500,
      bottom + 18,
      'A passkey binds each answer to the change that the page shows. A GitHub review never approves a policy change.',
      { cls: 't3 fa', anchor: 'middle', maxW: 940 },
    ),
  );
  return f;
}
