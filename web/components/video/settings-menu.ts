/* eslint-disable max-classes-per-file */
import { getLocalStorage } from '../../utils/localStorage';

export const LATENCY_COMPENSATION_ENABLED = 'latencyCompensatorEnabled';

// video.js turns a finger's click into its own "tap", and never sends both.
const PRESS = ['tap', 'click'];

// VideoJS.tsx holds the translations for these.
const AUTO = 'Auto';
const LATENCY = 'Minimize latency';
const LATENCY_HINT = 'Experimental: slightly speeds up playback to keep you closer to live';

export function createVideoSettingsMenuButton(
  player,
  videojs,
  qualities,
  latencyItemPressed: () => boolean,
): unknown {
  const VjsMenuItem = videojs.getComponent('MenuItem');
  const MenuItem = videojs.getComponent('MenuItem');
  const MenuButtonClass = videojs.getComponent('MenuButton');

  class MenuSeparator extends VjsMenuItem {
    // eslint-disable-next-line no-useless-constructor
    constructor(p: unknown, options: { selectable: boolean }) {
      super(p, options);
    }

    createEl(tag = 'li', props = {}, attributes = {}) {
      const el = super.createEl(tag, props, attributes);
      el.classList.add('vjs-menu-separator');
      el.innerHTML = '';
      return el;
    }
  }

  // The "Minimize latency" toggle renders its own switch so the state
  // is obvious at a glance, instead of relying on the subtle vjs-selected
  // styling.
  class LowLatencyMenuItem extends VjsMenuItem {
    // eslint-disable-next-line no-useless-constructor
    constructor(p: unknown, options: { selectable: boolean; label: string }) {
      super(p, options);
    }

    createEl(tag = 'button', props = {}, attributes = {}) {
      const el = super.createEl(tag, props, attributes);
      el.setAttribute('title', this.localize(LATENCY_HINT));
      el.classList.add('vjs-latency-item');
      el.innerHTML =
        '<span class="vjs-latency-row">' +
        '<span class="vjs-menu-item-text"></span>' +
        '<span class="vjs-latency-switch" aria-hidden="true"></span>' +
        '</span>';
      el.querySelector('.vjs-menu-item-text').textContent = this.localize(LATENCY);
      return el;
    }

    setToggleState(enabled: boolean) {
      this.selected(enabled);
    }
  }

  const lowLatencyItem = new LowLatencyMenuItem(player, {
    selectable: true,
    label: LATENCY,
  });
  // Reflect the saved preference: the player auto-starts the compensator
  // from local storage, and the menu item should agree with it on load.
  lowLatencyItem.setToggleState(getLocalStorage(LATENCY_COMPENSATION_ENABLED) === 'true');
  lowLatencyItem.on(PRESS, () => {
    const enabled: boolean = latencyItemPressed();
    lowLatencyItem.setToggleState(enabled);
  });

  // The viewer's language arrives after the player does, and video.js does not
  // translate a menu item again.
  const relabel = (item, text: string) => {
    // eslint-disable-next-line no-param-reassign
    item.$('.vjs-menu-item-text').textContent = player.localize(text);
  };
  player.on('languagechange', () => {
    relabel(lowLatencyItem, LATENCY);
    lowLatencyItem.setAttribute('title', player.localize(LATENCY_HINT));
  });

  const separator = new MenuSeparator(player, {
    selectable: false,
  });

  class MenuButton extends MenuButtonClass {
    constructor() {
      super(player);
    }

    // video.js means to do this itself, but its check for the key never holds.
    handleSubmenuKeyDown(event: KeyboardEvent) {
      super.handleSubmenuKeyDown(event);
      if (event.key === 'Escape') this.menuButton_.focus();
    }

    // eslint-disable-next-line class-methods-use-this
    createItems() {
      const tech = player.tech({ IWillNotUseThisInPlugins: true });

      const defaultAutoItem = new MenuItem(player, {
        selectable: true,
        selected: true,
        label: AUTO,
      });

      player.on('languagechange', () => relabel(defaultAutoItem, AUTO));

      const items = Array(qualities.length);
      qualities.forEach(item => {
        items[item.index] = new MenuItem(player, {
          selectable: true,
          label: item.name,
        });
      });

      for (let i = 0; i < items.length; i += 1) {
        const item = items[i];
        // Quality selected
        item.on(PRESS, () => {
          // If for some reason tech doesn't exist, then don't do anything
          if (!tech) {
            console.warn('Invalid attempt to access null player tech');
            return;
          }
          // Only enable and highlight this single, selected representation.
          tech.vhs.representations().forEach((rep, index) => {
            const isCurrent: boolean = index === i;
            rep.enabled(isCurrent);
            items[index].selected(isCurrent);
          });
          defaultAutoItem.selected(false);
        });
      }

      defaultAutoItem.on(PRESS, () => {
        // Re-enable all representations.
        tech.vhs.representations().forEach(rep => {
          rep.enabled(true);
        });
        // Only highlight "Auto"
        items.forEach(item => item.selected(false));
        defaultAutoItem.selected(true);
      });

      const supportsLatencyCompensator = !!tech && !!tech.vhs;

      // Only show the quality selector if there is more than one option.
      if (qualities.length < 2 && supportsLatencyCompensator) {
        return [lowLatencyItem];
      }

      // The index is the place of a quality in the playlist, not in the menu.
      const shown = qualities.map(({ index }) => items[index]);

      if (qualities.length > 1 && supportsLatencyCompensator) {
        return [defaultAutoItem, ...shown, separator, lowLatencyItem];
      }
      if (!supportsLatencyCompensator && qualities.length === 1) {
        return [];
      }

      return [defaultAutoItem, ...shown];
    }
  }

  const menuButton = new MenuButton();
  // Names the button itself and gives it the tooltip its neighbours have.
  menuButton.menuButton_.controlText('Settings');

  menuButton.addClass('vjs-quality-selector');

  return menuButton;
}
