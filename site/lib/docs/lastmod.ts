import { execFileSync } from 'node:child_process';

const git = (cwd: string, ...args: string[]) => {
  try {
    return execFileSync('git', args, {
      cwd,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    });
  } catch {
    return '';
  }
};

// For every line of a file, when it last changed. A shallow clone credits lines
// older than its history to its oldest commit; those get no date rather than a
// wrong one.
const blame = (root: string, file: string) => {
  const shallow = git(root, 'rev-parse', '--is-shallow-repository').trim() !== 'false';
  const dates = new Map<string, number>();
  const cutOff = new Set<string>();
  const lines: string[] = [];
  let commit = '';
  git(root, 'blame', '--porcelain', '--', file)
    .split('\n')
    .forEach(line => {
      const header = /^([0-9a-f]{40}) \d+ (\d+)/.exec(line);
      if (header) {
        [, commit] = header;
        lines[Number(header[2])] = commit;
      } else if (line.startsWith('committer-time ')) {
        dates.set(commit, Number(line.slice(15)) * 1000);
      } else if (line === 'boundary' && shallow) {
        cutOff.add(commit);
      }
    });
  return lines.map(id => (cutOff.has(id) ? undefined : dates.get(id)));
};

const cache = new Map<string, ReturnType<typeof blame>>();

export const lastChange = (root: string, file: string, [from, to]: readonly [number, number]) => {
  const lines = cache.get(file) ?? blame(root, file);
  cache.set(file, lines);
  const dates = lines.slice(from, to + 1);
  return dates.length && dates.every(date => date !== undefined)
    ? new Date(Math.max(...dates))
    : undefined;
};

export const lastCommit = (root: string, ...paths: string[]) => {
  if (git(root, 'rev-parse', '--is-shallow-repository').trim() !== 'false') return undefined;
  const time = Number(git(root, 'log', '-1', '--format=%ct', '--', ...paths));
  return time ? new Date(time * 1000) : undefined;
};
