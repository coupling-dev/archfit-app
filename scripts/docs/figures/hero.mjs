// The hero of README.md: one request, from a failed check to a passing check, on three lanes.
// Facts: docs/user-guide.md (Answer a request, After the answer) and docs/architecture.md (Change the policy).
// The passkey answer is the only solid card: it is the point of the App.

import { Fig } from './kit.mjs';

const LANES = [
  { name: 'AUTHOR', y: 24 },
  { name: 'ARCHFIT APP', y: 148 },
  { name: 'OWNER', y: 272 },
];
const BAND = 116;

export default function hero() {
  const f = new Fig({
    file: 'hero',
    title: 'One request, from a failed check to a passing check',
    desc: 'Five steps across three lanes: author, Archfit App, and owner. 1 The author sees archfit/gate fail, with the next step: ask an owner. 2 The author comments /archfit request with the reason. The App opens a request, and archfit/gate shows waiting. 3 The owner answers with a passkey, on the exact policy diff that the page shows. This is the only step that needs a passkey. 4 The App merges the policy pull request on archfit/policy. 5 The check runs again under the new policy, and archfit/gate gives pass. A GitHub review never approves a policy change. Each answer names the owner and the passkey.',
    h: 436,
    loop: 14,
  });
  f.stage();
  LANES.forEach((l) =>
    f.add(f.rect(28, l.y, 944, BAND, 'card', { r: 14 }), f.text(46, l.y + 24, l.name, { cls: 'cap' })),
  );

  const card = ({ x, y, w, h = 64, cls = 'card', num, title, sub, pill, mono, white }) => {
    const t = white ? 't1 wh' : 't2 b';
    const s = white ? 't3 wh' : 't3 mu';
    return [
      f.rect(x, y, w, h, cls),
      num && f.badge(x + 20, y + 20, num, white ? 'mute' : 'engine'),
      f.text(x + (num ? 40 : 16), y + 25, title, { cls: t, maxW: w - (num ? 56 : 32) }),
      Array.isArray(sub) && Array.isArray(sub[0])
        ? f.rich(x + 16, y + 48, sub, { cls: s, maxW: w - 32 })
        : f.lines(x + 16, y + 48, [].concat(sub), { cls: s, lh: 16, maxW: w - 32 }),
      pill && f.pill(x + w - 56, y - 11, 52, 22, pill[0], pill[1]),
      mono,
    ];
  };

  const y0 = LANES[0].y + 40;
  const y1 = LANES[1].y + 40;
  const C = {
    fail: { x: 60, y: y0, w: 210 },
    ask: { x: 330, y: y0, w: 250 },
    open: { x: 330, y: y1, w: 250 },
    own: { x: 500, y: LANES[2].y + 36, w: 320, h: 76 },
    merge: { x: 730, y: y1, w: 200 },
    pass: { x: 730, y: y0, w: 200 },
  };
  f.add(
    card({ ...C.fail, num: 1, title: 'Check fails', sub: 'next: ask an owner', pill: ['fail', 'bad'] }),
    card({ ...C.ask, num: 2, title: 'Ask once', sub: [['m', '/archfit request <why>']] }),
    card({ ...C.open, title: 'Request opened', sub: [['m', 'archfit/gate: waiting']] }),
    card({
      ...C.own,
      cls: 'f-app',
      white: true,
      num: 3,
      title: 'Owner answers with a passkey',
      sub: ['on the exact policy diff that', 'the page shows'],
    }),
    card({ ...C.merge, num: 4, title: 'Policy PR merged', sub: [['m', 'archfit/policy']] }),
    card({ ...C.pass, num: 5, title: 'Check runs again', sub: 'under the new policy', pill: ['pass', 'ok'] }),
  );

  const mid = (c, dy = 32) => c.y + dy;
  const legs = [
    [[C.fail.x + C.fail.w, mid(C.fail)], [C.ask.x, mid(C.ask)]],
    [[C.ask.x + C.ask.w / 2, C.ask.y + 64], [C.open.x + C.open.w / 2, C.open.y]],
    [[C.open.x + C.open.w, mid(C.open)], [660, mid(C.open)], [660, C.own.y]],
    [[C.own.x + C.own.w, C.own.y + 38], [900, C.own.y + 38], [900, C.merge.y + 64]],
    [[C.merge.x + 70, C.merge.y], [C.pass.x + 70, C.pass.y + 64]],
  ];
  const roles = ['n', 'n', 'app', 'app', 'ok'];
  legs.forEach((pts, i) => f.add(f.arrow(pts, { role: roles[i], r: 10 })));

  const T = (k) => 0.4 + 2.5 * k;
  [C.fail, C.ask, C.own, C.merge, C.pass].forEach((c, k) =>
    f.add(f.show([[T(k), T(k) + 2]], f.rect(c.x - 4, c.y - 4, c.w + 8, (c.h ?? 64) + 8, 'ring-app', { r: 15 }))),
  );
  f.add(f.packet(legs.map((pts, k) => ({ pts, t0: T(k) + 1.1, t1: T(k) + 2.3, r: 10 })), { role: 'app' }));

  f.add(
    f.text(500, 414, 'A GitHub review never approves a policy change. Each answer names the owner and the passkey.', {
      cls: 't3 fa',
      anchor: 'middle',
      maxW: 940,
    }),
  );
  return f;
}
