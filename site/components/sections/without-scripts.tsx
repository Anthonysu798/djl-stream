// The page without JavaScript. Tabs and folded demos are laid open, every step
// has its own picture, buttons that could do nothing are gone, and the rest of
// the demos look switched off.
const css = `
[data-script], [data-try], main [aria-label^="Copy"] { display: none !important }
[data-idle] { opacity: .55; pointer-events: none }
[data-tried] { display: flex !important }
[data-tab-panel] { display: block !important; visibility: visible !important; opacity: 1 !important; grid-area: auto !important }
[data-tab-panel] + [data-tab-panel] { margin-top: 1rem }
[data-steps] { display: block !important }
[data-steps] li { min-height: 0 !important; padding-bottom: 3rem }
[data-step-words] { opacity: 1 !important }
[data-step-own] { display: block !important; max-width: 46rem }
[data-step-shared] { display: none !important }
`;

export const WithoutScripts = () => (
  <noscript>
    <style>{css}</style>
  </noscript>
);
