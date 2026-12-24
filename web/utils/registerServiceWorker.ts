async function register() {
  try {
    await navigator.serviceWorker.register('/sw.js');
  } catch (error) {
    // Browsers refuse it in some embeds. The page works without it.
    console.warn('The service worker could not be registered:', error);
  }
}

function registerWhenIdle() {
  if ('requestIdleCallback' in window) {
    window.requestIdleCallback(register, { timeout: 10000 });
  } else {
    // Safari has no idle callback.
    setTimeout(register, 3000);
  }
}

// Registers the site's one service worker, which precaches the viewer's files
// and shows push notifications. It waits until the page has loaded and the
// browser is idle, so its downloads never hold up the page or the stream.
export function registerServiceWorker() {
  if (!('serviceWorker' in navigator)) return;
  if (document.readyState === 'complete') {
    registerWhenIdle();
  } else {
    window.addEventListener('load', registerWhenIdle, { once: true });
  }
}
