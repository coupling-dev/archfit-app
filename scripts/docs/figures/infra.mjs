// The figures of infra/README.md. Facts: infra/data, infra/runtime, and the plan summaries
// of the first deployment.

import { Fig, wrap } from './kit.mjs';

// --------------------------------------------------------------- stacks (static)

const DATA = [
  { lock: true, text: [['', 'Imported guardrails: APIs, quotas, alert, contact']] },
  {
    lock: true,
    text: [
      ['', 'Firestore '],
      ['m', '(default)'],
      ['', ' and its daily backups'],
    ],
  },
  { lock: true, text: [['', 'Six secrets, without their values']] },
  { text: [['', 'Four service accounts, and their IAM']] },
  { text: [['', 'Artifact Registry and Workload Identity']] },
  { text: [['', 'Data-access audit logs']] },
];

const RUNTIME = [
  {
    text: [
      ['m', 'archfit-public'],
      ['', ' and '],
      ['m', 'archfit-worker'],
    ],
  },
  {
    text: [
      ['', 'Queues '],
      ['m', 'archfit-webhooks'],
      ['', ', '],
      ['m', 'archfit-operator'],
    ],
  },
  {
    text: [
      ['', 'Scheduler job '],
      ['m', 'archfit-sweep'],
    ],
  },
  { text: [['', 'Worker invoker and queue IAM']] },
  { text: [['', 'Uptime check, alerts, sweep counter']] },
  {
    text: [
      ['', 'Domain mapping '],
      ['m', 'app.coupling.dev'],
    ],
  },
];

const OUTSIDE = [
  ['Secret values', 'the owner, in Secret Manager'],
  ['Billing budget', 'the owner, on the billing account'],
  ['DNS for coupling.dev', 'the owner, at the registrar'],
  ['Image and traffic', 'CI, on each release'],
];

function stacks() {
  const f = new Fig({
    file: 'infra-stacks',
    title: 'The two OpenTofu stacks, and what stays outside them',
    desc: 'Two OpenTofu stacks, applied by the owner in order. 1 The data stack imports the project guardrails, and holds Firestore and its backups, the six secrets without their values, the service accounts and their IAM, Artifact Registry, Workload Identity, and the audit log settings. 2 The runtime stack holds the two Cloud Run services, the two queues, the Scheduler job, the invoker and queue IAM, the uptime check and alerts, and the domain mapping. It reads the secret list from the data stack. The guardrails, Firestore, and the secrets refuse a destroy. Outside Terraform, the owner keeps the secret values, the billing budget, and DNS, and CI changes only the image and the traffic of the services.',
    h: 470,
  });
  f.stage();
  const W = 420;
  const top = 48;
  const box = (x, n, name, when, rows) => {
    const out = [
      f.rect(x, top, W, 56 + 34 * rows.length + 8, 'card', { r: 14 }),
      f.badge(x + 24, top + 28, n, 'engine'),
      f.text(x + 44, top + 33, name, { cls: 't1 m' }),
      f.text(x + W - 16, top + 33, when, { cls: 't3 mu', anchor: 'end' }),
    ];
    rows.forEach((r, i) => {
      const y = top + 56 + 34 * i;
      out.push(
        f.rect(x + 14, y, W - 28, 28, 'well', { r: 8 }),
        f.rich(x + 28, y + 19, r.text, { cls: 't3', maxW: W - 84 }),
        r.lock ? f.icon('lock', x + W - 42, y + 5, 18, 'warn') : '',
      );
    });
    return out;
  };
  const bottom = top + 56 + 34 * DATA.length + 8;
  f.add(
    f.text(28, 32, 'TWO STACKS, PLANNED AND APPLIED BY THE OWNER', { cls: 'cap' }),
    box(28, 1, 'infra/data', 'apply first', DATA),
    box(552, 2, 'infra/runtime', 'apply second', RUNTIME),
    f.arrow([
      [448, 182],
      [552, 182],
    ]),
    f.text(500, 170, 'secret list', { cls: 't3 mu', anchor: 'middle', maxW: 100 }),
    f.text(28, 350, 'OUTSIDE TERRAFORM', { cls: 'cap' }),
    f.arrow(
      [
        [220, 362],
        [220, bottom],
      ],
      { dash: true },
    ),
    f.arrow(
      [
        [860, 362],
        [860, bottom],
      ],
      { role: 'engine', dash: true },
    ),
  );
  OUTSIDE.forEach(([title, sub], i) => {
    const x = 28 + 240 * i;
    f.add(
      f.rect(x, 362, 224, 56, 'card'),
      f.text(x + 14, 385, title, { cls: 't2 b', maxW: 196 }),
      f.text(x + 14, 403, sub, { cls: 't3 mu', maxW: 196 }),
    );
  });
  f.add(
    f.icon('lock', 28, 432, 18, 'warn'),
    f.rich(
      54,
      446,
      [
        ['', 'Refuses a destroy: '],
        ['m', 'deletion_policy = "PREVENT"'],
      ],
      { cls: 't3 mu', maxW: 600 },
    ),
  );
  return f;
}

// ----------------------------------------------------- first deployment (motion)

const PHASES = [
  {
    steps: 'steps 0–2',
    title: 'Prepare',
    text: 'Sign in as the owner. Compare the APIs, quotas, and alerts with the code. Create the state bucket.',
  },
  {
    steps: 'step 3',
    title: 'Data stack',
    text: 'Plan: 41 to import, 34 to add, 0 to destroy. Apply the saved plan. Plan again: No changes.',
  },
  {
    steps: 'steps 4–6',
    title: 'GitHub, secrets',
    text: 'Verify coupling.dev. Register the GitHub App, with its webhook inactive. Add each secret value.',
  },
  {
    steps: 'steps 6b–8',
    title: 'Runtime stack',
    text: 'Build the App image. Plan and apply runtime: 19 to add. Add the DNS records.',
  },
  {
    steps: 'step 9',
    title: 'First release',
    text: 'Compare the Workload Identity outputs. Run the first release. Turn on RELEASE_ON_PUSH.',
  },
  {
    steps: 'steps 10–11',
    title: 'Resume, verify',
    text: 'Set paused to false. Turn on the webhook. Verify health, ingress, and the sweep.',
  },
];

function deploy() {
  const STEP = 2.0;
  const f = new Fig({
    file: 'infra-deploy',
    title: 'The first deployment, in six phases',
    desc: 'The first deployment in six phases, in order. Steps 0 to 2: sign in as the owner, compare the APIs, quotas, and alerts with the code, and create the state bucket. Step 3: plan and apply the data stack, with 41 to import, 34 to add, and 0 to destroy. Steps 4 to 6: verify the domain, register the GitHub App with its webhook inactive, and add each secret value. Steps 6b to 8: build the App image, apply the runtime stack with 19 to add, and add the DNS records. Step 9: compare the Workload Identity outputs, and run the first release. Steps 10 and 11: resume processing, turn on the webhook, and verify. Stop at any destroy, or at a change to a real setting.',
    h: 420,
    loop: Math.ceil(0.3 + STEP * PHASES.length + 0.5),
  });
  f.stage();
  const W = 296;
  const H = 124;
  const xs = [28, 352, 676];
  const ys = [48, 214];
  const at = (i) => ({ x: xs[i % 3], y: ys[Math.floor(i / 3)] });
  const legs = [];
  PHASES.forEach((p, i) => {
    const { x, y } = at(i);
    const chip = f.chip(0, 0, p.steps, { mono: true });
    f.add(
      f.rect(x, y, W, H, 'card', { r: 14 }),
      f.badge(x + 24, y + 26, i + 1, 'engine'),
      f.text(x + 44, y + 31, p.title, { cls: 't1', maxW: W - 72 - chip.w }),
      `<g transform="translate(${x + W - 14 - chip.w} ${y + 14})">${chip.svg}</g>`,
      f.lines(x + 16, y + 58, wrap(p.text, W - 32, 't3'), { cls: 't3 mu', lh: 16, maxW: W - 32 }),
    );
    if (i === PHASES.length - 1) return;
    const n = at(i + 1);
    const pts =
      n.y === y
        ? [
            [x + W, y + 62],
            [n.x, y + 62],
          ]
        : [
            [x + W / 2, y + H],
            [x + W / 2, (y + H + n.y) / 2],
            [n.x + W / 2, (y + H + n.y) / 2],
            [n.x + W / 2, n.y],
          ];
    f.add(f.arrow(pts));
    legs.push({ pts, t0: 0.3 + STEP * i + 1.3, t1: 0.3 + STEP * i + 1.95 });
  });
  PHASES.forEach((_, i) => {
    const { x, y } = at(i);
    const t = 0.3 + STEP * i;
    f.add(f.show([[t, t + 1.5]], f.rect(x - 4, y - 4, W + 8, H + 8, 'ring-engine', { r: 17 })));
  });
  f.add(
    f.packet(legs, { role: 'engine' }),
    f.rect(28, 360, 944, 40, 's-warn', { r: 10 }),
    f.icon('warn', 42, 370, 20, 'warn'),
    f.text(
      74,
      385,
      'Stop at any destroy, or at a change to a real setting. Fix the code in a pull request, and plan again.',
      { cls: 't2 k-warn', maxW: 884 },
    ),
  );
  return f;
}

export default [stacks, deploy];
