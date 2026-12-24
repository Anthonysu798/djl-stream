import type { NextConfig } from 'next';

// The site is a folder of static files. On GitHub Pages it lives below the
// repository's name, so the address prefix comes from the build.
const config: NextConfig = {
  output: 'export',
  basePath: process.env.SITE_BASE_PATH || '',
  // lib/site.ts reads these in the browser too.
  env: {
    SITE_BASE_PATH: process.env.SITE_BASE_PATH || '',
    SITE_ORIGIN: process.env.SITE_ORIGIN || '',
  },
  trailingSlash: true,
  images: { unoptimized: true },
  reactStrictMode: true,
  // Instructions for agents are in the repository's own AGENTS.md.
  experimental: { agentUpgrade: false },
};

export default config;
