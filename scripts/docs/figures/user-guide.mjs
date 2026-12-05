// The figures of docs/user-guide.md. Each quoted App text comes from the source that the
// user guide names: web/src/pages, web/src/lib, and internal/gate/feedback.

import { Fig, wrap } from './kit.mjs';
import { lanes, lanesLoop } from './lanes.mjs';

// ------------------------------------------------------------- set up (journey)

const SETUP = [
  {
    who: 'Admin',
    act: [['', 'Request beta access']],
    see: [
      ['b', 'Waiting to be admitted'],
      ['', ' until an operator admits you'],
    ],
  },
  {
    who: 'Admin',
    act: [['', 'Install Archfit Review on the repository']],
    see: [['', 'The repository is in the installation']],
  },
  {
    who: 'Admin or owner',
    act: [
      ['', 'Run '],
      ['m', 'archfit setup --publish'],
    ],
    see: [['', 'The setup pull request, with both files']],
  },
  {
    who: 'Admin',
    act: [
      ['', 'Read '],
      ['m', 'archfit/gate'],
      ['', ' on the setup pull request'],
    ],
    see: [['', 'Setup check finished: review the proposed files']],
  },
  { who: 'Admin', act: [['', 'Merge the setup pull request']], see: [['', 'Advisory checks on each pull request']] },
  {
    who: 'Owner',
    role: 'app',
    act: [['', 'Register a passkey, approve the first policy']],
    see: [['b', 'First policy approved.']],
  },
  {
    who: 'Owner and admin',
    role: 'app',
    act: [['', 'Make the check required, then set the ruleset']],
    see: [
      ['m', 'archfit/gate'],
      ['', ' blocks a failing merge'],
    ],
  },
];

function setup() {
  const STEP = 2.2;
  const f = new Fig({
    file: 'user-guide-setup',
    title: 'From beta access to a required check, in seven steps',
    desc: 'Seven steps, each with its role and what you see. 1 Admin: request beta access. The App shows Waiting to be admitted until an operator admits the account. 2 Admin: install Archfit Review on the repository. 3 Admin or owner: run archfit setup --publish, which opens the setup pull request with both files. 4 Admin: read archfit/gate on the setup pull request: Setup check finished: review the proposed files. 5 Admin: merge the setup pull request, and advisory checks start. 6 Owner: register a passkey and approve the first policy. The App shows First policy approved. 7 Owner and admin: make the check required and set the ruleset, so archfit/gate blocks a failing merge.',
    h: 456,
    loop: Math.ceil(0.3 + STEP * SETUP.length + 0.3),
  });
  f.stage();
  f.add(
    f.text(74, 38, 'ROLE', { cls: 'cap' }),
    f.text(210, 38, 'ACTION', { cls: 'cap' }),
    f.text(634, 38, 'WHAT YOU SEE', { cls: 'cap' }),
  );
  SETUP.forEach((s, i) => {
    const y = 52 + 56 * i;
    const role = s.role ?? 'n';
    f.add(
      f.rect(28, y, 944, 48, 'card'),
      f.badge(52, y + 24, i + 1, role === 'n' ? 'engine' : role),
      f.chip(74, y + 12, s.who, { role }).svg,
      f.rich(210, y + 29, s.act, { cls: 't2 b', maxW: 396 }),
      f.rect(620, y + 6, 338, 36, 'well', { r: 9 }),
      f.rich(634, y + 29, s.see, { cls: 't3', maxW: 312 }),
    );
  });
  SETUP.forEach((s, i) => {
    const t = 0.3 + STEP * i;
    const ring = s.role === 'app' ? 'ring-app' : 'ring-engine';
    f.add(f.show([[t, t + STEP - 0.3]], f.rect(25, 49 + 56 * i, 950, 54, ring, { r: 14 })));
  });
  return f;
}

// ------------------------------------------------------- first passkey (lanes)

const PASSKEY_ACTORS = [
  { icon: 'key', role: 'app', name: 'Owner', sub: 'in the App' },
  { icon: 'shield', role: 'app', name: 'Archfit App', sub: 'Passkeys page' },
  { icon: 'user', role: 'n', name: 'Operator', sub: 'Archfit team' },
];

const PASSKEY_STEPS = [
  { lane: 0, title: 'Request confirmation', sub: 'on the Passkeys page', role: 'app' },
  { lane: 1, title: 'Shows two IDs', sub: 'installation and attempt', role: 'app' },
  { lane: 0, title: 'Emails both IDs', sub: 'to archfit@coupling.dev', role: 'app' },
  { lane: 2, title: 'Replies with a token', sub: 'checks a known contact' },
  { lane: 0, title: 'Enters the token', sub: 'then the passkey prompt', role: 'app' },
  { lane: 1, title: 'Passkey registered', sub: 'an issue tells the owners', role: 'app' },
];

function passkey() {
  const f = new Fig({
    file: 'user-guide-passkey',
    title: 'The first passkey of an owner needs a token from an operator',
    desc: 'Six steps across three lanes: owner, App, and operator. 1 The owner selects Request confirmation on the Passkeys page. 2 The App shows the installation ID and the attempt ID. 3 The owner emails both IDs to archfit@coupling.dev. 4 The operator checks the owner through a contact known before the request, such as the admission email, then replies with a token that works once. 5 The owner enters the token and completes the passkey prompt. 6 The App registers the passkey, and an issue tells the owners. The attempt expires after 30 minutes. After 5 wrong tokens, it locks for 15 minutes, and the token is revoked.',
    h: 336,
    loop: lanesLoop(PASSKEY_STEPS.length),
  });
  f.stage();
  const bottom = lanes(f, { actors: PASSKEY_ACTORS, steps: PASSKEY_STEPS, card: { w: 176, h: 60 } });
  f.add(
    f.text(
      500,
      bottom + 18,
      'The attempt expires after 30 minutes. After 5 wrong tokens, it locks for 15 minutes, and the token is revoked.',
      { cls: 't3 fa', anchor: 'middle', maxW: 940 },
    ),
  );
  return f;
}

// ----------------------------------------------------------- answers (static)

const ANSWERS = [
  {
    label: 'Allow',
    for: 'For a dependency or a rule',
    passkey: true,
    effect: [
      [
        ['', 'Adds the dependency to '],
        ['m', 'depends_on'],
      ],
      [['', 'or changes the rule']],
    ],
  },
  {
    label: 'Allow until a date',
    for: 'For every request',
    passkey: true,
    effect: [
      [
        ['', 'Adds an exception with '],
        ['m', 'expires'],
      ],
      [['', 'The rule stays.']],
    ],
  },
  {
    label: 'Make it public',
    for: 'For a use past the surface',
    passkey: true,
    effect: [
      [
        ['', 'Adds the package to '],
        ['m', 'public'],
      ],
      [['', 'of the target module']],
    ],
  },
  {
    label: 'Declare it as shared model',
    for: 'For a use past the surface',
    passkey: true,
    effect: [
      [
        ['', 'Adds the package to '],
        ['m', 'model'],
      ],
      [['', 'of the target module']],
    ],
  },
  {
    label: 'Reject, and say what to do instead',
    for: 'For every request. No passkey.',
    passkey: false,
    effect: [
      [
        ['', 'Adds a deny rule with '],
        ['m', 'instead'],
        ['', ' to '],
        ['m', 'rules'],
      ],
      [['', 'It answers later requests.']],
    ],
  },
];

function answers() {
  const f = new Fig({
    file: 'user-guide-answers',
    title: 'The five answers to a request, and what each one writes into the policy',
    desc: 'A request and its five answers. Allow adds the dependency to depends_on, or changes the rule. Allow until a date adds an exception with an expires date, and the rule stays. Make it public adds the package to public of the target module. Declare it as shared model adds the package to model of the target module. These four answers need a passkey. Reject, and say what to do instead, adds a deny rule with instead to rules, and needs no passkey. A use past the surface never gets Allow. Each answer goes to the archfit/policy pull request, and the App merges it when its checks pass.',
    h: 418,
  });
  f.stage();
  const row = (i) => 56 + 58 * i;
  f.add(
    f.text(28, 42, 'THE REQUEST', { cls: 'cap' }),
    f.text(318, 42, 'YOUR ANSWER', { cls: 'cap' }),
    f.text(624, 42, 'PASSKEY', { cls: 'cap', anchor: 'end' }),
    f.text(668, 42, 'CHANGE TO .archfit.yaml', { cls: 'cap' }),
  );

  // the request page
  const C = { x: 28, y: 56, w: 256, h: row(4) + 50 - 56 };
  f.add(
    f.rect(C.x, C.y, C.w, C.h, 'card', { r: 14 }),
    f.rect(C.x + 14, C.y + 14, 36, 36, 's-app', { r: 9 }),
    f.icon('question', C.x + 22, C.y + 22, 20, 'app'),
    f.text(C.x + 62, C.y + 37, 'The page title is the question', { cls: 't3 mu', maxW: C.w - 74 }),
    f.lines(C.x + 14, C.y + 82, wrap('May orders depend on billing?', C.w - 28, 't1'), {
      cls: 't1',
      lh: 20,
      maxW: C.w - 28,
    }),
    f.lines(
      C.x + 14,
      C.y + 136,
      ['Read the changed lines on GitHub.', 'Then read Where, The rule, and', 'Balance on the request page.'],
      { cls: 't3 mu', lh: 16, maxW: C.w - 28 },
    ),
    f.chip(C.x + 14, C.y + 196, 'Review pull request #N on GitHub', { role: 'engine' }).svg,
    f.lines(C.x + 14, C.y + 250, ['A use past the surface never', 'gets Allow.'], {
      cls: 't3 fa',
      lh: 15,
      maxW: C.w - 28,
    }),
  );

  ANSWERS.forEach((a, i) => {
    const y = row(i);
    const mid = y + 25;
    f.add(
      f.arrow(
        [
          [C.x + C.w, C.y + C.h / 2],
          [303, C.y + C.h / 2],
          [303, mid],
          [318, mid],
        ],
        { r: 6 },
      ),
      f.rect(318, y, 320, 50, 'card'),
      f.text(332, y + 21, a.label, { cls: 't2 b', maxW: 262 }),
      f.text(332, y + 38, a.for, { cls: 't3 mu', maxW: 262 }),
      a.passkey && f.icon('lock', 600, y + 15, 20, 'app'),
      f.arrow(
        [
          [638, mid],
          [668, mid],
        ],
        { role: a.passkey ? 'app' : 'n' },
      ),
      f.rect(668, y, 304, 50, 'well', { r: 10 }),
      f.rich(682, y + 21, a.effect[0], { cls: 't3', maxW: 276 }),
      f.rich(682, y + 38, a.effect[1], { cls: 't3 mu', maxW: 276 }),
    );
  });

  f.add(
    f.rect(28, 356, 944, 44, 's-app', { r: 12 }),
    f.icon('pr', 44, 366, 24, 'app'),
    f.rich(
      82,
      383,
      [
        ['', 'Each answer goes to the '],
        ['m', 'archfit/policy'],
        ['', ' pull request. The App merges it when its checks pass.'],
      ],
      { cls: 't2', maxW: 876 },
    ),
  );
  return f;
}

// ------------------------------------------------- statuses to conclusions (static)

function check() {
  const f = new Fig({
    file: 'user-guide-check',
    title: 'From the status of a check to the conclusion of archfit/gate',
    desc: 'Five check states on the left, and the conclusion of archfit/gate on the right. pass gives Success in both gate modes. fail gives Neutral in advisory mode and Failure in required mode. In required mode, a fail becomes waiting when open requests cover all its errors, and waiting gives In progress, which blocks a merge. unknown gives Action required in both modes. An owner step gives Action required in both modes. Two cases of unknown are neutral: the setup pull request, and an advisory report with no verdict yet.',
    h: 464,
  });
  f.stage();
  const PX = 40;
  const PW = 150;
  const CX = 700;
  const CW = 272;
  const status = (y, label, role, o = {}) => f.pill(PX, y, PW, 30, label, role, o);
  const conclusion = (y, label, role, sub) =>
    [
      f.rect(CX, y, CW, 40, `s-${role}`, { r: 10 }),
      f.text(CX + 16, y + 25, label, { cls: `t2 b k-${role}`, maxW: 140 }),
      sub && f.text(CX + CW - 16, y + 25, sub, { cls: 't3 mu', anchor: 'end', maxW: 100 }),
    ].join('');
  const mode = (cx, y, label, role) => f.chip(cx, y - 12, label, { role, center: true }).svg;

  f.add(
    f.text(PX, 36, 'STATUS', { cls: 'cap' }),
    f.text(CX, 36, 'CONCLUSION OF archfit/gate', { cls: 'cap' }),
    // arrows first, so the pills and boxes sit on top
    f.arrow(
      [
        [PX + PW, 70],
        [CX, 70],
      ],
      { role: 'ok' },
    ),
    f.arrow(
      [
        [PX + PW, 124],
        [CX, 124],
      ],
      { dash: true },
    ),
    f.arrow(
      [
        [PX + PW, 138],
        [330, 138],
        [330, 190],
        [CX, 190],
      ],
      { role: 'bad' },
    ),
    f.arrow(
      [
        [115, 145],
        [115, 235],
      ],
      { role: 'app', dash: true },
    ),
    f.arrow(
      [
        [PX + PW, 250],
        [CX, 250],
      ],
      { role: 'app' },
    ),
    f.arrow(
      [
        [PX + PW, 310],
        [CX, 310],
      ],
      { role: 'warn' },
    ),
    f.arrow(
      [
        [PX + PW, 370],
        [420, 370],
        [420, 322],
        [CX, 322],
      ],
      { role: 'app' },
    ),
    mode(560, 70, 'both modes', 'ok'),
    mode(560, 124, 'advisory', 'n'),
    mode(560, 190, 'required', 'bad'),
    mode(560, 250, 'required only', 'app'),
    mode(560, 310, 'both modes', 'warn'),
    mode(300, 370, 'both modes', 'app'),
    f.lines(128, 180, ['In required mode, when open', 'requests cover all its errors'], {
      cls: 't3 mu',
      lh: 16,
      maxW: 190,
    }),
    status(55, 'pass', 'ok', { glyph: 'check', mono: true }),
    status(115, 'fail', 'bad', { glyph: 'cross', mono: true }),
    status(235, 'waiting', 'app', { mono: true }),
    status(295, 'unknown', 'warn', { glyph: 'question', mono: true }),
    status(355, 'owner step', 'app', { glyph: 'arrow' }),
    f.text(PX, 404, 'title: Waiting for an owner', { cls: 't3 mu', maxW: 260 }),
    conclusion(50, 'Success', 'ok'),
    conclusion(104, 'Neutral', 'mute'),
    conclusion(170, 'Failure', 'bad'),
    conclusion(230, 'In progress', 'app', 'blocks a merge'),
    conclusion(290, 'Action required', 'warn'),
    f.text(
      500,
      442,
      'Two cases of unknown are neutral: the setup pull request, and an advisory report with no verdict yet.',
      { cls: 't3 fa', anchor: 'middle', maxW: 940 },
    ),
  );
  return f;
}

// ------------------------------------------------------ policy pull request (static)

const FLOW = [
  { icon: 'key', role: 'app', title: 'Answer or edit', sub: 'an owner, with a passkey' },
  { icon: 'pr', role: 'app', title: 'Policy pull request', sub: 'archfit/policy', scls: 't3 mu m' },
  { icon: 'check', role: 'ok', title: 'Checks pass', sub: 'GitHub reports mergeable' },
  { icon: 'next', role: 'ok', title: 'The App merges it', sub: 'checks each PR again' },
];

// A no-break space keeps a button label such as "Restore #N" on one line when wrap() breaks the text.
const NB = ' ';

const STOPS = [
  {
    page: 'POLICY PAGE',
    role: 'warn',
    title: 'Your approval no longer holds',
    cause: 'The default branch changed after the approval.',
    next: `Approve and merge${NB}#N (…${NB}lines) with passkey, or Discard the change instead.`,
  },
  {
    page: 'POLICY PAGE',
    role: 'warn',
    title: '#N changed outside Archfit',
    cause: 'Someone pushed to the branch of the policy pull request.',
    next: `Read the lines that Restore${NB}#N removes, then select Restore${NB}#N.`,
  },
  {
    page: 'POLICY PAGE',
    role: 'warn',
    title: '#N is approved and waits, as its last answer chose.',
    cause: 'The last answer chose to merge later.',
    next: `Approve and merge${NB}#N (…${NB}lines) with passkey, or answer another request first.`,
  },
  {
    page: 'REQUEST PAGE',
    role: 'mute',
    title: 'Answered, but GitHub has not merged the policy pull request.',
    cause: 'GitHub requires a review or another check.',
    next: 'Open the policy pull request, and do what GitHub asks.',
  },
];

function policyPr() {
  const f = new Fig({
    file: 'user-guide-policy-pr',
    title: 'The policy pull request, from an answer to a merge',
    desc: 'Four steps in a row. An owner answers a request, or edits the policy, with a passkey. The App puts the change on the archfit/policy pull request. When its checks pass and GitHub reports it mergeable, the App merges it and checks each affected pull request again. Four cases stop the merge, each with its next action. Your approval no longer holds, after the default branch changed: approve and merge again, or discard the change. #N changed outside Archfit, after a push to its branch: Restore #N. #N is approved and waits, as its last answer chose: approve and merge it now, or answer another request first. Answered, but GitHub has not merged the policy pull request, when GitHub requires a review or another check: open the policy pull request and do what GitHub asks.',
    h: 420,
  });
  f.stage();
  const W = 215;
  const xs = [28, 271, 514, 757];
  const top = 44;
  f.add(f.text(28, 30, 'THE archfit/policy PULL REQUEST', { cls: 'cap' }));
  FLOW.forEach((s, i) => {
    f.add(f.node(xs[i], top, W, 72, { icon: s.icon, role: s.role, title: s.title, sub: s.sub, scls: s.scls }));
    if (i > 0)
      f.add(
        f.arrow(
          [
            [xs[i - 1] + W, top + 36],
            [xs[i], top + 36],
          ],
          { role: s.role },
        ),
      );
  });

  const cardTop = 190;
  const bus = 152;
  const from = top + 72;
  f.add(
    f.arrow(
      [
        [350, from],
        [350, bus],
        [xs[0] + W / 2, bus],
        [xs[0] + W / 2, cardTop],
      ],
      { role: 'warn', dash: true },
    ),
    f.arrow(
      [
        [xs[1] + W / 2, from],
        [xs[1] + W / 2, cardTop],
      ],
      { role: 'warn', dash: true },
    ),
    f.arrow(
      [
        [407, from],
        [407, bus],
        [xs[2] + W / 2, bus],
        [xs[2] + W / 2, cardTop],
      ],
      { role: 'warn', dash: true },
    ),
    f.arrow(
      [
        [680, from],
        [680, bus],
        [xs[3] + W / 2, bus],
        [xs[3] + W / 2, cardTop],
      ],
      { dash: true },
    ),
  );

  const inner = W - 28;
  const H = 206;
  STOPS.forEach((s, i) => {
    const x = xs[i];
    const title = wrap(s.title, inner, 't2 b');
    const cause = wrap(s.cause, inner, 't3');
    const next = wrap(s.next, inner, 't3 b');
    let y = cardTop + 24;
    const parts = [
      f.rect(x, cardTop, W, H, s.role === 'mute' ? 'card' : `s-${s.role}`),
      f.text(x + 14, y, s.page, { cls: 'cap' }),
    ];
    y += 22;
    parts.push(
      f.lines(x + 14, y, title, { cls: `t2 b${s.role === 'mute' ? '' : ` k-${s.role}`}`, lh: 17, maxW: inner }),
    );
    y += 17 * title.length + 4;
    parts.push(f.lines(x + 14, y, cause, { cls: 't3 mu', lh: 15, maxW: inner }));
    y += 15 * cause.length + 10;
    parts.push(f.text(x + 14, y, 'NEXT', { cls: 'cap' }));
    y += 18;
    parts.push(f.lines(x + 14, y, next, { cls: 't3 b', lh: 15, maxW: inner }));
    y += 15 * (next.length - 1);
    if (y > cardTop + H - 12) throw new Error(`${f.file}: the text of "${s.title}" overflows its card`);
    f.add(parts);
  });
  return f;
}

// ------------------------------------------------- policy outside the flow (motion)

function outside() {
  const f = new Fig({
    file: 'user-guide-outside',
    title: 'A policy change outside the App, and the two ways back',
    desc: 'Three states. The repository is in the flow, with the approved policy. A push changes .archfit.yaml on the default branch without an approval in the App. Then the repository is outside the flow: the App opens the issue archfit: the policy changed outside the flow, and every pull request is unknown. An owner opens Confirm the policy. Confirm with passkey keeps the change, and the App shows Policy confirmed. Revert with passkey goes back to the approved policy, and the App shows Policy reverted. If the change moved since the page read it, select Reload the change and confirm again.',
    h: 360,
    loop: 11,
  });
  f.stage();
  const M = { x: 318, y: 92, w: 280, h: 154 };
  const R = { x: 788, w: 184, h: 70, ok: 48, back: 214 };
  const pIn = [
    [228, 164],
    [M.x, 164],
  ];
  const pOk = [
    [M.x + M.w, 130],
    [636, 130],
    [636, R.ok + 35],
    [R.x, R.ok + 35],
  ];
  const pBack = [
    [M.x + M.w, 210],
    [636, 210],
    [636, R.back + 35],
    [R.x, R.back + 35],
  ];
  const issue = wrap('The App opens the issue archfit: the policy changed outside the flow.', M.w - 28, 't3');

  f.add(
    f.node(28, 128, 200, 72, { icon: 'check', role: 'ok', title: 'In the flow', sub: 'the approved policy' }),
    f.arrow(pIn, { role: 'warn' }),
    f.lines(273, 190, ['a push without', 'an approval'], { cls: 't3 mu', anchor: 'middle', lh: 15, maxW: 86 }),
    f.rect(M.x, M.y, M.w, M.h, 's-warn', { r: 14 }),
    f.rect(M.x + 14, M.y + 14, 36, 36, 'card', { r: 9 }),
    f.icon('warn', M.x + 22, M.y + 22, 20, 'warn'),
    f.text(M.x + 62, M.y + 37, 'Outside the flow', { cls: 't1 k-warn', maxW: M.w - 76 }),
    f.lines(M.x + 14, M.y + 76, issue, { cls: 't3', lh: 16, maxW: M.w - 28 }),
    f.text(M.x + 14, M.y + 82 + 16 * issue.length, 'Every pull request is unknown.', { cls: 't3 b', maxW: M.w - 28 }),
    f.arrow(pOk, { role: 'app' }),
    f.arrow(pBack, { role: 'app' }),
    f.chip(712, R.ok + 23, 'Confirm with passkey', { role: 'app', center: true }).svg,
    f.chip(712, R.back + 23, 'Revert with passkey', { role: 'app', center: true }).svg,
    f.node(R.x, R.ok, R.w, R.h, { icon: 'check', role: 'ok', title: 'Policy confirmed.', sub: 'the new policy' }),
    f.node(R.x, R.back, R.w, R.h, { icon: 'check', role: 'ok', title: 'Policy reverted.', sub: 'the approved policy' }),
    f.arrow(
      [
        [420, M.y + M.h],
        [420, 282],
        [496, 282],
        [496, M.y + M.h],
      ],
      { role: 'warn', dash: true, r: 8 },
    ),
    f.chip(458, 270, 'Reload the change', { role: 'warn', center: true }).svg,
    f.text(458, 312, 'The change moved since you looked.', { cls: 't3 mu', anchor: 'middle', maxW: 300 }),
    f.text(500, 344, 'Checks of new uploads use the policy that the owner chose.', {
      cls: 't3 fa',
      anchor: 'middle',
      maxW: 940,
    }),
  );

  const ring = (x, y, w, h, wins, role) => f.show(wins, f.rect(x - 4, y - 4, w + 8, h + 8, `ring-${role}`, { r: 15 }));
  f.add(
    f.packet([{ pts: pIn, t0: 0.4, t1: 1.4 }], { role: 'warn' }),
    ring(M.x, M.y, M.w, M.h, [[1.4, 3.8]], 'warn'),
    f.packet(
      [
        { pts: pOk, t0: 4.0, t1: 5.2 },
        { pts: pBack, t0: 7.2, t1: 8.4 },
      ],
      { role: 'app' },
    ),
    ring(R.x, R.ok, R.w, R.h, [[5.2, 7.0]], 'ok'),
    ring(R.x, R.back, R.w, R.h, [[8.4, 10.4]], 'ok'),
  );
  return f;
}

export default [setup, passkey, answers, check, policyPr, outside];
