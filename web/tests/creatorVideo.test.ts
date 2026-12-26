import {
  isCodecKnown,
  recommendedBitrate,
  videoProblems,
} from '../components/platform/creator/videoCheck';
import { CreatorVideo } from '../interfaces/platform';

const good: CreatorVideo = {
  width: 1920,
  height: 1080,
  framerate: 60,
  videoCodec: 'H.264',
  audioCodec: 'AAC',
  videoBitrate: 6000,
  audioBitrate: 160,
  encoder: 'OBS',
};

describe('recommended bitrate', () => {
  it.each([
    [1920, 1080, 60, 6000],
    [1920, 1080, 30, 4500],
    // Portrait counts its short side.
    [1080, 1920, 30, 4500],
    // Larger than anything in the advice.
    [3840, 2160, 60, 6000],
    // Between two sizes.
    [1600, 900, 30, 3000],
    [854, 480, 60, 1500],
    [320, 240, 30, 1500],
  ])('%i x %i at %i', (width, height, framerate, bitrate) => {
    expect(recommendedBitrate({ width, height, framerate })).toBe(bitrate);
  });
});

describe('video problems', () => {
  it('finds none in a good video', () => {
    expect(videoProblems(good)).toEqual([]);
  });

  it('notices what viewers would', () => {
    expect(videoProblems({ ...good, videoBitrate: 2000 })).toEqual(['lowBitrate']);
    expect(videoProblems({ ...good, framerate: 12 })).toEqual(['fewFrames']);
    expect(videoProblems({ ...good, audioCodec: 'No audio' })).toEqual(['noSound']);
    expect(videoProblems({ ...good, audioCodec: '' })).toEqual(['noSound']);
    expect(videoProblems({ ...good, videoCodec: 'H.265' })).toEqual(['codec']);
    expect(videoProblems({ ...good, videoCodec: 'av01' })).toEqual(['codec']);
  });

  it('says the worst first', () => {
    const bad = { ...good, videoCodec: 'HEVC', audioCodec: '', framerate: 10, videoBitrate: 500 };
    expect(videoProblems(bad)).toEqual(['codec', 'noSound', 'fewFrames', 'lowBitrate']);
  });

  it('does not judge what the software did not say', () => {
    const silent = { ...good, width: 0, height: 0, framerate: 0, videoBitrate: 0 };
    expect(videoProblems(silent)).toEqual([]);
    expect(videoProblems({ ...good, videoCodec: 'Unknown' })).toEqual([]);
  });

  it('knows which codec names mean nothing', () => {
    expect(['AAC', 'H.264'].every(isCodecKnown)).toBe(true);
    expect(['', 'Unknown', 'No audio'].some(isCodecKnown)).toBe(false);
  });
});
