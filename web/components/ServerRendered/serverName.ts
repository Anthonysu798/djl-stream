type Hydrated = { configHydration?: string };

// The name of the site for the title of the home page, before anything was
// asked for. The server fills it in, see webserver/handlers/index.go: without a
// browser this is the place for it, and in one it is what came with the page.
export const serverName = (browser: Hydrated | undefined): string | undefined => {
  if (!browser) return '{{.Name}}';
  try {
    return JSON.parse(browser.configHydration).name;
  } catch {
    // Somebody came here from another page, which has nothing filled in.
    return undefined;
  }
};
