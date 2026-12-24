/* eslint-disable max-classes-per-file */
import React, { FC, useContext, useEffect, useState } from 'react';
import { useAtom, useAtomValue } from 'jotai';
import { useHotkeys } from 'react-hotkeys-hook';
import classNames from 'classnames';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import { activatesControl, hotkeysPaused } from '../../../utils/hotkeys';
import { VideoJS } from '../VideoJS/VideoJS';
import ViewerPing from '../viewer-ping';
import { VideoPoster } from '../VideoPoster/VideoPoster';
import { ReconnectingNotice } from '../ReconnectingNotice/ReconnectingNotice';
import { getLocalStorage, setLocalStorage } from '../../../utils/localStorage';
import { AutoplaySetting, autoplayModeForSetting } from '../../../utils/autoplay';
import {
  isVideoPlayingAtom,
  clockSkewAtom,
  serverStatusState,
} from '../../stores/ClientConfigStore';
import PlaybackMetrics from '../metrics/playback';
import { createVideoSettingsMenuButton, LATENCY_COMPENSATION_ENABLED } from '../settings-menu';
import LatencyCompensator from '../latencyCompensator';
import { StallWatchdog } from '../stallWatchdog';
import styles from './StreamPlayer.module.scss';
import { VideoSettingsServiceContext } from '../../../services/video-settings-service';
import { ComponentError } from '../../ui/ComponentError/ComponentError';

const PLAYER_VOLUME = 'djl_stream_volume';

// video.js stops key events at whichever of its controls has focus, so after a
// click on one of them the shortcuts only work when they listen on the way down.
const SHORTCUT_OPTIONS = {
  enableOnContentEditable: false,
  ignoreEventWhen: hotkeysPaused,
  eventListenerOptions: { capture: true },
};

const ping = new ViewerPing();
let playbackMetrics = null;
let latencyCompensator = null;
let latencyCompensatorEnabled = false;

export type StreamPlayerProps = {
  source: string;
  online: boolean;
  initiallyMuted?: boolean;
  autoplay?: AutoplaySetting;
  title: string;
  className?: string;
};

export const StreamPlayer: FC<StreamPlayerProps> = ({
  source,
  online,
  initiallyMuted = false,
  autoplay = AutoplaySetting.Off,
  title,
  className,
}) => {
  const VideoSettingsService = useContext(VideoSettingsServiceContext);
  const playerRef = React.useRef(null);
  const [videoPlaying, setVideoPlaying] = useAtom(isVideoPlayingAtom);
  const clockSkew = useAtomValue(clockSkewAtom);
  const { reconnecting = false } = useAtomValue(serverStatusState);
  const reconnectingRef = React.useRef(reconnecting);
  reconnectingRef.current = reconnecting;
  // The player has run out of video.
  const [stalled, setStalled] = useState(false);
  const [interrupted, setInterrupted] = useState(false);

  // A persisted volume of 0 is a mute the viewer chose on a previous visit
  // (handleVolume stores muted as 0). Restoring it is a manual mute, not an
  // autoplay one, so the big unmute overlay stays away. Read once at render;
  // guarded because this runs during render (no window during SSR).
  const savedVolume = typeof window !== 'undefined' ? getLocalStorage(PLAYER_VOLUME) : null;
  const startedMutedByViewer = savedVolume !== null && Number(savedVolume) === 0;

  const setSavedVolume = () => {
    try {
      playerRef.current.volume(getLocalStorage(PLAYER_VOLUME) || 1);
    } catch (err) {
      console.warn(err);
    }
  };

  const handleVolume = () => {
    setLocalStorage(PLAYER_VOLUME, playerRef.current.muted() ? 0 : playerRef.current.volume());
  };

  const togglePlayback = () => {
    if (!playerRef.current) return;
    if (playerRef.current.paused()) {
      playerRef.current.play();
    } else {
      playerRef.current.pause();
    }
  };

  // A mute restored from a previous visit is a volume of 0, so unmuting then
  // needs a volume to return to.
  const toggleMute = () => {
    const player = playerRef.current;
    if (!player) return;
    const inaudible = player.muted() || player.volume() === 0;
    player.muted(!inaudible);
    if (inaudible && player.volume() === 0) player.volume(0.7);
  };

  const changeVolume = (step: number) => {
    const player = playerRef.current;
    if (!player) return;
    player.volume(player.volume() + step);
    if (step > 0) player.muted(false);
  };

  const toggleFullScreen = () => {
    if (!playerRef.current) return;
    if (playerRef.current.isFullscreen()) {
      playerRef.current.exitFullscreen();
    } else {
      playerRef.current.requestFullscreen();
    }
  };

  const togglePictureInPicture = () => {
    const player = playerRef.current;
    if (!player || !document.pictureInPictureEnabled) return;
    const change = player.isInPictureInPicture()
      ? player.exitPictureInPicture()
      : player.requestPictureInPicture();
    // Browsers refuse before the first frame has loaded.
    change?.catch?.(() => {});
  };

  const startLatencyCompensator = () => {
    if (latencyCompensator) {
      // Fully tear down the old instance so its check timer doesn't leak.
      latencyCompensator.disable();
    }

    latencyCompensatorEnabled = true;

    latencyCompensator = new LatencyCompensator(playerRef.current);
    latencyCompensator.setClockSkew(clockSkew);
    latencyCompensator.enable();
    setLocalStorage(LATENCY_COMPENSATION_ENABLED, true);
  };

  const stopLatencyCompensator = () => {
    if (latencyCompensator) {
      latencyCompensator.disable();
    }
    latencyCompensator = null;
    latencyCompensatorEnabled = false;
    setLocalStorage(LATENCY_COMPENSATION_ENABLED, false);
  };

  // Toggle minimized latency mode. Return the new state.
  const toggleLatencyCompensator = () => {
    if (latencyCompensatorEnabled) {
      stopLatencyCompensator();
    } else {
      startLatencyCompensator();
    }
    return latencyCompensatorEnabled;
  };

  const setupLatencyCompensator = player => {
    const tech = player.tech({ IWillNotUseThisInPlugins: true });

    // VHS is required.
    if (!tech || !tech.vhs) {
      return;
    }

    const latencyCompensatorEnabledSaved = getLocalStorage(LATENCY_COMPENSATION_ENABLED);

    if (latencyCompensatorEnabledSaved === 'true' && tech && tech.vhs) {
      startLatencyCompensator();
    } else {
      stopLatencyCompensator();
    }
  };

  const createSettings = async (player, videojs) => {
    const videoQualities = await VideoSettingsService.getVideoQualities();
    // The stream may have ended, and the player with it, during the request.
    if (player.isDisposed()) {
      return;
    }
    const menuButton = createVideoSettingsMenuButton(
      player,
      videojs,
      videoQualities,
      toggleLatencyCompensator,
    );
    player.controlBar.addChild(
      menuButton,
      {},
      // eslint-disable-next-line no-underscore-dangle
      player.controlBar.children_.length - 2,
    );
    setupLatencyCompensator(player);
  };

  const setupAirplay = (player, videojs) => {
    // eslint-disable-next-line no-prototype-builtins
    if (window.hasOwnProperty('WebKitPlaybackTargetAvailabilityEvent')) {
      const VJSButtonClass = videojs.getComponent('Button');

      class ConcreteButtonClass extends VJSButtonClass {
        constructor() {
          super(player);
        }

        // eslint-disable-next-line class-methods-use-this
        handleClick() {
          try {
            const videoElement = document.getElementsByTagName('video')[0];
            (videoElement as any).webkitShowPlaybackTargetPicker();
          } catch (e) {
            console.error(e);
          }
        }
      }

      const ccbc = new ConcreteButtonClass();
      // Before the fullscreen button, which people look for at the end.
      const concreteButtonInstance = player.controlBar.addChild(
        ccbc,
        {},
        player.controlBar.children().length - 1,
      );
      concreteButtonInstance.addClass('vjs-airplay');
      concreteButtonInstance.controlText('AirPlay');
    }
  };

  const setupUnmuteButton = (player, videojs) => {
    const VJSButtonClass = videojs.getComponent('Button');

    class UnmuteButton extends VJSButtonClass {
      constructor() {
        super(player);
      }

      // eslint-disable-next-line class-methods-use-this
      handleClick() {
        player.muted(false);
        if (player.volume() === 0) {
          const saved = parseFloat(getLocalStorage(PLAYER_VOLUME));
          player.volume(saved > 0 ? saved : 0.7);
        }
      }
    }

    const unmuteButton = new UnmuteButton();
    unmuteButton.addClass('vjs-big-unmute-button');
    unmuteButton.controlText('Unmute');
    // Hugeicons' muted speaker with its body filled, as this one is seen from
    // further away than the control bar. Inlined because the button renders into
    // video.js DOM, outside React.
    const iconPlaceholder = unmuteButton.el().querySelector('.vjs-icon-placeholder');
    if (iconPlaceholder) {
      iconPlaceholder.innerHTML =
        '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false"><path fill="currentColor" d="M14 14.8135V9.18646C14 6.04126 14 4.46866 13.0747 4.0773C12.1494 3.68593 11.0603 4.79793 8.88232 7.02192C7.75439 8.17365 7.11085 8.42869 5.50604 8.42869C4.10257 8.42869 3.40084 8.42869 2.89675 8.77262C1.85035 9.48655 2.00852 10.882 2.00852 12C2.00852 13.118 1.85035 14.5134 2.89675 15.2274C3.40084 15.5713 4.10257 15.5713 5.50604 15.5713C7.11085 15.5713 7.75439 15.8264 8.88232 16.9781C11.0603 19.2021 12.1494 20.3141 13.0747 19.9227C14 19.5313 14 17.9587 14 14.8135Z"></path><path d="M18 10L22 14M18 14L22 10"></path></svg>';
    }
    player.addChild(unmuteButton);

    // Show the big unmute affordance only while playback is inaudible *because
    // the player muted it* (video.js's 'any' autoplay fallback, or an embed
    // that asked to start muted). A viewer who muted deliberately, whether via
    // the control bar, the "m" key, or a persisted mute restored from a
    // previous visit (startedMutedByViewer), keeps a clean player: no giant
    // overlay. The flag is cleared the moment the player becomes audible, so
    // any later mute is by definition manual and never re-shows the button.
    const inaudible = () => player.muted() || player.volume() === 0;
    // Autoplay can win the race against this ready handler (the source is set
    // at player construction), so seed the flag from current state: already
    // playing inaudibly at ready means the player did it, since no user
    // gesture can have happened yet.
    let mutedByAutoplay = !startedMutedByViewer && !player.paused() && inaudible();

    const updateUnmuteButton = () => {
      if (!inaudible()) {
        mutedByAutoplay = false;
      }
      if (mutedByAutoplay && !player.paused() && inaudible()) {
        unmuteButton.show();
      } else {
        unmuteButton.hide();
      }
    };

    player.on('autoplay-success', () => {
      mutedByAutoplay = !startedMutedByViewer && inaudible();
      updateUnmuteButton();
    });

    player.on(['playing', 'pause', 'ended', 'volumechange'], updateUnmuteButton);
    updateUnmuteButton();
  };

  useHotkeys(
    'space',
    e => {
      e.preventDefault();
      togglePlayback();
    },
    { ...SHORTCUT_OPTIONS, ignoreEventWhen: e => hotkeysPaused() || activatesControl(e) },
  );
  useHotkeys('f', toggleFullScreen, SHORTCUT_OPTIONS);
  useHotkeys('m', toggleMute, SHORTCUT_OPTIONS);
  useHotkeys('i', togglePictureInPicture, SHORTCUT_OPTIONS);
  useHotkeys('0', () => changeVolume(0.1), SHORTCUT_OPTIONS);
  useHotkeys('9', () => changeVolume(-0.1), SHORTCUT_OPTIONS);

  // Resolve the video.js autoplay value from the instance setting, honoring the
  // viewer's data-saver and reduced-motion preferences. Guarded because this
  // runs during render (no window during SSR).
  const prefersReducedMotion =
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const navConnection =
    typeof navigator !== 'undefined'
      ? (navigator as Navigator & { connection?: { saveData?: boolean } }).connection
      : undefined;
  // The player restores the persisted volume on ready, and a mute is persisted
  // as volume 0. Starting muted (embed request) or at volume 0 makes a
  // sound-only autoplay attempt succeed silently in Firefox, which allows
  // inaudible autoplay, so the mapping needs to know about it.
  const startsInaudible = initiallyMuted || startedMutedByViewer;
  const autoplayMode = autoplayModeForSetting(autoplay, {
    prefersReducedMotion,
    saveData: navConnection?.saveData === true,
    startsInaudible,
  });

  const videoJsOptions = {
    autoplay: autoplayMode,
    controls: true,
    responsive: true,
    fluid: false,
    fill: true,
    playsinline: true,
    liveui: true,
    preload: 'auto',
    muted: initiallyMuted,
    controlBar: {
      progressControl: {
        seekBar: false,
      },
    },
    html5: {
      vhs: {
        // used to select the lowest bitrate playlist initially. This helps to decrease playback start time. This setting is false by default.
        enableLowInitialPlaylist: true,
        experimentalBufferBasedABR: true,
        useNetworkInformationApi: true,
        maxPlaylistRetries: 30,
      },
    },
    liveTracker: {
      trackingThreshold: 0,
      liveTolerance: 15,
    },
    sources: [
      {
        src: source,
        type: 'application/x-mpegURL',
      },
    ],
  };

  const handlePlayerReady = (player, videojs) => {
    playerRef.current = player;
    setSavedVolume();
    setupAirplay(player, videojs);
    setupUnmuteButton(player, videojs);

    // You can handle player events here, for example:
    player.on('waiting', () => {
      console.debug('player is waiting');
      setStalled(true);
    });

    player.on(['playing', 'timeupdate', 'pause', 'ended', 'dispose'], event => {
      // A stalled player also reports its time, without having moved.
      if (event.type === 'timeupdate' && player.readyState() < 3) return;
      setStalled(false);
    });

    player.on('dispose', () => {
      console.debug('player will dispose');
      ping.stop();
    });

    player.on('playing', () => {
      console.debug('player is playing');
      ping.start();
      setVideoPlaying(true);
    });

    player.on('pause', () => {
      console.debug('player is paused');
      ping.stop();
      setVideoPlaying(false);
    });

    player.on('ended', () => {
      console.debug('player is ended');
      ping.stop();
      setVideoPlaying(false);
    });

    const watchdog = new StallWatchdog(
      player,
      () => {
        console.debug('player is stalled, loading the stream again');
        player.src(videoJsOptions.sources);
        // The browser may refuse to start with sound; the play button is then
        // back on screen, which is better than a frozen picture.
        player.play()?.catch(() => {});
      },
      () => reconnectingRef.current,
    );
    watchdog.start();
    player.on('dispose', () => watchdog.stop());

    videojs.hookOnce();

    player.on('volumechange', handleVolume);

    playbackMetrics = new PlaybackMetrics(player, videojs);
    playbackMetrics.setClockSkew(clockSkew);

    createSettings(player, videojs);
  };

  // Viewers still have a few seconds of video when the broadcaster drops out, so
  // they are only told once the picture stops, and until it moves again.
  useEffect(() => {
    if (!stalled) setInterrupted(false);
    else if (reconnecting) setInterrupted(true);
  }, [stalled, reconnecting]);

  useEffect(() => {
    if (playbackMetrics) {
      playbackMetrics.setClockSkew(clockSkew);
    }
  }, [clockSkew]);

  useEffect(
    () => () => {
      // Not stopLatencyCompensator, which saves the viewer's setting as off.
      latencyCompensator?.disable();
      latencyCompensator = null;
      latencyCompensatorEnabled = false;
      playbackMetrics?.stop();
    },
    [],
  );

  return (
    <ErrorBoundary
      // eslint-disable-next-line react/no-unstable-nested-components
      fallbackRender={({ error, resetErrorBoundary }) => (
        <ComponentError
          componentName="StreamPlayer"
          message={getErrorMessage(error)}
          retryFunction={resetErrorBoundary}
        />
      )}
    >
      <div
        className={classNames(styles.container, className)}
        id="player"
        data-interrupted={(online && interrupted) || undefined}
      >
        {online && (
          <div className={styles.player}>
            <VideoJS options={videoJsOptions} onReady={handlePlayerReady} aria-label={title} />
          </div>
        )}
        {online && interrupted && <ReconnectingNotice className={styles.notice} />}
        <div className={styles.poster}>
          {!videoPlaying && (
            <VideoPoster online={online} initialSrc="/thumbnail.jpg" src="/thumbnail.jpg" />
          )}
        </div>
      </div>
    </ErrorBoundary>
  );
};
