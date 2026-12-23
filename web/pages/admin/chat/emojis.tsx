import { ReactElement, useEffect, useState } from 'react';
import { Upload } from 'antd';
import {
  Delete02Icon,
  Image01Icon,
  ImageUpload01Icon,
  SmileIcon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { DELETE_EMOJI, fetchData, UPLOAD_EMOJI } from '../../../utils/apis';
import { ACCEPTED_IMAGE_TYPES, getBase64 } from '../../../utils/images';
import { Localization } from '../../../types/localization';
import { useToastStack } from '../../../components/arc/toast-stack/toast-stack';
import { confirmAction } from '../../../components/admin/data/confirmAction';
import { LoadFailed } from '../../../components/admin/data/LoadFailed';
import { NoMatches } from '../../../components/admin/data/NoMatches';
import { RowAction } from '../../../components/admin/data/RowActions';
import { SearchField, Toolbar } from '../../../components/admin/data/Toolbar';
import { UploadItem, UploadQueue } from '../../../components/admin/data/UploadQueue';
import { EmptyState, PageHeader, Panel } from '../../../components/admin/ui/AdminPage';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { Icon } from '../../../components/ui/Icon/Icon';
import { Translation } from '../../../components/ui/Translation/Translation';
import styles from '../../../components/admin/data/emojis.module.scss';

const URL_CUSTOM_EMOJIS = `/api/emoji`;
const DONE_TIMEOUT = 3000;

const { Emoji: E, Data } = Localization.Admin;

type CustomEmoji = {
  name: string;
  url: string;
};

const readImage = (file: File) =>
  new Promise<string>(resolve => {
    getBase64(file, url => resolve(url as string));
  });

const Emoji = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const [emojis, setEmojis] = useState<CustomEmoji[]>([]);
  const [loading, setLoading] = useState(true);
  const [failed, setFailed] = useState(false);
  const [queue, setQueue] = useState<UploadItem[]>([]);
  const [query, setQuery] = useState('');

  const getEmojis = async () => {
    try {
      const response = await fetchData(URL_CUSTOM_EMOJIS);
      setEmojis(Array.isArray(response) ? response : []);
      setFailed(false);
    } catch (error) {
      // eslint-disable-next-line no-console
      console.error('error fetching emojis', error);
      setFailed(true);
    }
    setLoading(false);
  };

  useEffect(() => {
    getEmojis();
  }, []);

  const updateItem = (id: string, patch: Partial<UploadItem>) =>
    setQueue(current => current.map(item => (item.id === id ? { ...item, ...patch } : item)));
  const dropItem = (id: string) => setQueue(current => current.filter(item => item.id !== id));

  const upload = async (file: File & { uid: string }) => {
    const { uid: id, name, type } = file;
    setQueue(current => [...current, { id, name, status: 'uploading' }]);
    try {
      if (!ACCEPTED_IMAGE_TYPES.includes(type)) throw new Error(t(E.wrongType));
      const data = await readImage(file);
      updateItem(id, { preview: data });
      await fetchData(UPLOAD_EMOJI, { method: 'POST', data: { name, data } });
      updateItem(id, { status: 'done' });
      setTimeout(() => dropItem(id), DONE_TIMEOUT);
      getEmojis();
    } catch (error) {
      updateItem(id, { status: 'error', message: error.message });
    }
  };

  const remove = ({ name, url }: CustomEmoji) =>
    confirmAction({
      title: t(E.deleteTitle, { name }),
      content: (
        <div className={styles.confirm}>
          <img src={url} alt="" />
          <span>{t(E.deleteBody)}</span>
        </div>
      ),
      okText: t(E.delete),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: async () => {
        try {
          await fetchData(DELETE_EMOJI, {
            method: 'POST',
            data: { name: `/${url.split('/').slice(3).join('/')}` },
          });
          toast({ type: 'success', title: t(E.deleted, { name }) });
          await getEmojis();
          return true;
        } catch (error) {
          toast({ type: 'error', title: t(E.deleteFailed), description: error?.message });
          return false;
        }
      },
    });

  const search = query.trim().toLowerCase();
  const shown = emojis.filter(({ name }) => name.toLowerCase().includes(search));

  const gallery = () => {
    if (emojis.length === 0 && failed) return <LoadFailed onRetry={getEmojis} />;
    if (emojis.length === 0) {
      return (
        <EmptyState icon={<Icon icon={SmileIcon} size={20} />} title={t(E.empty)}>
          {t(E.emptyHint)}
        </EmptyState>
      );
    }
    if (shown.length === 0) return <NoMatches onClear={() => setQuery('')} />;
    return (
      <ul className={styles.gallery}>
        {shown.map(emoji => (
          <li key={emoji.url} className={styles.emoji}>
            <img src={emoji.url} alt="" width={40} height={40} loading="lazy" decoding="async" />
            <span className={styles.name} title={emoji.name}>
              {emoji.name}
            </span>
            <span className={styles.remove}>
              <RowAction
                size="small"
                icon={Delete02Icon}
                label={t(E.deleteNamed, { name: emoji.name })}
                onClick={() => remove(emoji)}
              />
            </span>
          </li>
        ))}
      </ul>
    );
  };

  return (
    <>
      <PageHeader title={t(E.title)} description={t(E.description)} />

      <Panel title={t(E.addTitle)} description={t(E.addHint)}>
        <Upload.Dragger
          multiple
          name="emoji"
          className="emoji-uploader"
          showUploadList={false}
          accept={ACCEPTED_IMAGE_TYPES.join(',')}
          customRequest={({ file }) => upload(file as File & { uid: string })}
        >
          <span className={styles.drop}>
            <span className={styles.dropIcon}>
              <Icon icon={ImageUpload01Icon} size={20} />
            </span>
            <span>
              <strong>{t(E.drop)}</strong> {t(E.dropOr)}
            </span>
            <span className={styles.dropHint}>{t(E.formats)}</span>
          </span>
        </Upload.Dragger>
        <UploadQueue items={queue} onDismiss={dropItem} fallbackIcon={Image01Icon} />
        <p className={styles.bulk}>
          <Translation translationKey={Localization.Admin.emojiUploadBulkGuide} />
        </p>
      </Panel>

      <Panel
        flush
        title={t(E.yours)}
        description={emojis.length > 0 ? t(E.count, { count: emojis.length }) : undefined}
      >
        {emojis.length > 20 && (
          <Toolbar>
            <SearchField value={query} onChange={setQuery} label={t(E.search)} />
          </Toolbar>
        )}
        {loading ? <div className={styles.placeholder} aria-busy="true" /> : gallery()}
      </Panel>
    </>
  );
};

Emoji.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};

export default Emoji;
