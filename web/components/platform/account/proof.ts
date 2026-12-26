import { useCallback, useEffect, useRef, useState } from 'react';
import { ProofChallenge, ProofSolution } from '../../../interfaces/platform';
import { platformApi, PlatformApiError } from '../../../services/platform-api';

// The server refuses a solution that comes sooner than anybody can fill in a
// form, and one that comes later than 10 minutes.
const MINIMUM_AGE = 1700;
const LIFETIME = 9 * 60_000;

const wait = (milliseconds: number) =>
  new Promise(resolve => {
    setTimeout(resolve, milliseconds);
  });

// Counts in a worker, see public/proof-worker.js.
const findNumber = (challenge: ProofChallenge, signal: AbortSignal) =>
  new Promise<number>((resolve, reject) => {
    const worker = new Worker('/proof-worker.js');
    signal.addEventListener('abort', () => {
      worker.terminate();
      reject(signal.reason);
    });
    const fail = () => {
      worker.terminate();
      reject(new PlatformApiError(0, 'proof_invalid', 'The challenge could not be solved.'));
    };
    worker.onerror = fail;
    worker.onmessage = ({ data }: MessageEvent<number>) => {
      if (data < 0) {
        fail();
        return;
      }
      worker.terminate();
      resolve(data);
    };
    worker.postMessage(challenge);
  });

const solveChallenge = async (signal: AbortSignal): Promise<ProofSolution> => {
  signal.throwIfAborted();
  const { salt, challenge, maxNumber, signature } = await platformApi.getProofChallenge();
  const receivedAt = Date.now();
  signal.throwIfAborted();
  const number = await findNumber({ salt, challenge, maxNumber, signature }, signal);
  await wait(receivedAt + MINIMUM_AGE - Date.now());
  signal.throwIfAborted();
  return { salt, challenge, number, signature };
};

type Attempt = {
  startedAt: number;
  state: 'solving' | 'solved' | 'failed';
  solution: Promise<ProofSolution>;
};

export const useProof = () => {
  const current = useRef<Attempt | null>(null);
  const controller = useRef<AbortController | null>(null);
  // Whether somebody waits for a solution now.
  const [isChecking, setIsChecking] = useState(false);

  // Nothing is counted or sent anymore once the form is gone.
  useEffect(() => {
    const ending = new AbortController();
    controller.current = ending;
    return () => ending.abort();
  }, []);

  const start = useCallback(() => {
    const attempt: Attempt = {
      startedAt: Date.now(),
      state: 'solving',
      solution: solveChallenge(controller.current.signal),
    };
    attempt.solution.then(
      () => {
        attempt.state = 'solved';
      },
      () => {
        attempt.state = 'failed';
      },
    );
    current.current = attempt;
  }, []);

  // Call it whenever somebody types, so that nobody waits at the button.
  const prepare = useCallback(() => {
    if (!current.current || Date.now() - current.current.startedAt > LIFETIME) start();
  }, [start]);

  // Each solution works once.
  const take = useCallback(async () => {
    prepare();
    if (current.current.state === 'failed') start();
    const { state, solution } = current.current;
    current.current = null;
    if (state === 'solved') return solution;
    setIsChecking(true);
    try {
      return await solution;
    } finally {
      setIsChecking(false);
    }
  }, [prepare, start]);

  // Sends a request with a solution, and once more with a new one when the
  // server did not accept the first.
  const sendWithProof = useCallback(
    async <T>(send: (proof: ProofSolution) => Promise<T>): Promise<T> => {
      try {
        return await send(await take());
      } catch (error) {
        if (!(error instanceof PlatformApiError) || error.code !== 'proof_invalid') throw error;
        return send(await take());
      }
    },
    [take],
  );

  return { prepare, sendWithProof, isChecking };
};
