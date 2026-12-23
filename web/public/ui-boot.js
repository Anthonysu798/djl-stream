// Applies the admin's saved choices before first paint. A file rather than an
// inline script because the server's Content-Security-Policy blocks inline
// scripts. Loaded by pages/_document.tsx on admin pages only. The keys mirror
// components/theme/uiTheme.ts and components/admin/shell/useSidebarRail.ts.
(function () {
  var root = document.documentElement;
  var stored = {};
  try {
    stored.theme = localStorage.getItem('djl-ui-theme');
    stored.rail = localStorage.getItem('djl-admin-rail');
  } catch {
    // Storage can be blocked. The system preference still applies.
  }
  var theme = stored.theme;
  if (theme !== 'dark' && theme !== 'light') {
    theme = matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
  }
  root.dataset.theme = theme;
  if (stored.rail === '1') root.dataset.adminRail = '';
})();
