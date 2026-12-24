'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import type { ComponentProps } from 'react';
import { asset } from '@/lib/site';

// A link that may lead to a part of the landing page. On that page the browser
// follows it itself, which takes the keyboard along: the next Tab goes on from
// there. From other pages the router does, so that a live stream goes on.
export const SectionLink = ({ href, ...props }: ComponentProps<'a'> & { href: string }) =>
  usePathname() === '/' && href.startsWith('/#') ? (
    <a href={asset(href)} {...props} />
  ) : (
    <Link href={href} {...props} />
  );
