import { FC, useState } from 'react';
import { Button, Input, Modal } from 'antd';
import { Category } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useReturnFocus } from '../../../utils/useReturnFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { DialogField } from '../data/DialogField';
import { isSlug, slugOf } from './slugOf';

const { Operator } = Localization.Platform;
const { Data, Users } = Localization.Admin;

// The limit of the server, see services/channels/reports.go.
const MAX_NAME = 60;

export type CategoryDialogProps = {
  // The one to rename. Left out to add one.
  category?: Category;
  // Addresses that are in use.
  taken: string[];
  onClose: () => void;
  // Answers whether it worked. The dialog stays open if not.
  onSave: (slug: string, name: string) => Promise<boolean>;
};

export const CategoryDialog: FC<CategoryDialogProps> = ({ category, taken, onClose, onSave }) => {
  useReturnFocus();
  const { t } = useTranslation();
  const [name, setName] = useState(category?.name ?? '');
  // Follows the name until somebody writes their own.
  const [ownSlug, setOwnSlug] = useState<string | null>(category?.slug ?? null);
  const [tried, setTried] = useState(false);
  const [busy, setBusy] = useState(false);
  const slug = ownSlug ?? slugOf(name);

  const nameError = tried && !name.trim() && t(Operator.nameMissing);
  const slugProblem = () => {
    if (category) return false;
    if (taken.includes(slug)) return t(Operator.addressTaken);
    return tried && !isSlug(slug) && t(Operator.addressHint);
  };
  const slugError = slugProblem();

  const save = async () => {
    if (busy) return;
    setTried(true);
    if (!name.trim() || !isSlug(slug) || (!category && taken.includes(slug))) return;
    setBusy(true);
    const worked = await onSave(slug, name.trim());
    setBusy(false);
    if (worked) onClose();
  };

  return (
    <Modal
      open
      centered
      width={480}
      title={category ? t(Operator.rename, { name: category.name }) : t(Operator.addCategory)}
      onCancel={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t(Data.cancel)}</Button>
          <Button type="primary" loading={busy} onClick={save}>
            {t(Data.save)}
          </Button>
        </>
      }
    >
      <form
        noValidate
        onSubmit={event => {
          event.preventDefault();
          save();
        }}
      >
        <DialogField id="category-name" label={t(Users.name)} error={nameError}>
          <Input
            autoFocus
            id="category-name"
            value={name}
            maxLength={MAX_NAME}
            autoComplete="off"
            status={nameError ? 'error' : undefined}
            aria-describedby={nameError ? 'category-name-error' : undefined}
            onChange={event => setName(event.target.value)}
          />
        </DialogField>
        {!category && (
          <DialogField
            id="category-slug"
            label={t(Operator.address)}
            hint={t(Operator.addressHint)}
            error={slugError}
          >
            <Input
              id="category-slug"
              value={slug}
              maxLength={MAX_NAME}
              prefix="/category/"
              autoComplete="off"
              spellCheck={false}
              status={slugError ? 'error' : undefined}
              aria-describedby="category-slug-error"
              onChange={event => setOwnSlug(event.target.value.toLowerCase())}
            />
          </DialogField>
        )}
        {/* Enter in either field saves. */}
        <button type="submit" hidden aria-hidden="true" tabIndex={-1} />
      </form>
    </Modal>
  );
};
