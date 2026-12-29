import { activatesControl } from '../utils/hotkeys';

test('Space is for the control or the messages that have the focus, and else for the video', () => {
  document.body.innerHTML = `
    <main id="page"></main>
    <button><span id="button"></span></button>
    <div data-virtuoso-scroller="true" id="messages"><p id="message"></p></div>`;
  const isForIt = (id: string) => {
    let answer = false;
    const listen = (event: KeyboardEvent) => {
      answer = activatesControl(event);
    };
    document.addEventListener('keydown', listen);
    document
      .getElementById(id)
      .dispatchEvent(new KeyboardEvent('keydown', { key: ' ', bubbles: true }));
    document.removeEventListener('keydown', listen);
    return answer;
  };
  expect(['page', 'button', 'messages', 'message'].filter(isForIt)).toEqual([
    'button',
    'messages',
    'message',
  ]);
});
