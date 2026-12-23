import { FC, MouseEvent } from 'react';
import { Button, ButtonProps } from 'antd';
import { useRouter } from 'next/router';

export type LinkButtonProps = Omit<ButtonProps, 'href' | 'onClick'> & { href: string };

// A real link that looks like a button and navigates without a page load.
// Modified clicks keep the browser's own behaviour, such as opening a tab.
export const LinkButton: FC<LinkButtonProps> = ({ href, ...props }) => {
  const router = useRouter();
  const onClick = (event: MouseEvent) => {
    if (!router || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    router.push(href);
  };
  return <Button {...props} href={href} onClick={onClick} />;
};
