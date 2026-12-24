/* eslint-disable no-restricted-globals */
// Shows push notifications. The site's service worker, /sw.js, imports this file
// (see build-scripts/generate-sw.js). It stays at this address for browsers that
// registered it as a worker of its own under an older release.
self.addEventListener('activate', event => {
  console.log('DJL Stream service worker activated', event);
});

self.addEventListener('install', event => {
  console.log('installing DJL Stream service worker...', event);
});

self.addEventListener('push', event => {
  const data = JSON.parse(event.data.text());
  const { title, body, icon, tag } = data;
  const options = {
    title: title || 'Live!',
    body: body || 'This live stream has started.',
    icon: icon || '/logo/external',
    tag,
  };

  event.waitUntil(self.registration.showNotification(options.title, options));
});

self.addEventListener('notificationclick', event => {
  clients.openWindow('/');
});
