// Where to start in the App documentation: three readers and their page paths.
// Facts: docs/README.md. The layout of the engine figure docs-map.

import { Fig } from './kit.mjs';

const READERS = [
  {
    icon: 'key',
    role: 'app',
    name: 'Use the App',
    who: 'Admin, owner, or author',
    pages: [
      ['Install and set up', 'from beta access to a required check'],
      ['Answer a request', 'passkey, answer, policy pull request'],
      ['Troubleshooting', 'what you see, and what to do'],
    ],
  },
  {
    icon: 'cloud',
    role: 'engine',
    name: 'Operate the App',
    who: 'Operator',
    pages: [
      ['Operator guide', 'admit, release, roll back, respond'],
      ['Infrastructure', 'OpenTofu stacks, first deployment'],
      ['Configuration', 'roles, variables, worker calls'],
    ],
  },
  {
    icon: 'gear',
    role: 'n',
    name: 'Change the App',
    who: 'Contributor',
    pages: [
      ['Architecture', 'flows, trust rules, state, security'],
      ['Development', 'build, test, fixtures, docs checks'],
      ['Module contracts', 'one for each package'],
    ],
  },
];

export default function docsMap() {
  const f = new Fig({
    file: 'docs-map',
    title: 'Where to start in the Archfit App documentation',
    desc: 'Three readers each follow a path through the pages. An admin, owner, or author who uses the App reads Install and set up, Answer a request, and Troubleshooting in the user guide. An operator reads the operator guide, then the infrastructure runbook, then the configuration reference. A contributor reads the architecture, then development, then the module contracts. The engine user guide owns the CLI, the policy file, and the statuses. The Action README owns the workflow inputs.',
    h: 404,
  });
  f.stage();

  const W = 296;
  const xs = [28, 352, 676];
  const top = 28;
  const ROW = 44;
  const GAP = 14;
  const first = top + 78;
  const bottom = first + 3 * ROW + 2 * GAP + 14;
  READERS.forEach((r, c) => {
    const x = xs[c];
    f.add(
      f.rect(x, top, W, bottom - top, 'card', { r: 14 }),
      f.rect(x + 14, top + 14, 44, 44, r.role === 'n' ? 'well' : `s-${r.role}`, { r: 11 }),
      f.icon(r.icon, x + 26, top + 26, 20, r.role),
      f.text(x + 70, top + 33, r.name, { cls: 't1', maxW: W - 84 }),
      f.text(x + 70, top + 51, r.who, { cls: 't3 mu', maxW: W - 84 }),
    );
    r.pages.forEach(([name, sub], k) => {
      const y = first + k * (ROW + GAP);
      if (k > 0)
        f.add(
          f.arrow(
            [
              [x + W / 2, y - GAP],
              [x + W / 2, y],
            ],
            { r: 4 },
          ),
        );
      f.add(
        f.rect(x + 14, y, W - 28, ROW, 'well', { r: 10 }),
        f.badge(x + 14 + 20, y + ROW / 2, k + 1, r.role === 'n' ? 'engine' : r.role),
        f.text(x + 14 + 40, y + 19, name, { cls: 't2 b', maxW: W - 90 }),
        f.text(x + 14 + 40, y + 35, sub, { cls: 't3 mu', maxW: W - 90 }),
      );
    });
    f.add(
      f.arrow(
        [
          [x + W / 2, bottom],
          [x + W / 2, 296],
        ],
        { dash: true, r: 4, head: false },
      ),
    );
  });

  f.add(
    f.rect(28, 296, 944, 52, 'card', { r: 14 }),
    f.icon('cube', 46, 310, 24, 'engine'),
    f.rich(
      86,
      318,
      [
        ['b', 'Engine user guide'],
        ['mu', '  in the engine repository'],
      ],
      { cls: 't2', maxW: 440 },
    ),
    f.text(86, 336, 'The CLI, the policy file, and the statuses.', { cls: 't3 mu', maxW: 440 }),
    `<path d="M560 306V338" class="hair"/>`,
    f.icon('pr', 580, 310, 24, 'engine'),
    f.rich(
      620,
      318,
      [
        ['b', 'Action README'],
        ['mu', '  in the Action repository'],
      ],
      { cls: 't2', maxW: 340 },
    ),
    f.text(620, 336, 'The workflow inputs and token permissions.', { cls: 't3 mu', maxW: 340 }),
    f.text(28, 376, 'The other repositories own these facts. The App pages link to them.', { cls: 't3 fa' }),
  );
  return f;
}
