import type { Metadata, Viewport } from 'next';
import { GeistSans } from 'geist/font/sans';
import localFont from 'next/font/local';
import type { ReactNode } from 'react';
import { LiveProvider } from '@/components/live/live-provider';
import { Footer } from '@/components/shell/footer';
import { Navbar } from '@/components/shell/navbar';
import { MotionSettings } from '@/components/ui/motion-settings';
import { absolute, site } from '@/lib/site';
import './globals.css';

// Not preloaded: the first screen has almost no code on it.
const GeistMono = localFont({
  src: '../node_modules/geist/dist/fonts/geist-mono/GeistMono-Variable.woff2',
  variable: '--font-geist-mono',
  weight: '100 900',
  preload: false,
});

export const metadata: Metadata = {
  metadataBase: new URL(absolute('/')),
  title: { default: site.title, template: `%s | ${site.name}` },
  description: site.description,
  applicationName: site.name,
  openGraph: {
    type: 'website',
    siteName: site.name,
    locale: 'en_US',
    images: [
      {
        url: absolute('/og.png'),
        width: 1200,
        height: 630,
        alt: 'DJL Stream, the live streaming platform you own',
      },
    ],
  },
  twitter: { card: 'summary_large_image' },
};

export const viewport: Viewport = { themeColor: '#100f0d', colorScheme: 'dark' };

const RootLayout = ({ children }: { children: ReactNode }) => (
  <html lang="en" className={`${GeistSans.variable} ${GeistMono.variable}`}>
    <body>
      <noscript>
        <style>{'[data-reveal]{opacity:1!important;transform:none!important}'}</style>
      </noscript>
      <a
        href="#main"
        className="fixed top-3 left-3 z-[60] -translate-y-20 opacity-0 focus:opacity-100 rounded-full bg-text px-5 py-2.5 font-medium text-bg focus:translate-y-0"
      >
        Skip to content
      </a>
      <MotionSettings>
        <LiveProvider>
          <Navbar />
          <main id="main">{children}</main>
          <Footer />
        </LiveProvider>
      </MotionSettings>
    </body>
  </html>
);

export default RootLayout;
