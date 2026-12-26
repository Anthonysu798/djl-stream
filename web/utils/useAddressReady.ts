import { useSyncExternalStore } from 'react';
import { useRouter } from 'next/router';

const never = () => () => undefined;

// Whether the address can be read. The router says so from the start for a page
// without a query, but the exported HTML was made without knowing it, and React
// throws a page away that begins with something else. So the answer is no until the
// page has taken over the HTML. A page that is opened by a link knows it at once.
export const useAddressReady = (): boolean => {
  const { isReady } = useRouter();
  const hasTakenOver = useSyncExternalStore(
    never,
    () => true,
    () => false,
  );
  return isReady && hasTakenOver;
};
