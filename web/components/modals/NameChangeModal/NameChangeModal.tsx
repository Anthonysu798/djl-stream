import { CSSProperties, FC, useRef, useState } from 'react';
import { useAtomValue } from 'jotai';
import { Input, Button, Select, Form } from 'antd';
import { useTranslation } from '../../../utils/useTranslation';
import { MessageType } from '../../../interfaces/socket-events';
import { websocketServiceAtom, currentUserAtom } from '../../stores/ClientConfigStore';
import { validateDisplayName, trimUnicodeWhitespace } from '../../../utils/displayNameValidation';
import { authorStyle, useAuthorGround } from '../../chat/useAuthorGround';
import { Translation } from '../../ui/Translation/Translation';
import { Localization } from '../../../types/localization';
import styles from './NameChangeModal.module.scss';

export type UserColorProps = {
  color: number;
};

const UserColor: FC<UserColorProps> = ({ color }) => {
  const style: CSSProperties = {
    backgroundColor: `var(--theme-color-users-${color})`,
    // A concrete height: 100% collapses to zero inside antd v6's select
    // content box, which sizes by line height rather than an explicit
    // height like v4's selection item did.
    height: '1.5rem',
  };
  return <div className={styles.swatch} style={style} />;
};

type NameChangeModalProps = {
  closeModal: () => void;
};

const characterLimit = 30;
const maxColor = 8; // 0...n
const colorOptions = [...Array(maxColor)].map((_, i) => i);

export const NameChangeModal: FC<NameChangeModalProps> = ({ closeModal }) => {
  const { t } = useTranslation();
  const currentUser = useAtomValue(currentUserAtom);
  const websocketService = useAtomValue(websocketServiceAtom);
  const [newName, setNewName] = useState<string>(currentUser?.displayName || '');
  const [color, setColor] = useState<number>(currentUser?.displayColor);
  const previewRef = useRef<HTMLDivElement>(null);
  const authorGround = useAuthorGround(previewRef);

  if (!currentUser) {
    return null;
  }

  const { displayName } = currentUser;

  const validation = validateDisplayName(newName, displayName, characterLimit);
  const trimmedName = trimUnicodeWhitespace(newName);
  const isUnchanged = trimmedName === displayName;
  const characterCount = Array.from(trimmedName).length;
  const saveEnabled =
    !!newName && !!displayName && validation.isValid && websocketService?.isConnected();

  const handleNameChange = () => {
    if (!saveEnabled) {
      return;
    }

    websocketService.send({
      type: MessageType.NAME_CHANGE,
      newName: validation.trimmedName,
    });
    closeModal();
  };

  const handleColorChange = (value: string) => {
    if (!websocketService?.isConnected()) {
      return;
    }

    setColor(Number(value));
    websocketService.send({
      type: MessageType.COLOR_CHANGE,
      newColor: Number(value),
    });
  };

  const placeholderText =
    t(Localization.Frontend.NameChangeModal.placeholder) || 'Your chat display name';

  return (
    <div>
      <div
        ref={previewRef}
        className={styles.preview}
        style={{ ...authorGround, ...authorStyle(color) }}
      >
        <div className={styles.previewName}>{trimmedName || displayName}</div>
        <div>{t(Localization.Frontend.NameChangeModal.previewMessage)}</div>
      </div>
      <Form onSubmitCapture={handleNameChange} className={styles.form}>
        <div className={styles.fields}>
          <label className={styles.name} htmlFor="name-change-field">
            <span className={styles.label}>
              {t(Localization.Frontend.NameChangeModal.nameLabel)}
            </span>
            <Input
              data-autofocus
              id="name-change-field"
              value={newName}
              onChange={e => setNewName(e.target.value)}
              placeholder={placeholderText}
              autoComplete="off"
              status={!isUnchanged && !validation.isValid ? 'error' : undefined}
              aria-describedby="djl-stream-name-change-description-text"
              suffix={
                characterCount > characterLimit - 8 ? (
                  <span className={styles.count}>{characterLimit - characterCount}</span>
                ) : (
                  <span />
                )
              }
            />
          </label>
          <div className={styles.color}>
            <span className={styles.label}>
              <Translation
                translationKey={Localization.Frontend.NameChangeModal.colorLabel}
                defaultText="Your color"
              />
            </span>
            <Select
              onChange={handleColorChange}
              value={color?.toString()}
              aria-label={t(Localization.Frontend.NameChangeModal.colorLabel)}
              className={styles.colorDropdown}
              classNames={{ popup: { root: styles.palette } }}
              popupMatchSelectWidth={false}
              placement="bottomRight"
              virtual={false}
              options={colorOptions.map(option => ({
                value: option.toString(),
                label: <UserColor color={option} />,
                title: t(Localization.Frontend.NameChangeModal.colorOption, { number: option + 1 }),
              }))}
            />
          </div>
        </div>
        {!isUnchanged && !validation.isValid && validation.errorMessage && (
          <div className={styles.error} role="alert">
            {validation.errorMessage}
          </div>
        )}
        <div id="djl-stream-name-change-description-text" className={styles.hint}>
          <Translation
            translationKey={Localization.Frontend.NameChangeModal.description}
            defaultText="This is what people see when you send a message."
          />{' '}
          {t(Localization.Frontend.NameChangeModal.colorHint)}
        </div>
        <Button
          type="primary"
          size="large"
          block
          id="name-change-submit"
          htmlType="submit"
          disabled={!saveEnabled}
        >
          <Translation
            translationKey={Localization.Frontend.NameChangeModal.buttonText}
            defaultText="Change name"
          />
        </Button>
      </Form>
      <div id="djl-stream-name-change-auth-info-text" className={styles.footnote}>
        <Translation
          translationKey={Localization.Frontend.NameChangeModal.authInfo}
          defaultText="Want to keep this name on every visit? Sign in from the same menu with an IndieAuth or Fediverse account."
        />
      </div>
    </div>
  );
};
