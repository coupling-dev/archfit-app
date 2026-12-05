// Checks the documentation: relative links and #anchors, the anchors that other repositories link to, YAML and JSON
// examples, Markdown style, no Mermaid, and figures that match their code and their alt texts.
//
//   node check.mjs
//
// Adapted from coupling-dev/archfit at 471d876 (scripts/eval/docs/check.mjs). The App draws its diagrams as
// generated SVG figures (figures/), so a Mermaid block is an error here, not a diagram to render.

import { readFile, readdir, stat } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import GithubSlugger from 'github-slugger';
import MarkdownIt from 'markdown-it';
import { lint as lintMarkdown } from 'markdownlint/promise';
import YAML from 'yaml';
import { FIGURES, render } from './figures/index.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(here, '../..');
const markdown = new MarkdownIt({ html: true });

function headingText(token) {
  return (token.children ?? [])
    .map((child) => {
      if (child.type === 'text' || child.type === 'code_inline' || child.type === 'image') return child.content;
      return '';
    })
    .join('');
}

function linksAndAnchors(tokens, sourcePath, errors) {
  const anchors = new Set();
  const slugger = new GithubSlugger();
  const links = [];

  for (let i = 0; i < tokens.length; i += 1) {
    const token = tokens[i];
    if (token.type === 'heading_open') {
      const slug = slugger.slug(headingText(tokens[i + 1]));
      if (anchors.has(slug)) errors.push(`${sourcePath}: duplicate heading anchor #${slug}`);
      anchors.add(slug);
    }
    if (token.type === 'inline') {
      for (const child of token.children ?? []) {
        if (child.type === 'link_open') {
          const href = child.attrGet('href');
          if (href) links.push({ href, line: token.map?.[0] + 1 || 1 });
        }
        if (child.type === 'image') {
          const src = child.attrGet('src');
          if (src) links.push({ href: src, line: token.map?.[0] + 1 || 1 });
        }
        if (child.type === 'html_inline') {
          addHtmlAnchors(child.content, anchors);
          addHtmlSources(child.content, token.map?.[0] + 1 || 1, links);
        }
      }
    }
    if (token.type === 'html_block') {
      addHtmlAnchors(token.content, anchors);
      addHtmlSources(token.content, token.map?.[0] + 1 || 1, links);
    }
  }
  return { anchors, links };
}

// Raw HTML such as <picture> names files that Markdown does not parse as links.
function addHtmlSources(source, firstLine, links) {
  for (const match of source.matchAll(/\b(?:src|srcset)\s*=\s*"([^"]+)"/gi)) {
    links.push({ href: match[1], line: firstLine + source.slice(0, match.index).split('\n').length - 1 });
  }
}

function addHtmlAnchors(source, anchors) {
  for (const match of source.matchAll(/\b(?:id|name)\s*=\s*(?:"([^"]+)"|'([^']+)'|([^\s>]+))/gi)) {
    anchors.add(match[1] ?? match[2] ?? match[3]);
  }
}

function checkFences(tokens, sourcePath, errors) {
  for (const token of tokens) {
    if (token.type !== 'fence') continue;
    const info = token.info.trim().toLowerCase().split(/\s+/, 1)[0];
    const label = `${sourcePath}:${token.map?.[0] + 1 || 1}`;
    if (info === 'mermaid') errors.push(`${label}: Mermaid block; draw a figure in scripts/docs/figures instead`);
    if (info === 'yaml' || info === 'yml') {
      const document = YAML.parseDocument(token.content, { prettyErrors: true, uniqueKeys: true, strict: true });
      for (const error of document.errors) errors.push(`${label}: ${error.message}`);
    }
    if (info === 'json') {
      try {
        JSON.parse(token.content);
      } catch (error) {
        errors.push(`${label}: ${error.message}`);
      }
    }
  }
}

function isExternal(href) {
  return /^(?:[a-z][a-z\d+.-]*:|\/\/)/i.test(href);
}

async function walk(dir, predicate) {
  const entries = await readdir(dir, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    const fullPath = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      if (entry.name === 'node_modules' || entry.name.startsWith('.')) continue;
      files.push(...(await walk(fullPath, predicate)));
    } else if (entry.isFile() && predicate(fullPath)) {
      files.push(fullPath);
    }
  }
  return files;
}

// The pages that this check lints: the front page, the agent instructions, docs/, and the infrastructure runbooks.
export async function documentationFiles(root = repoRoot) {
  const md = (file) => file.endsWith('.md');
  const files = ['README.md', 'AGENTS.md', 'CLAUDE.md'].map((name) => path.join(root, name));
  files.push(...(await walk(path.join(root, 'docs'), md)));
  files.push(...(await walk(path.join(root, 'infra'), md)));
  return files;
}

// The module contracts are checked for links and anchors only. They have their own format rules.
export async function contractFiles(root = repoRoot) {
  return walk(path.join(root, 'internal'), (file) => path.basename(file) === 'module.md');
}

export async function validateMarkdown(source, sourcePath, root = repoRoot) {
  const errors = [];
  const tokens = markdown.parse(source, {});
  checkFences(tokens, sourcePath, errors);
  const { anchors, links } = linksAndAnchors(tokens, sourcePath, errors);
  await checkLinks(root, sourcePath, links, anchors, errors);
  return errors;
}

export async function markdownFindings(strings, config) {
  const results = await lintMarkdown({ strings, config });
  return Object.entries(results).flatMap(([file, findings]) =>
    findings.map(
      (finding) => `${file}:${finding.lineNumber}: ${finding.ruleNames.join('/')} ${finding.ruleDescription}`,
    ),
  );
}

// Anchors that absolute URLs point at, so the link check cannot see them: the App's own pages and texts
// (web/src/pages/Waiting.svelte, internal/control/passkey/issue.go) and the engine and Action repositories.
export const INBOUND_ANCHORS = {
  'docs/user-guide.md': [
    'answer-a-request',
    'configure-the-ruleset',
    'install-and-set-up',
    'owner-actions',
    'pull-request-and-comment',
    'register-a-passkey',
    'remove-the-app-from-a-repository',
    'who-the-app-serves',
  ],
  'docs/operator-guide.md': ['first-passkey-confirmation', 'roll-back-a-release'],
  'docs/architecture.md': ['requests-and-answers'],
};

export function missingInboundAnchors(sources, inbound = INBOUND_ANCHORS) {
  const errors = [];
  for (const [file, wanted] of Object.entries(inbound)) {
    if (sources[file] === undefined) {
      errors.push(`${file}: missing; other repositories and the App link to it`);
      continue;
    }
    const { anchors } = linksAndAnchors(markdown.parse(sources[file], {}), file, []);
    for (const anchor of wanted) {
      if (!anchors.has(anchor))
        errors.push(`${file}: anchor #${anchor} is gone; the App or another repository links to it`);
    }
  }
  return errors;
}

const REBUILD = 'run: npm --prefix scripts/docs run figures';
const FIGURE_EMBED = /<img src="(?:\.\.\/)*(?:docs\/)?assets\/([a-z0-9-]+)-light\.svg" alt="([^"]*)"/g;
const attribute = (text) => text.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;');

// The files in docs/assets must equal the output of the figure code, and each figure must be on a page with its
// description as the alt text. So a figure change cannot leave a stale image or a stale alt text behind.
export async function figureFindings(pages, root = repoRoot) {
  const errors = [];
  const assets = path.join(root, 'docs', 'assets');
  const files = render();
  for (const [name, svg] of files) {
    const committed = await readFile(path.join(assets, name), 'utf8').catch(() => undefined);
    if (committed !== svg)
      errors.push(`docs/assets/${name}: ${committed === undefined ? 'missing' : 'stale'}; ${REBUILD}`);
  }
  for (const name of await readdir(assets)) {
    if (name.endsWith('.svg') && !files.has(name)) errors.push(`docs/assets/${name}: no figure code writes it`);
  }
  const described = new Map(FIGURES.map((make) => make()).map(({ file, desc }) => [file, desc]));
  const shown = new Set();
  for (const [page, source] of Object.entries(pages)) {
    for (const match of source.matchAll(FIGURE_EMBED)) {
      const [, name, alt] = match;
      shown.add(name);
      if (described.has(name) && alt !== attribute(described.get(name))) {
        const line = source.slice(0, match.index).split('\n').length;
        errors.push(`${page}:${line}: the alt text of ${name} is not the description of the figure`);
      }
    }
  }
  for (const name of described.keys()) {
    if (!shown.has(name)) errors.push(`docs/assets/${name}-light.svg: no page shows this figure`);
  }
  return errors;
}

export async function runCheck(root = repoRoot) {
  const docs = await documentationFiles(root);
  const contracts = await contractFiles(root);
  const errors = [];
  const strings = {};
  for (const file of [...docs, ...contracts]) {
    const source = await readFile(file, 'utf8');
    const relative = path.relative(root, file).split(path.sep).join('/');
    if (docs.includes(file)) strings[relative] = source;
    errors.push(...(await validateMarkdown(source, relative, root)));
  }
  errors.push(...missingInboundAnchors(strings));
  errors.push(...(await figureFindings(strings, root)));

  const config = YAML.parse(await readFile(path.join(root, '.markdownlint.yaml'), 'utf8'));
  errors.push(...(await markdownFindings(strings, config)));
  if (errors.length) {
    console.error(errors.map((error) => `error: ${error}`).join('\n'));
    return 1;
  }
  console.log(`Documentation checks passed (${docs.length} pages, ${contracts.length} module contracts).`);
  return 0;
}

async function checkLinks(root, sourcePath, links, anchors, errors) {
  for (const { href, line } of links) {
    if (isExternal(href)) continue;
    let decoded;
    try {
      decoded = decodeURIComponent(href);
    } catch {
      errors.push(`${sourcePath}:${line}: malformed link escape in ${href}`);
      continue;
    }
    const hashAt = decoded.indexOf('#');
    const queryAt = decoded.indexOf('?');
    const cut = [hashAt, queryAt].filter((index) => index >= 0).sort((a, b) => a - b)[0] ?? decoded.length;
    const targetPath = decoded.slice(0, cut);
    const fragment = hashAt >= 0 ? decoded.slice(hashAt + 1).split('?')[0] : '';
    const target = targetPath.startsWith('/')
      ? path.resolve(root, `.${targetPath}`)
      : path.resolve(root, targetPath ? path.dirname(sourcePath) : '.', targetPath || sourcePath);
    if (target !== root && !target.startsWith(`${root}${path.sep}`)) {
      errors.push(`${sourcePath}:${line}: link target escapes the repository: ${href}`);
      continue;
    }
    let targetIsDirectory = false;
    try {
      if (targetPath) {
        const targetStat = await stat(target);
        if (!targetStat.isFile() && !targetStat.isDirectory()) throw new Error('unsupported target');
        targetIsDirectory = targetStat.isDirectory();
      }
    } catch {
      errors.push(`${sourcePath}:${line}: link target does not exist: ${href}`);
      continue;
    }
    if (fragment && targetIsDirectory) {
      errors.push(`${sourcePath}:${line}: directory link cannot have an anchor: ${href}`);
      continue;
    }
    if (!fragment || path.extname(target).toLowerCase() !== '.md') continue;
    const targetRelative = path.relative(root, target).split(path.sep).join('/');
    if (targetRelative === sourcePath) {
      if (!anchors.has(fragment)) errors.push(`${sourcePath}:${line}: anchor does not exist: #${fragment}`);
      continue;
    }
    try {
      const targetTokens = markdown.parse(await readFile(target, 'utf8'), {});
      if (!linksAndAnchors(targetTokens, targetRelative, []).anchors.has(fragment)) {
        errors.push(`${sourcePath}:${line}: anchor does not exist in ${targetRelative}: #${fragment}`);
      }
    } catch {
      errors.push(`${sourcePath}:${line}: cannot read link target: ${href}`);
    }
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    process.exitCode = await runCheck();
  } catch (error) {
    console.error(`error: ${error.message}`);
    process.exitCode = 1;
  }
}
