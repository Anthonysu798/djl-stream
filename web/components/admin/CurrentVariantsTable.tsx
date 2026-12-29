// Updating a variant will post ALL the variants in an array as an update to the API.

import { FC, useContext, useState } from 'react';
import { Alert, Button, Modal, Popconfirm, Tooltip } from 'antd';
import { Delete02Icon, PlusSignIcon } from '@hugeicons/core-free-icons';
import cn from 'classnames';
import { useTranslation } from '../../utils/useTranslation';
import { ServerStatusContext } from '../../utils/server-status-context';
import { AlertMessageContext } from '../../utils/alert-message-context';
import { UpdateArgs, VideoVariant } from '../../types/config-section';
import {
  API_VIDEO_VARIANTS,
  DEFAULT_VARIANT_STATE,
  postConfigUpdateToAPI,
  ENCODER_RECOMMENDATION_THRESHOLD,
  VIDEO_BITRATE_DEFAULTS,
} from '../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../utils/input-statuses';
import { useSubmitStatus } from '../../utils/useSubmitStatus';
import { Localization } from '../../types/localization';
import { Icon } from '../ui/Icon/Icon';
import { FormStatusIndicator } from './FormStatusIndicator';
import { Panel } from './ui/AdminPage';
import { VideoVariantForm } from './VideoVariantForm';
import { formatNumber } from './data/formatWhen';
import styles from './CurrentVariantsTable.module.scss';

const { Video: Text } = Localization.Admin;

const CPU_LEVELS = [0, 1, 2, 3, 4];
const NEW_VARIANT = -1;

const shouldRecommendSecondVariant = (variants: VideoVariant[]) =>
  variants.length === 1 &&
  (variants[0].scaledHeight >= ENCODER_RECOMMENDATION_THRESHOLD.VIDEO_HEIGHT ||
    variants[0].videoBitrate >= ENCODER_RECOMMENDATION_THRESHOLD.VIDEO_BITRATE);

type VariantRowProps = {
  variant: VideoVariant;
  isLast: boolean;
  onEdit: () => void;
  onDelete: () => void;
};

const VariantRow: FC<VariantRowProps> = ({ variant, isLast, onEdit, onDelete }) => {
  const { t } = useTranslation();
  const { videoPassthrough, videoBitrate, framerate, scaledWidth, scaledHeight, cpuUsageLevel } =
    variant;
  const name = variant.name || t(Text.unnamed);
  const size =
    scaledWidth && scaledHeight
      ? `${scaledWidth} \u00d7 ${scaledHeight}`
      : (scaledHeight && `${scaledHeight}p`) || (scaledWidth && `${scaledWidth}px`);

  return (
    <li className={styles.item}>
      <div className={styles.name}>
        <strong>
          <bdi>{name}</bdi>
        </strong>
        <span>
          <bdi>
            {videoPassthrough
              ? t(Text.passthrough)
              : `${size || t(Text.sourceSize)}, ${framerate} fps`}
          </bdi>
        </span>
      </div>
      <div className={styles.bitrate}>
        <span>
          {!videoBitrate || videoPassthrough ? (
            t(Text.sameAsSource)
          ) : (
            <bdi>{`${formatNumber(videoBitrate)} kbps`}</bdi>
          )}
        </span>
        <span className={styles.track} aria-hidden="true">
          <span
            style={{
              scale: `${videoPassthrough ? 1 : Math.min(1, videoBitrate / VIDEO_BITRATE_DEFAULTS.max)} 1`,
            }}
          />
        </span>
      </div>
      {videoPassthrough ? (
        <span />
      ) : (
        <Tooltip title={t(Text.hardwareUse, { level: cpuUsageLevel + 1 })}>
          <span
            className={styles.cpu}
            role="img"
            aria-label={t(Text.hardwareUse, { level: cpuUsageLevel + 1 })}
          >
            {CPU_LEVELS.map(level => (
              <span key={level} className={cn(level <= cpuUsageLevel && styles.on)} />
            ))}
          </span>
        </Tooltip>
      )}
      <div className={styles.actions}>
        <Button size="small" onClick={onEdit} aria-label={`${t(Text.edit)}: ${name}`}>
          {t(Text.edit)}
        </Button>
        {/* No tooltip unless disabled: it would cover the confirmation's buttons. */}
        <Popconfirm
          title={t(Text.deleteConfirm)}
          okText={t(Text.delete)}
          cancelText={t(Localization.Common.cancel)}
          okButtonProps={{ danger: true }}
          onConfirm={onDelete}
          disabled={isLast}
          placement="topRight"
        >
          <Tooltip title={isLast && t(Text.lastOutput)}>
            <Button
              type="text"
              size="small"
              danger
              disabled={isLast}
              aria-label={`${t(Text.delete)}: ${name}`}
              icon={<Icon icon={Delete02Icon} size={16} />}
            />
          </Tooltip>
        </Popconfirm>
      </div>
    </li>
  );
};

// eslint-disable-next-line import/prefer-default-export
export const CurrentVariantsTable: FC = () => {
  const { t } = useTranslation();
  const { setMessage } = useContext(AlertMessageContext);
  const { online, serverConfig, setFieldInConfigState } = useContext(ServerStatusContext) || {};
  const { videoQualityVariants } = serverConfig?.videoSettings || {};
  const [status, setStatus] = useSubmitStatus();

  // The variant in the dialog: its index, or NEW_VARIANT. Null when closed.
  const [editId, setEditId] = useState<number | null>(null);
  const [draft, setDraft] = useState<VideoVariant>(DEFAULT_VARIANT_STATE);

  if (!videoQualityVariants) {
    return null;
  }

  const isOpen = editId !== null;
  const isSaving = status?.type === STATUS_PROCESSING;

  const openDialog = (id: number) => {
    setStatus(null);
    setDraft(id === NEW_VARIANT ? DEFAULT_VARIANT_STATE : videoQualityVariants[id]);
    setEditId(id);
  };

  const save = async (value: VideoVariant[]) => {
    setStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath: API_VIDEO_VARIANTS,
      data: { value },
      onSuccess: () => {
        setFieldInConfigState({ fieldName: 'videoQualityVariants', value, path: 'videoSettings' });
        setEditId(null);
        setStatus(STATUS_SUCCESS);
        if (online) setMessage(t(Text.nextStream));
      },
      onError: (message: string) => setStatus(STATUS_ERROR, message),
    });
  };

  const handleSave = () =>
    save(
      editId === NEW_VARIANT
        ? [...videoQualityVariants, draft]
        : videoQualityVariants.map((variant, index) => (index === editId ? draft : variant)),
    );

  return (
    <Panel
      title={t(Text.outputsTitle)}
      description={t(Text.outputsDescription)}
      actions={
        <>
          {!isOpen && <FormStatusIndicator status={status} />}
          <Button
            icon={<Icon icon={PlusSignIcon} size={16} />}
            onClick={() => openDialog(NEW_VARIANT)}
          >
            {t(Text.addOutput)}
          </Button>
        </>
      }
    >
      <ul className={styles.list}>
        {videoQualityVariants.map((variant, index) => (
          <VariantRow
            // eslint-disable-next-line react/no-array-index-key
            key={index}
            variant={variant}
            isLast={videoQualityVariants.length === 1}
            onEdit={() => openDialog(index)}
            onDelete={() => save(videoQualityVariants.filter((_, other) => other !== index))}
          />
        ))}
      </ul>
      {shouldRecommendSecondVariant(videoQualityVariants) && (
        <Alert className={styles.hint} type="info" showIcon title={t(Text.singleOutputHint)} />
      )}
      <Modal
        title={t(editId === NEW_VARIANT ? Text.addOutputTitle : Text.editOutputTitle)}
        open={isOpen}
        onOk={handleSave}
        okText={t(Localization.Admin.Form.save)}
        cancelText={t(Localization.Common.cancel)}
        onCancel={() => setEditId(null)}
        confirmLoading={isSaving}
        destroyOnHidden
        width={640}
      >
        <VideoVariantForm
          dataState={draft}
          onUpdateField={({ fieldName, value }: UpdateArgs) =>
            setDraft(current => ({ ...current, [fieldName]: value }))
          }
        />
        <FormStatusIndicator status={status} />
      </Modal>
    </Panel>
  );
};
