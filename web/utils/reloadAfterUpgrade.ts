const KEY = 'reloaded-for';

// The address of a script or stylesheet of the web build that failed to load.
function failedFile(event: Event): string | undefined {
  const { target } = event;
  let address = '';
  if (target instanceof HTMLScriptElement) address = target.src;
  if (target instanceof HTMLLinkElement) address = target.href;
  return address.includes('/_next/static/') ? address : undefined;
}

// An upgraded server no longer has the files of the page that is still open in a
// tab, such as the player of a page that waited for the stream. Load the new
// page then. A file can also fail because the connection is gone, when a reload
// would only lose the page, so ask the server first. Once for each file, so a
// file that is really missing can't cause a loop.
async function check(event: Event, reload: () => void) {
  const address = failedFile(event);
  if (!address || sessionStorage.getItem(KEY) === address) return;
  try {
    const { status } = await fetch(address, { method: 'HEAD', cache: 'no-store' });
    if (status !== 404) return;
    sessionStorage.setItem(KEY, address);
  } catch {
    return;
  }
  reload();
}

export function reloadAfterUpgrade(reload = () => window.location.reload()) {
  const onError = (event: Event) => {
    check(event, reload);
  };
  // Failed files don't bubble, so listen on the way down.
  window.addEventListener('error', onError, true);
  return () => window.removeEventListener('error', onError, true);
}
