// Applies saved choices before first paint. A file rather than an inline script
// because the server's Content-Security-Policy blocks inline scripts. Loaded by
// pages/_document.tsx. The keys mirror components/theme/uiTheme.ts,
// components/admin/shell/useSidebarRail.ts, components/platform/Shell/useRail.ts
// and utils/i18n.ts, and the languages the ones in i18n/languages.ts.
(function () {
  var root = document.documentElement;
  var isAdmin = /^\/admin(\/|$)/.test(location.pathname);
  var stored = {};
  try {
    stored.theme = localStorage.getItem('djl-ui-theme');
    stored.adminRail = localStorage.getItem('djl-admin-rail');
    stored.rail = localStorage.getItem('djl-rail');
    stored.language = localStorage.getItem('djl-language');
  } catch {
    // Storage can be blocked. The defaults still apply.
  }
  var theme = stored.theme;
  if (theme !== 'dark' && theme !== 'light') {
    theme = isAdmin && matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
  }
  root.dataset.theme = theme;
  if (isAdmin) {
    if (stored.adminRail === '1') root.dataset.adminRail = '';
  } else if (stored.rail === '1') {
    root.dataset.rail = '';
  }
  var language = stored.language || navigator.language || 'en';
  if (/^(ar|ckb|fa|he|iw|ps|sd|ug|ur)(-|$)/i.test(language)) root.dir = 'rtl';
  // The page is exported in English. Whoever reads another language does not get
  // to see it switch: it stays hidden until the texts are there, but not for long.
  if (!/^en(-|$)/i.test(language)) {
    root.dataset.languagePending = '';
    setTimeout(function () {
      delete root.dataset.languagePending;
    }, 2500);
  }
})();
