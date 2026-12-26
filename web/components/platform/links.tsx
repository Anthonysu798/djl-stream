import { AnchorHTMLAttributes, FC, ReactNode, useEffect, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/router';
import { useAddressReady } from '../../utils/useAddressReady';

type LinkProps = Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'href'> & { children: ReactNode };

// The page of a channel is /<username> and of a category /category/<slug>, but
// the export has one page for each kind. Naming both the page and the address
// keeps the browser from loading everything again.
export const channelRoute = (handle: string) => ({
  href: { pathname: '/channel', query: { handle } },
  as: `/${encodeURIComponent(handle)}/`,
});

export const categoryRoute = (slug: string) => ({
  href: { pathname: '/category', query: { slug } },
  as: `/category/${encodeURIComponent(slug)}/`,
});

export const ChannelLink: FC<LinkProps & { handle: string }> = ({ handle, children, ...rest }) => (
  <Link {...channelRoute(handle)} {...rest}>
    {children}
  </Link>
);

export const CategoryLink: FC<LinkProps & { slug: string }> = ({ slug, children, ...rest }) => (
  <Link {...categoryRoute(slug)} {...rest}>
    {children}
  </Link>
);

// The last part of the address: the username on the page of a channel, the slug
// on the page of a category. Empty until the router knows the address.
export const useAddressName = (): string => {
  const { asPath } = useRouter();
  const isReady = useAddressReady();
  if (!isReady) return '';
  const last = asPath.split(/[?#]/)[0].split('/').filter(Boolean).pop();
  try {
    return decodeURIComponent(last ?? '');
  } catch {
    return '';
  }
};

// The address somebody is at, for links that lead back here. It is the home page
// until the page has loaded: an exported page can't know its address before.
export const useHere = (): string => {
  const { asPath } = useRouter();
  const [here, setHere] = useState('/');
  useEffect(() => setHere(asPath), [asPath]);
  return here;
};
