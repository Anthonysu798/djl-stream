import { FC, ReactNode, useState } from 'react';
import { Upload } from 'antd';
import type { RcFile } from 'antd/lib/upload/interface';
import cn from 'classnames';
import { ImageUploadIcon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { getBase64, readableBytes } from '../../../utils/images';
import { STATUS_ERROR, StatusState } from '../../../utils/input-statuses';
import { FormStatusIndicator } from '../FormStatusIndicator';
import { Icon } from '../../ui/Icon/Icon';
import { Field, FieldFooter } from './Field';
import styles from './ImageUpload.module.scss';

export type ImageUploadProps = {
  name: string;
  label: ReactNode;
  tip: ReactNode;
  preview: string;
  previewAlt: string;
  // Shows small icons at their real size on a pixel grid.
  pixelated?: boolean;
  accept: string[];
  maxSize: number;
  busy: boolean;
  status: StatusState;
  onStatus: (type: typeof STATUS_ERROR, message: string) => void;
  // Receives the image as a base64 data URL.
  onUpload: (dataUrl: string) => Promise<void>;
  actions?: ReactNode;
};

// Preview and dropzone in one: the picture you have, and the place to put the
// next one.
export const ImageUpload: FC<ImageUploadProps> = ({
  name,
  label,
  tip,
  preview,
  previewAlt,
  pixelated = false,
  accept,
  maxSize,
  busy,
  status,
  onStatus,
  onUpload,
  actions,
}) => {
  const { t } = useTranslation();
  const [isOver, setIsOver] = useState(false);

  const fail = (message: string) => {
    onStatus(STATUS_ERROR, t(Localization.Admin.StatusMessages.thereWasAnError, { message }));
    return Upload.LIST_IGNORE;
  };

  const validate = (file: RcFile) => {
    if (file.size > maxSize) {
      return fail(
        t(Localization.Admin.StatusMessages.fileSizeTooBig, { size: readableBytes(file.size) }),
      );
    }
    if (!accept.includes(file.type)) {
      return fail(t(Localization.Admin.StatusMessages.fileTypeNotSupported, { type: file.type }));
    }
    return true;
  };

  return (
    <Field
      label={label}
      tip={tip}
      footer={
        <FieldFooter open={!!status}>
          <FormStatusIndicator status={status} />
        </FieldFooter>
      }
    >
      <div className={styles.row}>
        {/* eslint-disable-next-line jsx-a11y/no-static-element-interactions */}
        <div
          className={cn(styles.zone, isOver && styles.over, busy && styles.busy)}
          onDragEnter={() => setIsOver(true)}
          onDragOver={() => setIsOver(true)}
          onDragLeave={event => {
            if (!event.currentTarget.contains(event.relatedTarget as Node)) setIsOver(false);
          }}
          onDrop={() => setIsOver(false)}
        >
          <Upload.Dragger
            name={name}
            showUploadList={false}
            accept={accept.join(',')}
            beforeUpload={validate}
            customRequest={({ file }) => getBase64(file as RcFile, onUpload)}
            disabled={busy}
          >
            <span className={styles.content}>
              <img
                key={preview}
                src={preview}
                alt={previewAlt}
                className={cn(styles.preview, pixelated && styles.pixelated)}
              />
              <span className={styles.prompt}>
                <Icon icon={ImageUploadIcon} size={20} />
                {t(
                  isOver
                    ? Localization.Admin.ImageUpload.dropNow
                    : Localization.Admin.ImageUpload.drop,
                )}
              </span>
            </span>
          </Upload.Dragger>
        </div>
        {actions}
      </div>
    </Field>
  );
};
