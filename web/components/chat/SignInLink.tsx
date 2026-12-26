import { FC, ReactNode } from 'react';
import Link from 'next/link';
import { withNext } from '../platform/account/nextPath';

export type SignInLinkProps = {
  className?: string;
  children: ReactNode;
};

// An embed is part of a page somewhere else, so it opens the site in a tab of
// its own. Only drawn in the browser, like the rest of the chat.
export const SignInLink: FC<SignInLinkProps> = ({ className, children }) => {
  const { pathname } = window.location;
  const isEmbed = pathname.startsWith('/embed');
  return (
    <Link
      href={withNext('/signin', isEmbed ? '/main' : pathname)}
      target={isEmbed ? '_blank' : undefined}
      className={className}
    >
      {children}
    </Link>
  );
};
