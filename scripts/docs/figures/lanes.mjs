// A lane sequence: one row for each actor, and one card for each step, left to right.
// The hero, the passkey figure, and the webhook figure use it. The layout of the
// engine figure architecture-owner, with checks so that no two cards collide.

export function lanes(f, { actors, steps, top = 24, laneH = 92, labelW = 164, card = { w: 170, h: 60 }, tick = 2.4 }) {
  const laneTop = (i) => top + laneH * i;
  const bandH = laneH - 8;
  const first = 28 + labelW + 14 + card.w / 2;
  const dx = (960 - card.w / 2 - first) / (steps.length - 1);
  const cx = (k) => first + dx * k;
  const cardTop = (s) => laneTop(s.lane) + (bandH - card.h) / 2;

  if (card.w / 2 + 12 > dx) throw new Error(`${f.file}: cards ${card.w} wide do not fit ${dx.toFixed(0)} apart`);
  steps.forEach((a, j) =>
    steps.slice(j + 1).forEach((b, i) => {
      if (a.lane === b.lane && (i + 1) * dx < card.w + 12)
        throw new Error(`${f.file}: steps ${j + 1} and ${j + i + 2} collide`);
    }),
  );

  actors.forEach((l, i) => {
    const y = laneTop(i);
    f.add(
      f.rect(28, y, 944, bandH, 'card', { r: 14 }),
      `<path d="M${28 + labelW} ${y + 12}V${y + bandH - 12}" class="hair"/>`,
      f.rect(44, y + bandH / 2 - 18, 36, 36, l.role === 'n' ? 'well' : `s-${l.role}`, { r: 9 }),
      f.icon(l.icon, 52, y + bandH / 2 - 10, 20, l.role),
      f.text(92, y + bandH / 2 - 2, l.name, { cls: 't2 b', maxW: labelW - 70 }),
      f.text(92, y + bandH / 2 + 15, l.sub, { cls: 't3 mu', maxW: labelW - 70 }),
    );
  });

  const path = (k) => {
    const a = steps[k];
    const b = steps[k + 1];
    const ya = cardTop(a) + card.h / 2;
    const xa = cx(k) + card.w / 2;
    if (a.lane === b.lane)
      return [
        [xa, ya],
        [cx(k + 1) - card.w / 2, ya],
      ];
    const yb = b.lane > a.lane ? cardTop(b) : cardTop(b) + card.h;
    return [
      [xa, ya],
      [cx(k + 1), ya],
      [cx(k + 1), yb],
    ];
  };
  const paths = steps.slice(0, -1).map((_, k) => path(k));
  paths.forEach((p, k) => f.add(f.arrow(p, { role: steps[k + 1].role ?? 'n', r: 10 })));

  steps.forEach((s, k) => {
    const role = s.role ?? 'n';
    const x = cx(k) - card.w / 2;
    const y = cardTop(s);
    const sub = typeof s.sub === 'string' ? [['', s.sub]] : s.sub;
    f.add(
      f.rect(x, y, card.w, card.h, role === 'n' ? 'card' : `s-${role}`),
      f.text(x + 16, y + 27, s.title, { cls: `t2 b${s.mono ? ' m' : ''}`, maxW: card.w - 28 }),
      f.rich(x + 16, y + 46, sub, { cls: 't3 mu', maxW: card.w - 28 }),
      f.badge(x + 2, y + 2, k + 1, role === 'n' ? 'engine' : role),
      s.pill && f.pill(x + card.w - 56, y - 11, 52, 22, s.pill[0], s.pill[1]),
    );
  });

  // motion: a ring marks each step in turn, and a dot carries the hand-off
  const T = (k) => 0.4 + tick * k;
  steps.forEach((s, k) => {
    const role = s.role ?? 'n';
    const ring = `ring-${role === 'n' ? 'engine' : role}`;
    const x = cx(k) - card.w / 2;
    f.add(f.show([[T(k), T(k) + tick * 0.8]], f.rect(x - 4, cardTop(s) - 4, card.w + 8, card.h + 8, ring, { r: 15 })));
  });
  f.add(f.packet(paths.map((pts, k) => ({ pts, t0: T(k) + tick * 0.42, t1: T(k) + tick * 0.92, r: 10 }))));
  return laneTop(actors.length);
}

// The loop length that lanes() needs for its steps.
export const lanesLoop = (count, tick = 2.4) => Math.ceil(0.4 + tick * count + 0.6);
