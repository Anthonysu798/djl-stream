import { useEffect, useState } from 'react';

const OWN_CHANNEL = 'main';

// Which channel an embed is for: the ?channel= of its address, or nothing for
// the server's own. Null while that is not known, because the pages are exported
// without an address. Nothing may be asked of the own channel before that: it can
// be private, and then the answer leads to the password page.
export const useEmbedChannel = (): string | null => {
  const [handle, setHandle] = useState<string | null>(null);
  useEffect(() => {
    const asked = new URLSearchParams(window.location.search).get('channel') ?? '';
    setHandle(asked.toLowerCase() === OWN_CHANNEL ? '' : asked);
  }, []);
  return handle;
};
