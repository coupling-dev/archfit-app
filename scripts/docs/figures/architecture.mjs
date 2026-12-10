// The figures of docs/architecture.md. Facts: internal/app (roles and routes),
// internal/queue/cloudtasks, internal/gate/ingest, internal/gate/upload_result.go,
// and infra/runtime (ingress, invoker check, and queue routes).

import { Fig } from './kit.mjs';
import { lanes, lanesLoop } from './lanes.mjs';

// ------------------------------------------------------------- system context

function context() {
  const f = new Fig({
    file: 'architecture-context',
    title: 'The hosted App, and how each caller proves who it is',
    desc: 'The components of the hosted App, and how each caller proves who it is. GitHub sends webhooks with the webhook signature, and report uploads with an Actions OIDC token, to the public service. Browsers reach the UI there after OAuth sign-in, and an owner approval needs a passkey. The public service puts each webhook into the webhook queue as two tasks. An operator adds grants through the operator queue, and Cloud Scheduler calls the hourly sweep. The worker has internal ingress only, and each call to it carries an OIDC token of the invoker account. Both services call the GitHub API with an installation token. Each service reaches Firestore, Secret Manager, and Cloud Logging with its own service account, and no keys. The state holds no source code and no reports.',
    h: 476,
    loop: 10,
  });
  f.stage();

  const P = { x: 446, y: 48, w: 220, h: 160 };
  const K = { x: 446, y: 300, w: 220, h: 150 };
  const service = (s, icon, name, role, lines) => [
    f.rect(s.x, s.y, s.w, s.h, 's-app', { r: 14 }),
    f.rect(s.x + 14, s.y + 14, 36, 36, 'card', { r: 9 }),
    f.icon(icon, s.x + 22, s.y + 22, 20, 'app'),
    f.text(s.x + 62, s.y + 30, name, { cls: 't2 b m', maxW: s.w - 74 }),
    f.text(s.x + 62, s.y + 47, role, { cls: 't3 mu', maxW: s.w - 74 }),
    f.lines(s.x + 14, s.y + 80, lines, { cls: 't3', lh: 17, maxW: s.w - 28 }),
    f.chip(s.x + 14, s.y + s.h - 36, 'GitHub API: installation token', { role: 'app' }).svg,
  ];

  const pHook = [
    [198, 78],
    [P.x, 78],
  ];
  // the queue column: Cloud Tasks queues and Cloud Scheduler
  const Q = { x: 224, w: 178 };
  const qEnd = Q.x + Q.w;
  const pQueue = [
    [470, P.y + P.h],
    [470, 236],
    [qEnd, 236],
  ];
  const pTask = [
    [qEnd, 256],
    [424, 256],
    [424, 326],
    [K.x, 326],
  ];
  const pUploadState = [
    [P.x + P.w, 170],
    [716, 170],
  ];
  const pSweep = [
    [qEnd, 424],
    [K.x, 424],
  ];

  f.add(
    f.text(28, 30, 'ONE IMAGE, TWO ROLES: public AND worker', { cls: 'cap' }),
    // arrows first, so the cards and chips sit on top
    f.arrow(pHook, { role: 'engine' }),
    f.arrow([
      [198, 180],
      [P.x, 180],
    ]),
    f.arrow(pQueue, { role: 'app' }),
    f.arrow(pTask, { role: 'app' }),
    f.arrow([
      [198, 344],
      [Q.x, 344],
    ]),
    f.arrow([
      [qEnd, 344],
      [K.x, 344],
    ]),
    f.arrow(pSweep),
    f.arrow(pUploadState),
    f.arrow([
      [K.x + K.w, 340],
      [716, 340],
    ]),
    f.chip(322, 66, 'webhooks, uploads', { role: 'engine', center: true }).svg,
    f.chip(322, 168, 'UI', { center: true }).svg,
    f.text(322, 108, 'webhook signature, Actions OIDC', { cls: 't3 mu', anchor: 'middle', maxW: 236 }),
    f.text(322, 210, 'OAuth sign-in, passkey', { cls: 't3 mu', anchor: 'middle', maxW: 236 }),
    f.node(28, 40, 170, 76, { icon: 'pr', title: 'GitHub', sub: 'Actions OIDC, API' }),
    f.node(28, 150, 170, 60, { icon: 'user', title: 'Browser', sub: 'owners, admins' }),
    f.node(28, 318, 170, 52, { icon: 'key', title: 'Operator', sub: 'grants' }),
    f.node(Q.x, 220, Q.w, 52, { icon: 'funnel', role: 'app', title: 'Webhook queue', sub: 'Cloud Tasks' }),
    f.node(Q.x, 318, Q.w, 52, { icon: 'funnel', title: 'Operator queue', sub: 'Cloud Tasks' }),
    f.node(Q.x, 398, Q.w, 52, { icon: 'clock', title: 'Scheduler', sub: 'every hour' }),
    service(P, 'shield', 'archfit-public', 'internet-facing', [
      'Verifies webhooks.',
      'Admits report uploads.',
      'Serves the UI.',
    ]),
    service(K, 'gear', 'archfit-worker', 'internal, OIDC only', [
      'Gate and control work.',
      'Grants. The hourly sweep.',
    ]),
    f.rect(716, 48, 256, 402, 'well', { r: 14 }),
    f.text(732, 74, 'SHARED BY BOTH SERVICES', { cls: 'cap' }),
    f.node(730, 96, 228, 60, { icon: 'db', title: 'Firestore', sub: 'the state of each installation' }),
    f.node(730, 196, 228, 60, { icon: 'lock', title: 'Secret Manager', sub: 'the secrets of each role' }),
    f.node(730, 296, 228, 60, { icon: 'doc', title: 'Cloud Logging', sub: 'JSON lines, no content' }),
    f.lines(744, 398, ['Own service accounts, no keys.', 'No source code and no reports.'], {
      cls: 't3 mu',
      lh: 17,
      maxW: 214,
    }),
  );

  const ring = (s, wins) => f.show(wins, f.rect(s.x - 4, s.y - 4, s.w + 8, s.h + 8, 'ring-app', { r: 17 }));
  f.add(
    f.packet(
      [
        { pts: pHook, t0: 0.3, t1: 1.2 },
        { pts: pQueue, t0: 1.5, t1: 2.2 },
        { pts: pTask, t0: 2.4, t1: 3.2 },
      ],
      { role: 'app' },
    ),
    ring(K, [[3.2, 4.6]]),
    f.packet(
      [
        { pts: pHook, t0: 5.0, t1: 5.9 },
        { pts: pUploadState, t0: 6.2, t1: 6.8 },
      ],
      { role: 'engine' },
    ),
    ring(P, [[5.9, 6.9]]),
    f.packet([{ pts: pSweep, t0: 7.4, t1: 8.0 }], { role: 'n' }),
    ring(K, [[8.0, 9.4]]),
  );
  return f;
}

// ------------------------------------------------------------ webhook (lanes)

const ACTORS = [
  { icon: 'pr', role: 'n', name: 'GitHub', sub: 'webhooks' },
  { icon: 'shield', role: 'app', name: 'Public service', sub: 'archfit-public' },
  { icon: 'funnel', role: 'n', name: 'Webhook queue', sub: 'Cloud Tasks' },
  { icon: 'gear', role: 'app', name: 'Worker', sub: 'archfit-worker' },
];

const STEPS = [
  { lane: 0, title: 'Signed webhook', sub: 'answer within 10 s' },
  { lane: 1, title: 'Checks the signature', sub: 'queues two tasks', role: 'app' },
  { lane: 0, title: 'Answer: 202', sub: '503 if queueing fails' },
  { lane: 2, title: 'Two named tasks', sub: 'gate and control' },
  { lane: 3, title: 'Checks it again', sub: 'then does the work', role: 'app' },
  { lane: 0, title: 'Check run, comment', sub: 'from the worker' },
];

function webhook() {
  const f = new Fig({
    file: 'architecture-webhook',
    title: 'A webhook, from GitHub through the queue to the worker',
    desc: 'Six steps across four lanes. 1 GitHub sends a signed webhook, and closes the connection after 10 seconds. 2 The public service checks the signature and queues two tasks. 3 It answers 202 to GitHub, or 503 when a task cannot be queued. 4 The webhook queue holds the gate task and the control task, named by the delivery ID. 5 The worker checks the signature again and does the work. 6 The worker writes the check run and the comment on GitHub. A 5xx answer makes the queue retry for about 2 hours, and the hourly sweep repairs what is still missing.',
    h: 428,
    loop: lanesLoop(STEPS.length),
  });
  f.stage();
  const bottom = lanes(f, { actors: ACTORS, steps: STEPS, labelW: 176, card: { w: 176, h: 60 } });
  f.add(
    f.text(
      500,
      bottom + 18,
      'A 5xx answer makes the queue retry for about 2 hours. The hourly sweep repairs what is still missing.',
      { cls: 't3 fa', anchor: 'middle', maxW: 940 },
    ),
  );
  return f;
}

// ---------------------------------------------------------- worker protection

const GUARDS = [
  { name: 'Network', lines: ['internal', 'ingress'] },
  { name: 'Identity', lines: ['invoker', 'OIDC token'] },
  { name: 'Routing', lines: ['one route', 'per queue'] },
];

const CALLERS = [
  {
    from: { icon: 'shield', role: 'app', title: 'Public service', sub: 'creates tasks' },
    via: { icon: 'funnel', role: 'app', title: 'Webhook queue', sub: 'Cloud Tasks' },
    route: '/internal/webhooks',
    check: 'checks the signature again',
  },
  {
    from: { icon: 'key', title: 'Operator', sub: 'project owner' },
    via: { icon: 'funnel', title: 'Operator queue', sub: 'Cloud Tasks' },
    route: '/internal/grants',
    check: 'operator token',
    guard: 4,
  },
  {
    via: { icon: 'clock', title: 'Scheduler', sub: 'every hour' },
    route: '/internal/sweep',
    check: 'nothing more',
  },
];

function worker() {
  const f = new Fig({
    file: 'architecture-worker',
    title: 'Four guards between a caller and the worker',
    desc: 'Four guards protect the worker, because it serves grants. 1 Network: the worker has internal ingress, so a request from the internet is refused. 2 Identity: the caller needs an OIDC token of the invoker account. 3 Routing: each queue has one fixed route. The public service creates tasks in the webhook queue, and they reach only /internal/webhooks, where the worker checks the webhook signature again. The operator creates tasks in the operator queue, and they reach only /internal/grants, where 4 the worker also needs the operator token. Cloud Scheduler reaches only /internal/sweep. A task creator names only the queue, so the public service cannot aim a task at /internal/grants. Each release checks guards 1 to 3, and fails if one changed.',
    h: 466,
  });
  f.stage();
  const R = [164, 236, 308];
  const net = 376;
  const G = [428, 540, 652];
  const GW = 100;
  const BOX = { x: 776, y: 112, w: 196, h: 228 };

  f.add(f.text(28, 30, 'ONLY THE QUEUES AND THE SCHEDULER REACH THE WORKER', { cls: 'cap' }));
  GUARDS.forEach((g, i) => {
    const x = G[i];
    f.add(
      f.rect(x, 48, GW, 356, 'well', { r: 14 }),
      f.badge(x + 20, 70, i + 1, 'app'),
      f.text(x + 36, 74.5, g.name, { cls: 't3 b', maxW: GW - 44 }),
      f.lines(x + 12, 98, g.lines, { cls: 't3 mu', lh: 15, maxW: GW - 20 }),
    );
  });

  // arrows first, so the cards sit on top
  CALLERS.forEach((c, i) => {
    const y = R[i];
    if (c.from)
      f.add(
        f.arrow(
          [
            [206, y],
            [230, y],
          ],
          { role: c.from.role ?? 'n' },
        ),
      );
    f.add(
      f.arrow(
        [
          [408, y],
          [BOX.x, y],
        ],
        { role: c.via.role ?? 'n' },
      ),
    );
  });
  f.add(
    f.arrow(
      [
        [206, net],
        [G[0] + 8, net],
      ],
      { role: 'bad', dash: true, head: false },
    ),
    f.icon('cross', G[0] + 10, net - 12, 24, 'bad'),
    f.text(G[0] + 40, net + 4.5, 'refused', { cls: 't3 b k-bad', maxW: GW - 44 }),
    f.node(28, net - 26, 178, 52, { icon: 'cloud', title: 'Internet', sub: 'anyone' }),
  );
  CALLERS.forEach((c, i) => {
    const y = R[i];
    if (c.from) f.add(f.node(28, y - 26, 178, 52, c.from));
    f.add(f.node(230, y - 26, 178, 52, c.via));
  });

  f.add(
    f.rect(BOX.x, BOX.y, BOX.w, BOX.h, 's-app', { r: 14 }),
    f.text(BOX.x + 16, BOX.y + 24, 'archfit-worker', { cls: 't2 b m', maxW: BOX.w - 32 }),
  );
  CALLERS.forEach((c, i) => {
    const y = R[i];
    const x = BOX.x + 16;
    f.add(f.text(x, y - 3, c.route, { cls: 't3 b m', maxW: BOX.w - 32 }));
    if (c.guard) {
      f.add(
        f.badge(x + 9, y + 10, c.guard, 'app', 9),
        f.text(x + 24, y + 14, c.check, { cls: 't3', maxW: BOX.w - 56 }),
      );
    } else {
      f.add(f.text(x, y + 14, c.check, { cls: 't3 mu', maxW: BOX.w - 32 }));
    }
  });

  f.add(
    f.lines(
      500,
      428,
      [
        'A task creator names only the queue, so the public service cannot aim a task at /internal/grants.',
        'Each release checks guards 1 to 3, and fails if one changed.',
      ],
      { cls: 't3 fa', anchor: 'middle', lh: 18, maxW: 940 },
    ),
  );
  return f;
}

export default [context, webhook, worker];
