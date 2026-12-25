import { createHash } from 'crypto';
import fs from 'fs';
import path from 'path';
import { TextEncoder } from 'util';

const source = fs.readFileSync(path.join(__dirname, '../public/proof-worker.js'), 'utf8');

type Scope = {
  djlProof: {
    sha256: (text: string) => string;
    solve: (proof: { salt: string; challenge: string; maxNumber: number }) => number;
  };
  onmessage: (event: { data: unknown }) => void;
  postMessage: jest.Mock;
};

const load = () => {
  const scope = { postMessage: jest.fn() } as unknown as Scope;
  // The file is a classic script of a worker, where "self" is the global scope.
  // eslint-disable-next-line no-new-func
  new Function('self', 'TextEncoder', source)(scope, TextEncoder);
  return scope;
};

const hashOf = (text: string) => createHash('sha256').update(text).digest('hex');

describe('the proof of work', () => {
  const { djlProof } = load();

  it('hashes the published examples', () => {
    expect(djlProof.sha256('')).toBe(
      'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855',
    );
    expect(djlProof.sha256('abc')).toBe(
      'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad',
    );
    expect(djlProof.sha256('abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq')).toBe(
      '248d6a61d20638b8e5c026930c3e6039a33ce45964ff2167f6ecedd419db06c1',
    );
  });

  it('hashes texts around the size of a block like everybody else', () => {
    [54, 55, 56, 63, 64, 65, 118, 119, 120, 128, 300].forEach(length => {
      const text = 'x'.repeat(length);
      expect(djlProof.sha256(text)).toBe(hashOf(text));
    });
    expect(djlProof.sha256('Olá, 日本')).toBe(hashOf('Olá, 日本'));
  });

  it('finds the number, also the first and the last one', () => {
    const salt = '0123456789abcdef0123456789abcdef.1798161438890.1798162038890.';
    [0, 7, 4321, 5000].forEach(number => {
      const proof = { salt, challenge: hashOf(salt + number), maxNumber: 5000 };
      expect(djlProof.solve(proof)).toBe(number);
    });
  });

  it('answers -1 when no number fits', () => {
    expect(djlProof.solve({ salt: 'a', challenge: hashOf('b'), maxNumber: 50 })).toBe(-1);
  });

  it('answers a message with the number', () => {
    const scope = load();
    scope.onmessage({ data: { salt: 'salt', challenge: hashOf('salt12'), maxNumber: 20 } });
    expect(scope.postMessage).toHaveBeenCalledWith(12);
  });
});
