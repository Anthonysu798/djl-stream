// The address broadcasting software publishes to, built from the host the admin
// is being viewed on.
export const streamUrl = (rtmpServerPort: string | number): string => {
  const host = global.window?.location.hostname;
  return host && rtmpServerPort ? `rtmp://${host}:${rtmpServerPort}/live` : '';
};
