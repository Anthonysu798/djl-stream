import type { NextConfig } from 'next';

// The site is a folder of static files. On GitHub Pages it lives below the
// repository's name, so the address prefix comes from the build.
const config: NextConfig = {
  output: 'export',
  basePath: process.env.SITE_BASE_PATH || '',
  trailingSlash: true,
  images: { unoptimized: true },
  reactStrictMode: true,
};

export default config;
