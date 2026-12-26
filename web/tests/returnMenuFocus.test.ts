import { returnMenuFocus } from '../utils/returnMenuFocus';

const setUp = () => {
  document.body.innerHTML = '<button class="ant-dropdown-open">Menu</button><div id="item"></div>';
  const button = document.querySelector('button');
  const pressed = jest.fn();
  button.addEventListener('click', pressed);
  const item = document.getElementById('item');
  const choose = () => returnMenuFocus(false, { source: 'menu' });
  return { button, pressed, item, choose };
};

describe('choosing an item of a menu', () => {
  it('with Enter does not open the menu again', () => {
    const { button, pressed, item, choose } = setUp();
    item.addEventListener('keydown', choose);
    item.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    expect(document.activeElement).toBe(button);

    // What the browser does with the same key press.
    button.click();
    expect(pressed).not.toHaveBeenCalled();

    button.dispatchEvent(new KeyboardEvent('keyup', { key: 'Enter', bubbles: true }));
    button.click();
    expect(pressed).toHaveBeenCalledTimes(1);
  });

  it('with the mouse leaves the button as it is', () => {
    const { button, pressed, item, choose } = setUp();
    item.addEventListener('click', choose);
    item.click();
    expect(document.activeElement).toBe(button);
    button.click();
    expect(pressed).toHaveBeenCalledTimes(1);
  });
});
