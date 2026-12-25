import Bowser from 'bowser';

export type Device = {
  browser?: string;
  system?: string;
  kind: 'phone' | 'tablet' | 'computer';
};

// What somebody would call the device behind a user agent.
export const deviceOf = (userAgent: string): Device => {
  if (!userAgent) return { kind: 'computer' };
  const { browser, os, platform } = Bowser.parse(userAgent);
  const kinds: Record<string, Device['kind']> = { mobile: 'phone', tablet: 'tablet' };
  return { browser: browser.name, system: os.name, kind: kinds[platform.type] ?? 'computer' };
};
