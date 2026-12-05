// The figures of docs/architecture.md. Facts: internal/app (roles and routes),
// internal/queue/cloudtasks, and infra/runtime.

import { Fig } from './kit.mjs';
import { lanes, lanesLoop } from './lanes.mjs';

// ------------------------------------------------------------- system context

function context() {
  const f = new Fig({
    file: 'architecture-context',
    title: 'The hosted App: two Cloud Run services, two queues, and shared state',
    desc: 'The components of the hosted App. GitHub sends signed webhooks and report uploads to the public service, and browsers reach the UI there. The public service puts each webhook into the webhook queue as two tasks, and the queue calls the worker. An operator adds grants through the operator queue, and Cloud Scheduler calls the hourly sweep on the worker. Both services call the GitHub API, and share Firestore, Secret Manager, and Cloud Logging. Only the public service calls Anthropic, and only after consent.',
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
    f.chip(s.x + 14, s.y + s.h - 36, 'calls the GitHub API', { role: 'app' }).svg,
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
    f.arrow(
      [
        [P.x + P.w, 78],
        [716, 78],
      ],
      { dash: true },
    ),
    f.arrow(pUploadState),
    f.arrow([
      [K.x + K.w, 340],
      [716, 340],
    ]),
    f.chip(322, 66, 'webhooks, uploads', { role: 'engine', center: true }).svg,
    f.chip(322, 168, 'UI, after sign-in', { center: true }).svg,
    f.node(28, 40, 170, 76, { icon: 'pr', title: 'GitHub', sub: 'Actions OIDC, API' }),
    f.node(28, 150, 170, 60, { icon: 'user', title: 'Browser', sub: 'owners, admins' }),
    f.node(28, 318, 170, 52, { icon: 'key', title: 'Operator', sub: 'grants' }),
    f.node(Q.x, 220, Q.w, 52, { icon: 'funnel', role: 'app', title: 'Webhook queue', sub: 'Cloud Tasks' }),
    f.node(Q.x, 318, Q.w, 52, { icon: 'funnel', title: 'Operator queue', sub: 'Cloud Tasks' }),
    f.node(Q.x, 398, Q.w, 52, { icon: 'clock', title: 'Scheduler', sub: 'every hour' }),
    service(P, 'shield', 'archfit-public', 'public service', [
      'Verifies webhooks.',
      'Admits report uploads.',
      'Serves the UI.',
    ]),
    service(K, 'gear', 'archfit-worker', 'worker service', ['Gate and control work.', 'Grants. The hourly sweep.']),
    f.node(716, 48, 256, 60, { icon: 'cloud', title: 'Anthropic', sub: 'optional, after consent' }),
    f.rect(716, 132, 256, 266, 'well', { r: 14 }),
    f.text(732, 156, 'SHARED BY BOTH SERVICES', { cls: 'cap' }),
    f.node(730, 170, 228, 60, { icon: 'db', title: 'Firestore', sub: 'the state of each installation' }),
    f.node(730, 244, 228, 60, { icon: 'lock', title: 'Secret Manager', sub: 'the secrets of each role' }),
    f.node(730, 318, 228, 60, { icon: 'doc', title: 'Cloud Logging', sub: 'JSON lines, no content' }),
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

export default [context, webhook];
