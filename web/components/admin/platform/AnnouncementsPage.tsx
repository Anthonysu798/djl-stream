import { FC, useCallback, useEffect, useState } from 'react';
import { AnnouncementList } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Loader } from '../../ui/Loader/Loader';
import { LoadFailed } from '../data/LoadFailed';
import { PageHeader, Panel } from '../ui/AdminPage';
import { AnnouncementForm } from './AnnouncementForm';
import { AnnouncementProgress } from './AnnouncementProgress';
import { NoticePanel } from './NoticePanel';
import { noticeSignedOut } from './usePlatformRequest';
import styles from './platform.module.scss';

const { Announcements } = Localization.Admin;

const REFRESH = 5_000;

// What the operator tells everybody, on the site and by email.
export const AnnouncementsPage: FC = () => {
  const { t } = useTranslation();
  // Null until the server has answered.
  const [list, setList] = useState<AnnouncementList | null>(null);
  const [failed, setFailed] = useState(false);

  const load = useCallback(async () => {
    try {
      setList(await platformApi.getAnnouncements());
      setFailed(false);
    } catch (error) {
      noticeSignedOut(error);
      setFailed(true);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const isSending = Boolean(list?.announcements.some(({ state }) => state === 'sending'));
  useEffect(() => {
    if (!isSending) return undefined;
    const timer = setInterval(load, REFRESH);
    return () => clearInterval(timer);
  }, [isSending, load]);

  const email = () => {
    // What was there stays while a refresh fails.
    if (failed && !list) return <LoadFailed onRetry={load} />;
    if (!list) {
      return (
        <div className={styles.loading}>
          <Loader />
        </div>
      );
    }
    if (!list.emailEnabled) return <p className={styles.lead}>{t(Announcements.noMailServer)}</p>;
    return <AnnouncementForm audience={list.audience} onStarted={load} />;
  };

  return (
    <>
      <PageHeader title={t(Announcements.title)} description={t(Announcements.description)} />
      <NoticePanel />
      {!isSending && (
        <Panel title={t(Announcements.email)} description={t(Announcements.emailHint)}>
          {email()}
        </Panel>
      )}
      {list && list.announcements.length > 0 && (
        <Panel title={t(isSending ? Announcements.email : Announcements.history)}>
          <ul className={styles.announcements}>
            {list.announcements.map(announcement => (
              <AnnouncementProgress
                key={announcement.id}
                announcement={announcement}
                isBlocked={isSending}
                onChanged={load}
              />
            ))}
          </ul>
        </Panel>
      )}
    </>
  );
};
