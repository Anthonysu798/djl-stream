import { fireEvent } from '@testing-library/react';
import videojs from 'video.js';
import { createVideoSettingsMenuButton } from '../components/video/settings-menu';

test('Escape closes the settings of the player and gives the focus back', () => {
  const video = document.createElement('video');
  document.body.appendChild(video);
  const player = videojs(video, { controls: true });
  const menu = createVideoSettingsMenuButton(
    player,
    videojs,
    [
      { index: 0, name: '720p' },
      { index: 1, name: '360p' },
    ],
    () => true,
  ) as { el: () => HTMLElement };
  player.el().appendChild(menu.el());

  const button = menu.el().querySelector('button');
  button.focus();
  fireEvent.click(button);
  expect(button).toHaveAttribute('aria-expanded', 'true');
  const item = menu.el().querySelector<HTMLElement>('.vjs-menu-item');
  item.focus();
  expect(item).toHaveFocus();
  fireEvent.keyDown(item, { key: 'Escape' });
  expect(button).toHaveAttribute('aria-expanded', 'false');
  expect(button).toHaveFocus();
  player.dispose();
});
