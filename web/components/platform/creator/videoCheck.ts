import { CreatorVideo } from '../../../interfaces/platform';

export type VideoSetting = { width: number; height: number; fps: number; bitrate: number };

// What a picture needs to look good with H.264, in kbit/s. Also shown as advice
// on the setup page.
export const VIDEO_SETTINGS: VideoSetting[] = [
  { width: 1920, height: 1080, fps: 60, bitrate: 6000 },
  { width: 1920, height: 1080, fps: 30, bitrate: 4500 },
  { width: 1280, height: 720, fps: 60, bitrate: 4500 },
  { width: 1280, height: 720, fps: 30, bitrate: 3000 },
  { width: 854, height: 480, fps: 30, bitrate: 1500 },
];

// Below this part of the advice the difference is easy to see.
const LOW = 0.7;
const FEWEST_FRAMES = 23;

// The bitrate for a picture. In portrait the short side counts, and what lies
// between two sizes goes with the smaller one.
export const recommendedBitrate = ({
  width,
  height,
  framerate,
}: Pick<CreatorVideo, 'width' | 'height' | 'framerate'>): number => {
  const lines = Math.min(width, height);
  const isFast = framerate > 40;
  const size = VIDEO_SETTINGS.find(setting => lines >= setting.height) ?? VIDEO_SETTINGS.at(-1);
  const match = VIDEO_SETTINGS.find(
    setting => setting.height === size.height && setting.fps > 40 === isFast,
  );
  return (match ?? size).bitrate;
};

export type VideoProblem = 'codec' | 'lowBitrate' | 'fewFrames' | 'noSound';

const UNPLAYABLE = /265|hevc|hvc|hev|av1|av01|vp9/i;

// What the server says for a codec there is none of or that it does not know,
// see services/rtmp/utils.go.
const NO_AUDIO = 'No audio';
const UNKNOWN = 'Unknown';

export const isCodecKnown = (codec: string) => !!codec && codec !== NO_AUDIO && codec !== UNKNOWN;

// What is wrong with the video that arrives, the worst first. A number that the
// software did not say is 0 and proves nothing.
export const videoProblems = (video: CreatorVideo): VideoProblem[] => {
  const problems: VideoProblem[] = [];
  if (UNPLAYABLE.test(video.videoCodec)) problems.push('codec');
  if (!video.audioCodec || video.audioCodec === NO_AUDIO) problems.push('noSound');
  if (video.framerate > 0 && video.framerate < FEWEST_FRAMES) problems.push('fewFrames');
  if (
    video.videoBitrate > 0 &&
    video.width > 0 &&
    video.height > 0 &&
    video.videoBitrate < recommendedBitrate(video) * LOW
  ) {
    problems.push('lowBitrate');
  }
  return problems;
};
