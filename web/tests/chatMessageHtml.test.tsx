import { render } from '@testing-library/react';
import { ChatActionMessage } from '../components/chat/ChatActionMessage/ChatActionMessage';
import { ChatSocialMessage } from '../components/chat/ChatSocialMessage/ChatSocialMessage';
import { ChatSocialMessage as Message } from '../interfaces/chat-social-message.model';

// What an older server may have saved to its chat history.
const hostile =
  '<strong>Alice</strong><script>alert(1)</script><img src="/x.png" onerror="alert(1)"><iframe src="/admin/"></iframe><a href="javascript:alert(1)">x</a>';

const social = (link: string): Message =>
  ({
    body: hostile,
    title: 'alice@example.com',
    image: '',
    link,
    type: 'FEDIVERSE_ENGAGEMENT_FOLLOW',
  }) as unknown as Message;

test.each([
  ['action', <ChatActionMessage body={hostile} />],
  ['social', <ChatSocialMessage message={social('https://example.com/@alice')} />],
])('an %s message shows formatting and runs nothing', (_, message) => {
  const { container } = render(message);
  expect(container.querySelector('strong').textContent).toBe('Alice');
  expect(container.querySelector('script, iframe, [onerror], [href^="javascript"]')).toBeNull();
});

test.each([
  ['https://example.com/@alice', 'https://example.com/@alice'],
  // eslint-disable-next-line no-script-url
  ['javascript:alert(1)', null],
  ['', null],
])('a social message links to %s as %s', (link, href) => {
  const { container } = render(<ChatSocialMessage message={social(link)} />);
  expect(container.querySelector('a.chat-message_social').getAttribute('href')).toBe(href);
});
