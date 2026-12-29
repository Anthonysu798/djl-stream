import React, { FC } from 'react';
import videojs from 'video.js';
import type VideoJsPlayer from 'video.js/dist/types/player';
import { useSelectedLanguage, useTranslation } from '../../../utils/i18n';
import { shortcutsOn } from '../../../utils/shortcuts';
import { Localization } from '../../../types/localization';
import styles from './VideoJS.module.scss';

const { Page, Player, unmute } = Localization.Frontend;

// What video.js calls each control, our own string for it, and the key that
// does the same.
const CONTROL_TEXT: Record<string, [key: string, shortcut?: string]> = {
  // The names of the whole player and of its spinner, for screen readers.
  'Video Player': [Player.name],
  '{1} is loading.': [Page.connecting],
  'Play Video': [Player.play, 'Space'],
  Play: [Player.play, 'Space'],
  Pause: [Player.pause, 'Space'],
  Mute: [Player.mute, 'M'],
  Unmute: [unmute, 'M'],
  Fullscreen: [Player.fullscreen, 'F'],
  'Exit Fullscreen': [Player.exitFullscreen, 'F'],
  'Picture-in-Picture': [Player.pictureInPicture, 'I'],
  'Exit Picture-in-Picture': [Player.exitPictureInPicture, 'I'],
  'Playing in picture-in-picture': [Player.playingInPictureInPicture],
  'Volume Level': [Player.volume],
  LIVE: [Player.live],
  'Seek to live, currently playing live': [Player.atLiveEdge],
  'Seek to live, currently behind live': [Player.goToLive],
  Settings: [Player.settings],
  Auto: [Player.qualityAuto],
  'Minimize latency': [Player.minimizeLatency],
  'Experimental: slightly speeds up playback to keep you closer to live': [
    Player.minimizeLatencyHint,
  ],
};

export type VideoJSProps = {
  options: any;
  onReady: (player: VideoJsPlayer, vjsInstance: typeof videojs) => void;
};

export const VideoJS: FC<VideoJSProps> = ({ options, onReady }) => {
  const containerRef = React.useRef<HTMLDivElement | null>(null);
  const playerRef = React.useRef<VideoJsPlayer | null>(null);
  const { t } = useTranslation();

  const { lang } = useSelectedLanguage();

  const translateControls = (vjs: typeof videojs) => {
    const hasShortcuts = shortcutsOn();
    vjs.addLanguage(
      lang,
      Object.fromEntries(
        Object.entries(CONTROL_TEXT).map(([name, [key, shortcut]]) => [
          name,
          shortcut && hasShortcuts ? `${t(key)} (${shortcut})` : t(key),
        ]),
      ),
    );
  };

  React.useEffect(() => {
    // Disposing the player takes its element out of the page, so every player
    // gets an element of its own instead of one that React renders.
    const videoElement = document.createElement('video');
    videoElement.className = `video-js vjs-big-play-centered vjs-show-big-play-button-on-pause ${styles.player} vjs-djl-stream`;
    containerRef.current.appendChild(videoElement);

    translateControls(videojs);
    const finalOptions = {
      ...options,
      language: lang,
      noUITitleAttributes: true, // Prevents videojs from adding a title attribute to UI elements, thus preventing "double tooltips".
    };
    const player: VideoJsPlayer = videojs(videoElement, finalOptions, () => {
      // It may have been disposed before it got this far.
      if (player.isDisposed()) return undefined;
      console.debug('player is ready');
      return onReady && onReady(player, videojs);
    });
    playerRef.current = player;

    player.on('xhr-hooks-ready', () => {
      const cachebusterRequestHook = o => {
        const { uri } = o;
        let updatedURI = uri;
        if (o.uri.match('m3u8')) {
          const u = uri.startsWith('http')
            ? new URL(uri)
            : new URL(uri, window.location.protocol + window.location.host);
          const cachebuster = Math.random().toString(16).slice(2, 8);
          u.searchParams.append('cachebust', cachebuster);
          updatedURI = u.toString();
        }
        return {
          ...o,
          uri: updatedURI,
        };
      };
      (player.tech({ IWillNotUseThisInPlugins: true }) as any)?.vhs.xhr.onRequest(
        cachebusterRequestHook,
      );
    });

    player.autoplay(options.autoplay);
    player.src(options.sources);

    // Left alone, a player keeps asking for the playlist after the stream ends.
    return () => {
      player.dispose();
      playerRef.current = null;
    };
  }, []);

  // The viewer's language loads after the page, usually after the player too.
  React.useEffect(() => {
    translateControls(videojs);
    playerRef.current?.language(lang);
  }, [lang]);

  return <div ref={containerRef} style={{ display: 'contents' }} />;
};
