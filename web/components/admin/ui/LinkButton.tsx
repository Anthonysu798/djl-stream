import { FC, MouseEvent } from 'react';
import { Button, ButtonProps } from 'antd';
import { useRouter } from 'next/router';

// A button that goes to another admin page. It is a real link, so it can be
// opened in a new tab, and navigates in place on a plain click.
export const LinkButton: FC<ButtonProps & { href: string }> = ({ href, ...props }) => {
  const router = useRouter();
  const navigate = (event: MouseEvent) => {
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    router.push(href);
  };
  return <Button {...props} href={href} onClick={navigate} />;
};
