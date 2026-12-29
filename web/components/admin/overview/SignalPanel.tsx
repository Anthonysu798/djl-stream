import { FC, ReactNode, useContext } from 'react';
import Link from 'next/link';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { formatIPAddress } from '../../../utils/format';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { Panel } from '../ui/AdminPage';
import { formatNumber } from '../data/formatWhen';
import styles from './SignalPanel.module.scss';

const { Home } = Localization.Admin;

type RowProps = {
  name: ReactNode;
  details: string[];
  note?: ReactNode;
  bitrate?: number;
  max: number;
  source?: boolean;
};

const Row: FC<RowProps> = ({ name, details, note, bitrate, max, source }) => {
  const { t } = useTranslation();
  return (
    <li className={styles.row} data-source={source || undefined}>
      <div className={styles.what}>
        <div className={styles.name}>{name}</div>
        <div className={styles.details}>
          <bdi>{details.filter(Boolean).join(', ')}</bdi>
        </div>
        {note && <div className={styles.note}>{note}</div>}
      </div>
      <div className={styles.rate}>
        <span className={styles.value}>
          {bitrate ? formatNumber(bitrate) : t(Home.unknown)}
          {bitrate ? <span className={styles.unit}> kbps</span> : null}
        </span>
        <span className={styles.track} aria-hidden="true">
          <span style={{ transform: `scaleX(${bitrate ? bitrate / max : 0})` }} />
        </span>
      </div>
    </li>
  );
};

// What comes in and what goes out, on one scale, so an oversized or undersized
// feed is visible without comparing numbers.
export const SignalPanel: FC = () => {
  const { t } = useTranslation();
  const { broadcaster, currentBroadcast } = useContext(ServerStatusContext);
  const { remoteAddr, streamDetails } = broadcaster;
  const outputs = currentBroadcast?.outputSettings ?? [];
  const { videoBitrate, audioBitrate, audioCodec, videoCodec, width, height, framerate, encoder } =
    streamDetails;

  const fps = (value: number) => (value ? t(Home.fps, { fps: value }) : '');
  const sourceAudio = audioBitrate
    ? t(Home.audio, { codec: audioCodec || t(Home.unknown), bitrate: audioBitrate })
    : audioCodec;
  const max = Math.max(videoBitrate || 0, ...outputs.map(output => output.videoBitrate || 0), 1);

  return (
    <Panel
      title={t(Home.signal)}
      description={t(Home.signalDescription)}
      actions={
        <Link href="/admin/config-video" className={styles.link}>
          {t(Home.changeQualities)}
        </Link>
      }
    >
      <ul className={styles.rows}>
        <Row
          source
          name={t(Home.source)}
          details={[
            videoCodec || t(Home.unknown),
            width && height ? `${width} × ${height}` : '',
            fps(framerate),
            sourceAudio,
          ]}
          note={t(Home.sourceVia, {
            encoder: encoder || t(Home.unknownEncoder),
            address: formatIPAddress(remoteAddr ?? ''),
          })}
          bitrate={videoBitrate}
          max={max}
        />
        {outputs.map((output, index) => {
          const { videoPassthrough, audioPassthrough, scaledWidth, scaledHeight } = output;
          const size = scaledWidth && scaledHeight ? `${scaledWidth} × ${scaledHeight}` : '';
          return (
            <Row
              // eslint-disable-next-line react/no-array-index-key
              key={index}
              name={
                output.name ||
                (outputs.length > 1
                  ? t(Home.qualityNumbered, { number: index + 1 })
                  : t(Home.quality))
              }
              details={[
                videoPassthrough && width ? `${width} × ${height}` : size,
                fps(videoPassthrough ? framerate : output.framerate),
                audioPassthrough
                  ? sourceAudio
                  : t(Home.audioRate, { bitrate: output.audioBitrate || t(Home.unknown) }),
                videoPassthrough ? t(Home.passthrough) : '',
              ]}
              bitrate={videoPassthrough ? videoBitrate : output.videoBitrate}
              max={max}
            />
          );
        })}
      </ul>
    </Panel>
  );
};
