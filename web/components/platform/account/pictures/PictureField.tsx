import { ChangeEvent, DragEvent, FC, ReactNode, useRef, useState } from 'react';
import cn from 'classnames';
import { PlatformAccount } from '../../../../interfaces/platform';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { useToastStack } from '../../../arc/toast-stack/toast-stack';
import { Button } from '../../Button/Button';
import { errorKey } from '../../errors';
import { useAccountUpdate } from '../useAccountUpdate';
import { CropDialog } from './CropDialog';
import { Crop, cutPicture, openPicture } from './pictures';
import styles from './PictureField.module.scss';

const { Account } = Localization.Platform;

export type PictureFieldProps = {
  // The size it is kept in.
  size: { width: number; height: number };
  round?: boolean;
  hasPicture: boolean;
  // Shows what is there now.
  children: ReactNode;
  save: (image: string) => Promise<PlatformAccount>;
  remove: () => Promise<PlatformAccount>;
};

// A picture that somebody picks or drops, cuts and saves.
export const PictureField: FC<PictureFieldProps> = ({
  size,
  round = false,
  hasPicture,
  children,
  save,
  remove,
}) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { updateAccount } = useAccountUpdate();
  const file = useRef<HTMLInputElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const [picture, setPicture] = useState<HTMLImageElement>();
  const [isOver, setIsOver] = useState(false);
  const [isBusy, setIsBusy] = useState(false);
  const [problem, setProblem] = useState('');

  const open = async (picked: File | undefined) => {
    if (!picked) return;
    setProblem('');
    try {
      setPicture(await openPicture(picked));
    } catch {
      setProblem(t(Account.pictureUnreadable));
    }
  };

  const close = () => {
    URL.revokeObjectURL(picture.src);
    setPicture(undefined);
    setProblem('');
    button.current?.focus();
  };

  const change = async (request: () => Promise<PlatformAccount>) => {
    setIsBusy(true);
    setProblem('');
    let isSaved = false;
    try {
      updateAccount(await request());
      isSaved = true;
      // Unlike the texts below, a picture has no button for saving.
      toast({ type: 'success', title: t(Account.saved) });
    } catch (error) {
      setProblem(t(errorKey(error)));
    }
    setIsBusy(false);
    return isSaved;
  };

  const use = async (crop: Crop) => {
    if (await change(async () => save(await cutPicture(picture, crop, size)))) close();
  };

  const removePicture = async () => {
    await change(remove);
    // The button that did it is gone together with the picture.
    button.current?.focus();
  };

  const onDrop = (event: DragEvent) => {
    event.preventDefault();
    setIsOver(false);
    open(event.dataTransfer.files[0]);
  };

  return (
    // Dropping is one more way. The button below does the same.
    // eslint-disable-next-line jsx-a11y/no-static-element-interactions
    <div
      className={cn(styles.field, round && styles.round, isOver && styles.over)}
      onDragOver={event => {
        event.preventDefault();
        setIsOver(true);
      }}
      onDragLeave={event => {
        if (!event.currentTarget.contains(event.relatedTarget as Node)) setIsOver(false);
      }}
      onDrop={onDrop}
    >
      {/* A shortcut for the pointer. The button beside it does the same. */}
      {/* eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions */}
      <div className={styles.preview} onClick={() => file.current.click()}>
        {children}
      </div>
      <div className={styles.side}>
        <div className={styles.actions}>
          <Button ref={button} size="small" busy={isBusy} onClick={() => file.current.click()}>
            {t(Account.choosePicture)}
          </Button>
          {hasPicture ? (
            <Button size="small" variant="quiet" disabled={isBusy} onClick={removePicture}>
              {t(Account.remove)}
            </Button>
          ) : (
            <span className={styles.drop}>{t(Account.dropPicture)}</span>
          )}
        </div>
        <p role="alert" className={styles.problem}>
          {!picture && problem}
        </p>
      </div>
      <input
        ref={file}
        type="file"
        accept="image/png,image/jpeg,image/webp"
        hidden
        onChange={(event: ChangeEvent<HTMLInputElement>) => {
          open(event.target.files[0]);
          // The same file can be picked again.
          event.target.value = '';
        }}
      />
      {picture && (
        <CropDialog
          picture={picture}
          aspect={size.width / size.height}
          round={round}
          busy={isBusy}
          problem={problem}
          onUse={use}
          onCancel={close}
        />
      )}
    </div>
  );
};
