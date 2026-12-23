/*
Copies a component from Arc UI (MIT, https://uiarc.dev) into components/arc,
rewriting its import aliases to this project's relative paths.

  git clone --depth 1 https://github.com/kuratlielia/uiarc.git /tmp/uiarc
  node scripts/vendor-arc.mjs /tmp/uiarc segmented-control toast-stack

Components another one imports are copied with it. Files already present are
left alone, so local changes survive a second run.
*/
import fs from 'node:fs';
import path from 'node:path';

const [source, ...names] = process.argv.slice(2);
if (!source || !names.length) {
  console.error('Usage: node scripts/vendor-arc.mjs <path to uiarc> <component>...');
  process.exit(1);
}

const out = path.join(import.meta.dirname, '..', 'components', 'arc');
const queue = [...names];
const seen = new Set();

const rewrite = code =>
  code
    .replaceAll('@/registry/components/', '../')
    .replaceAll('@/registry/lib/', '../lib/')
    .replaceAll('@/lib/', '../lib/');

const copy = (from, to) => {
  if (fs.existsSync(to)) return;
  fs.mkdirSync(path.dirname(to), { recursive: true });
  fs.writeFileSync(to, rewrite(fs.readFileSync(from, 'utf8')));
  console.log(`added ${path.relative(process.cwd(), to)}`);
};

const copyLib = name => {
  const candidates = [
    path.join(source, 'registry', `${name}.ts`),
    ...['lib', 'registry/lib'].flatMap(dir =>
      ['ts', 'tsx'].map(ext => path.join(source, dir, `${name}.${ext}`)),
    ),
  ];
  const from = candidates.find(file => fs.existsSync(file));
  if (from) copy(from, path.join(out, 'lib', path.basename(from)));
};

while (queue.length) {
  const name = queue.pop();
  if (seen.has(name)) continue;
  seen.add(name);
  const dir = path.join(source, 'registry', 'components', name);
  if (!fs.existsSync(dir)) {
    console.error(`No free Arc component named ${name}`);
    process.exit(1);
  }
  fs.readdirSync(dir).forEach(file => {
    const code = fs.readFileSync(path.join(dir, file), 'utf8');
    copy(path.join(dir, file), path.join(out, name, file));
    [...code.matchAll(/from "(?:@\/registry\/components|\.\.)\/([^/"]+)\//g)].forEach(m => {
      if (m[1] !== 'lib') queue.push(m[1]);
    });
    [...code.matchAll(/from "@\/(?:registry\/)?lib\/([^"]+)"/g)].forEach(m => copyLib(m[1]));
  });
}
