// From install to a required check: the figure of docs/user-guide.md#install-and-set-up.
// It matches that section: the checklist, and the five steps in the same order.

import { Fig } from './kit.mjs';

const CHECKS = [
  ['An admitted beta account, and', 'the email to the operator'],
  ['You are a repository admin'],
  ['Your GitHub login is in owners'],
  ['Archfit CLI 0.10.1 or later'],
  [['m', 'gh'], ['', ' with the workflow scope']],
];

const STEPS = [
  { role: 'app', who: 'Admin: ', text: [['', 'install '], ['b', 'Archfit Review'], ['', ' on the repository']], chip: ['App installed', 'app'] },
  {
    role: 'engine',
    who: 'Admin or owner: ',
    text: [['m', 'archfit setup'], ['', ', review, then '], ['m', '--publish']],
    chip: ['setup PR open', 'engine'],
  },
  {
    role: 'warn',
    who: 'Admin: ',
    text: [['', 'read '], ['m', 'archfit/gate'], ['', ' on the setup PR, then merge']],
    chip: ['advisory', 'warn'],
  },
  {
    role: 'app',
    who: 'Owner and admin: ',
    text: [['', 'register a passkey, approve the first policy']],
    chip: ['policy approved', 'app'],
  },
  {
    role: 'ok',
    who: 'Owner, then admin: ',
    text: [['b', 'Make the check required'], ['', ', add the ruleset']],
    chip: ['required', 'ok'],
  },
];

export default function onboarding() {
  const f = new Fig({
    file: 'onboarding',
    title: 'From install to a required check',
    desc: 'A checklist and five steps. Before you start: an admitted beta account and the email to the operator, you are a repository admin, your GitHub login is in owners, Archfit CLI 0.10.1 or later, and gh with the workflow scope. Without an account, use the standalone workflow in the Action docs. 1 Admin: install Archfit Review on the repository. 2 Admin or owner: run archfit setup, review the files, then run archfit setup --publish, which opens the setup pull request. 3 Admin: read archfit/gate on the setup pull request, which is advisory, then merge. 4 Owner and admin: register a passkey and approve the first policy. 5 Owner, then admin: select Make the check required, and add the ruleset.',
    h: 340,
  });
  f.stage();
  f.add(f.rect(32, 30, 250, 280, 'card', { r: 14 }), f.text(52, 62, 'Before you start', { cls: 't1', maxW: 210 }));
  let y = 82;
  CHECKS.forEach((c) => {
    f.add(`<rect x="52" y="${y}" width="11" height="11" rx="2" class="hair"/>`);
    if (typeof c[0] === 'string') {
      f.add(f.lines(72, y + 10, c, { cls: 't3', lh: 16, maxW: 200 }));
      y += c.length * 16 + 12;
    } else {
      f.add(f.rich(72, y + 10, c, { cls: 't3', maxW: 200 }));
      y += 28;
    }
  });
  f.add(f.lines(52, 268, ['No account? Use the standalone', 'workflow in the Action docs.'], { cls: 't3 mu', lh: 16, maxW: 210 }));

  STEPS.forEach((s, i) => {
    const yy = 30 + 56 * i;
    const chip = f.chip(960 - 12, yy + 12, s.chip[0], { role: s.chip[1], center: false });
    f.add(
      f.rect(304, yy, 664, 48, 'card', { r: 10 }),
      f.badge(328, yy + 24, i + 1, s.role),
      f.rich(350, yy + 29, [['b', s.who], ...s.text], { cls: 't2', maxW: 440 }),
      f.chip(968 - 12 - Math.ceil(chip.w), yy + 12, s.chip[0], { role: s.chip[1] }).svg,
    );
  });
  return f;
}
