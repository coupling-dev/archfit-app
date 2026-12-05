// The figures of docs/operator-guide.md: the release (Release), and the webhook
// secret rotation (Rotate a secret). Facts: .github/workflows/deploy.yaml,
// scripts/deploy/, the webhook queue retries in infra/runtime, and
// ARCHFIT_GITHUB_WEBHOOK_SECRET_PREVIOUS_FILE in internal/app/config.go.

import { Fig, wrap } from './kit.mjs';

const STEPS = [
  { title: 'CI checks', text: 'The full CI workflow runs on the exact source commit.' },
  { title: 'Build', text: 'One image for each commit, deployed by its digest.' },
  { title: 'Worker', text: 'Deploys first, so that its new routes exist.' },
  { title: 'Public canary', text: 'Tag canary, no traffic. GET /ready must answer 200.' },
  { title: 'Promote', text: 'Traffic moves to the exact revisions, never to latest.' },
];

function operatorRelease() {
  const STEP = 2.0;
  const f = new Fig({
    file: 'operator-release',
    title: 'One release of the App, from the source commit to traffic',
    desc: 'Five release steps in a row. 1 The full CI workflow runs on the exact source commit. 2 The build makes one image for each commit, deployed by its digest. 3 The worker deploys first, so that its new routes exist. 4 The public service deploys with the tag canary and no traffic, and GET /ready must answer 200. If it does not, the release stops and removes the canary tag. 5 Traffic moves to the exact revisions, never to latest. Then the post-release checks compare the worker exposure and the queue routing. The release record release.json holds the commit, the image digest, the new revisions, and the revisions that had traffic before.',
    h: 352,
    loop: Math.ceil(0.3 + STEP * (STEPS.length + 1) + 0.4),
  });
  f.stage();
  const W = 170;
  const G = (944 - STEPS.length * W) / (STEPS.length - 1);
  const x = (i) => 28 + i * (W + G);
  const top = 56;
  const H = 128;
  const mid = top + 64;

  f.add(f.text(28, 36, 'ONE RUN OF deploy.yaml ON main', { cls: 'cap' }));
  const legs = [];
  STEPS.forEach((s, i) => {
    f.add(
      f.rect(x(i), top, W, H, 'card'),
      f.badge(x(i) + 24, top + 26, i + 1, 'app'),
      f.text(x(i) + 44, top + 31, s.title, { cls: 't1', maxW: W - 58 }),
      f.lines(x(i) + 14, top + 60, wrap(s.text, W - 28, 't3'), { cls: 't3 mu', lh: 16, maxW: W - 28 }),
    );
    if (i > 0) {
      const pts = [
        [x(i - 1) + W, mid],
        [x(i), mid],
      ];
      f.add(f.arrow(pts, { role: 'app' }));
      legs.push({ pts, t0: 0.3 + STEP * (i - 1) + 1.3, t1: 0.3 + STEP * (i - 1) + 1.9 });
    }
  });

  const below = 220;
  const bh = 86;
  f.add(
    f.rect(28, below, x(2) + W - 28, bh, 'well', { r: 12 }),
    f.text(44, below + 24, 'RELEASE RECORD', { cls: 'cap' }),
    f.rich(
      44,
      below + 46,
      [
        ['m', 'release.json'],
        ['', ': the commit, the image digest, the new revisions,'],
      ],
      {
        cls: 't3',
        maxW: x(2) + W - 60,
      },
    ),
    f.text(44, below + 64, 'and the revisions that had traffic before. A rollback uses them.', {
      cls: 't3',
      maxW: x(2) + W - 60,
    }),
    f.arrow(
      [
        [x(3) + W / 2, top + H],
        [x(3) + W / 2, below],
      ],
      { role: 'bad', dash: true },
    ),
    f.rect(x(3), below, W, bh, 's-bad'),
    f.text(x(3) + 14, below + 24, 'Not ready', { cls: 't2 b k-bad', maxW: W - 28 }),
    f.lines(x(3) + 14, below + 44, wrap('The release stops, and removes the canary tag.', W - 28, 't3'), {
      cls: 't3',
      lh: 16,
      maxW: W - 28,
    }),
    f.arrow(
      [
        [x(4) + W / 2, top + H],
        [x(4) + W / 2, below],
      ],
      { role: 'ok' },
    ),
    f.rect(x(4), below, W, bh, 's-ok'),
    f.text(x(4) + 14, below + 24, 'Post-release checks', { cls: 't2 b k-ok', maxW: W - 28 }),
    f.lines(x(4) + 14, below + 44, wrap('The worker exposure, and the queue routing.', W - 28, 't3'), {
      cls: 't3',
      lh: 16,
      maxW: W - 28,
    }),
    f.text(500, 334, 'A good release ends with Release: released and Post-release checks: passed in the job summary.', {
      cls: 't3 fa',
      anchor: 'middle',
      maxW: 940,
    }),
  );

  STEPS.forEach((_, i) => {
    const t = 0.3 + STEP * i;
    f.add(f.show([[t, t + 1.4]], f.rect(x(i) - 4, top - 4, W + 8, H + 8, 'ring-app', { r: 15 })));
  });
  const last = 0.3 + STEP * STEPS.length;
  f.add(
    f.packet(legs, { role: 'app' }),
    f.packet(
      [
        {
          pts: [
            [x(4) + W / 2, top + H],
            [x(4) + W / 2, below],
          ],
          t0: last - 0.4,
          t1: last + 0.2,
        },
      ],
      {
        role: 'ok',
      },
    ),
    f.show([[last + 0.2, last + 1.6]], f.rect(x(4) - 4, below - 4, W + 8, bh + 8, 'ring-ok', { r: 15 })),
  );
  return f;
}

// ------------------------------------------------------ webhook secret rotation

const PHASES = [
  { title: 'Deploy both', sub: 'new current, old previous' },
  { title: 'Change GitHub', sub: 'in the App settings' },
  { title: 'Wait 2 hours', sub: 'old tasks leave the queue' },
  { title: 'Drop the old', sub: 'deploy, then disable it' },
];

// [label, role, first phase, phase count]
const SIGNS = [
  ['old value', 'mute', 0, 1],
  ['new value', 'app', 1, 3],
];
const ACCEPTS = [
  ['old value', 'mute', 0, 3],
  ['new value', 'app', 0, 4],
];

function operatorRotate() {
  const f = new Fig({
    file: 'operator-rotate',
    title: 'Rotate the webhook secret without a failed delivery',
    desc: 'Four steps of a webhook secret rotation, and the values in use at each step. 1 Deploy both services with the new value as current and the old value as previous: GitHub still signs with the old value, and the App accepts both. 2 Change the secret in the GitHub App settings: GitHub signs with the new value, and the App still accepts both. 3 Wait about 2 hours, while the queue retries tasks signed with the old value. 4 Deploy both services without the previous value, then disable the old version: the App accepts only the new value.',
    h: 348,
  });
  f.stage();
  const X0 = 204;
  const CW = 192;
  const cx = (i) => X0 + i * CW;
  const top = 48;
  const rows = { signs: 166, accepts: [226, 260] };

  f.add(f.text(28, 30, 'WHICH VALUE IS IN USE AT EACH STEP', { cls: 'cap' }));
  PHASES.forEach((p, i) => {
    const x = cx(i);
    f.add(
      f.rect(x, top, CW - 8, 72, 'card'),
      f.badge(x + 22, top + 24, i + 1, 'app'),
      f.text(x + 40, top + 29, p.title, { cls: 't2 b', maxW: CW - 56 }),
      f.text(x + 14, top + 54, p.sub, { cls: 't3 mu', maxW: CW - 36 }),
      f.rect(x, top + 88, CW - 8, 154, 'well'),
    );
  });
  f.add(
    f.text(28, rows.signs + 17, 'GitHub signs with', { cls: 't2 b', maxW: 168 }),
    f.text(28, (rows.accepts[0] + rows.accepts[1]) / 2 + 17, 'The App accepts', { cls: 't2 b', maxW: 168 }),
  );
  const bar = (y, [label, role, from, n]) => f.pill(cx(from) + 8, y, CW * n - 24, 26, label, role, { mono: false });
  SIGNS.forEach((s) => f.add(bar(rows.signs, s)));
  ACCEPTS.forEach((s, i) => f.add(bar(rows.accepts[i], s)));
  f.add(
    f.text(
      500,
      322,
      'The queue retries a task for about 2 hours, so a task signed with the old value can still arrive in step 3.',
      { cls: 't3 fa', anchor: 'middle', maxW: 940 },
    ),
  );
  return f;
}

export default [operatorRelease, operatorRotate];
