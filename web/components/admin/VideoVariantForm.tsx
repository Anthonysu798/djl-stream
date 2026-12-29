// This content populates the video variant modal, which is spawned from the variants table. This relies on the `dataState` prop fed in by the table.
import { FC } from 'react';
import { Alert, InputNumber, Popconfirm, Switch } from 'antd';
import { useTranslation } from '../../utils/i18n';
import { Localization } from '../../types/localization';
import { FieldUpdaterFunc, VideoVariant, UpdateArgs } from '../../types/config-section';
import { TextField } from './TextField';
import {
  DEFAULT_VARIANT_STATE,
  VIDEO_NAME_DEFAULTS,
  VIDEO_BITRATE_DEFAULTS,
  VIDEO_BITRATE_SLIDER_MARKS,
  FRAMERATE_SLIDER_MARKS,
  FRAMERATE_DEFAULTS,
} from '../../utils/config-constants';
import { Translation } from '../ui/Translation/Translation';
import { Disclosure } from './ui/Disclosure';
import { Field } from './ui/Field';
import { SliderField } from './ui/SliderField';
import { formatNumber } from './data/formatWhen';
import styles from './VideoVariantForm.module.scss';

const { VideoVariantForm: Text } = Localization.Admin;

const CPU_LEVELS = [Text.cpu0, Text.cpu1, Text.cpu2, Text.cpu3, Text.cpu4];

const framerateNote = (framerate: number) => {
  if (framerate < 30) return Text.fpsLow;
  if (framerate < 50) return Text.fpsMedium;
  if (framerate < 90) return Text.fpsHigh;
  if (framerate < FRAMERATE_DEFAULTS.max) return Text.fpsVeryHigh;
  return Text.fpsMax;
};

export type VideoVariantFormProps = {
  dataState: VideoVariant;
  onUpdateField: FieldUpdaterFunc;
};

export const VideoVariantForm: FC<VideoVariantFormProps> = ({
  dataState = DEFAULT_VARIANT_STATE,
  onUpdateField,
}) => {
  const { t } = useTranslation();
  const videoPassthroughEnabled = dataState.videoPassthrough;

  const handleFramerateChange = (value: number) => {
    onUpdateField({ fieldName: 'framerate', value });
  };
  const handleVideoBitrateChange = (value: number) => {
    onUpdateField({ fieldName: 'videoBitrate', value });
  };
  const handleVideoCpuUsageLevelChange = (value: number) => {
    onUpdateField({ fieldName: 'cpuUsageLevel', value });
  };

  const handleNameChanged = (args: UpdateArgs) => {
    onUpdateField({ fieldName: 'name', value: args.value });
  };

  // Extract threshold values dynamically from slider marks
  const getBitrateThresholds = () => {
    // Get all numeric keys from slider marks and sort them
    const marks = Object.keys(VIDEO_BITRATE_SLIDER_MARKS)
      .map(key => parseInt(key, 10))
      .filter(value => !Number.isNaN(value))
      .sort((a, b) => a - b);

    // Current marks: [400, 3000, 6000, 9000, 13000]
    // Use the second mark (3000) as low threshold and second-to-last (9000) as high threshold
    // This excludes min/max values and uses intermediate marks for quality categories
    const lowThreshold = marks.length >= 3 ? marks[1] : marks[0];
    const highThreshold = marks.length >= 4 ? marks[marks.length - 2] : marks[marks.length - 1];

    return { lowThreshold, highThreshold };
  };

  // Slider notes
  const selectedVideoBRnote = () => {
    if (videoPassthroughEnabled) {
      return t(Localization.Admin.VideoVariantForm.bitrateDisabledPassthrough);
    }

    const { lowThreshold, highThreshold } = getBitrateThresholds();

    if (dataState.videoBitrate < lowThreshold) {
      return t(Localization.Admin.VideoVariantForm.bitrateGoodForSlow);
    }
    if (dataState.videoBitrate < highThreshold) {
      return t(Localization.Admin.VideoVariantForm.bitrateGoodForMost);
    }
    return t(Localization.Admin.VideoVariantForm.bitrateGoodForHigh);
  };

  return (
    <>
      <TextField
        {...VIDEO_NAME_DEFAULTS}
        label={t(Text.nameLabel)}
        tip={t(Text.nameTip)}
        value={dataState.name}
        onChange={handleNameChanged}
      />
      {videoPassthroughEnabled && (
        <Alert
          className={styles.notice}
          type="warning"
          showIcon
          title={t(Text.passthroughActive)}
        />
      )}
      <SliderField
        label={t(Text.bitrateLabel)}
        tip={t(Text.bitrateTip)}
        value={dataState.videoBitrate}
        min={VIDEO_BITRATE_DEFAULTS.min}
        max={VIDEO_BITRATE_DEFAULTS.max}
        step={VIDEO_BITRATE_DEFAULTS.incrementBy}
        disabled={videoPassthroughEnabled}
        reading={`${formatNumber(dataState.videoBitrate)} ${VIDEO_BITRATE_DEFAULTS.unit}`}
        note={selectedVideoBRnote()}
        onChange={handleVideoBitrateChange}
      />
      <SliderField
        label={t(Text.cpuLabel)}
        tip={
          <Translation
            translationKey={Text.cpuTip}
            defaultText="Lower it to ease the load on your server. Raise it for a better picture."
          />
        }
        value={dataState.cpuUsageLevel}
        min={0}
        max={CPU_LEVELS.length - 1}
        stops={CPU_LEVELS.map((_, index) => index)}
        disabled={videoPassthroughEnabled}
        reading={`${dataState.cpuUsageLevel + 1} / ${CPU_LEVELS.length}`}
        note={CPU_LEVELS[dataState.cpuUsageLevel] && t(CPU_LEVELS[dataState.cpuUsageLevel])}
        onChange={handleVideoCpuUsageLevelChange}
      />
      <Disclosure title={t(Text.advanced)} plain defaultOpen={videoPassthroughEnabled}>
        <Field label={t(Text.sizeLabel)} tip={t(Text.sizeTip)}>
          <div className={styles.size}>
            {(['scaledWidth', 'scaledHeight'] as const).map(fieldName => {
              const label = t(fieldName === 'scaledWidth' ? Text.width : Text.height);
              return (
                <InputNumber
                  key={fieldName}
                  aria-label={label}
                  prefix={label}
                  suffix="px"
                  min={0}
                  max={9999}
                  precision={0}
                  controls={false}
                  value={dataState[fieldName] || null}
                  disabled={videoPassthroughEnabled}
                  onChange={value => onUpdateField({ fieldName, value: value || 0 })}
                />
              );
            })}
          </div>
        </Field>
        <SliderField
          label={t(Text.framerateLabel)}
          tip={
            <Translation
              translationKey={Text.framerateTip}
              defaultText="Fewer frames need less processing and bandwidth but look less smooth."
            />
          }
          value={dataState.framerate}
          min={FRAMERATE_DEFAULTS.min}
          max={FRAMERATE_DEFAULTS.max}
          step={null}
          stops={Object.keys(FRAMERATE_SLIDER_MARKS).map(Number)}
          disabled={videoPassthroughEnabled}
          reading={`${dataState.framerate} ${FRAMERATE_DEFAULTS.unit}`}
          note={t(framerateNote(dataState.framerate))}
          onChange={handleFramerateChange}
        />
        <Field
          label={t(Text.passthroughLabel)}
          labelId="video-passthrough-label"
          tip={
            <Translation
              translationKey={Text.passthroughTip}
              defaultText="Sends your video on untouched. This can make your stream unplayable."
            />
          }
          compact
        >
          {/* Turning it on needs confirming; turning it off does not. */}
          <Popconfirm
            disabled={videoPassthroughEnabled}
            title={t(Text.passthroughConfirm)}
            okText={t(Text.passthroughOk)}
            cancelText={t(Localization.Common.cancel)}
            onConfirm={() => onUpdateField({ fieldName: 'videoPassthrough', value: true })}
            placement="topRight"
          >
            <Switch
              aria-labelledby="video-passthrough-label"
              checked={videoPassthroughEnabled}
              onChange={value =>
                videoPassthroughEnabled && onUpdateField({ fieldName: 'videoPassthrough', value })
              }
            />
          </Popconfirm>
        </Field>
      </Disclosure>
    </>
  );
};
