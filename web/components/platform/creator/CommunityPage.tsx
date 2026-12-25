import { FC, FormEvent, MouseEvent, useCallback, useEffect, useState } from 'react';
import { Shield01Icon, UserBlock01Icon, UserGroupIcon } from '@hugeicons/core-free-icons';
import { ChannelPeople, ChannelPerson } from '../../../interfaces/platform';
import { PlatformApiError, platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { EmptyState, PageHeader, Panel } from '../../admin/ui/AdminPage';
import SegmentedControl from '../../arc/segmented-control/segmented-control';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { Icon } from '../../ui/Icon/Icon';
import { Loader } from '../../ui/Loader/Loader';
import { Button } from '../Button/Button';
import { LoadFailed } from '../discover/Notice/Notice';
import { errorKey } from '../errors';
import { Field, TextInput } from '../Field/Field';
import { useSession } from '../session';
import { useNumbers } from '../useNumbers';
import { PersonRow } from './PersonRow';
import { useFormats } from './useFormats';
import styles from './CommunityPage.module.scss';

const { Creator, Shell } = Localization.Platform;
// These are only in English so far. Everything else here is translated.
const { Users } = Localization.Admin;

const PAGE = 25;

type View = 'followers' | 'moderators' | 'bans';

type PeopleList = {
  // Null until the server has answered.
  list: ChannelPeople | null;
  error: unknown;
  load: () => Promise<void>;
  loadMore: () => Promise<void>;
  // Takes somebody off the list who is known to be gone. Reading it again would
  // fold it to its first page.
  drop: (username: string) => void;
};

// People of one kind, a page at a time.
const usePeople = (
  get: (query: { offset: number; limit: number }) => Promise<ChannelPeople>,
): PeopleList => {
  const [list, setList] = useState<ChannelPeople | null>(null);
  const [error, setError] = useState<unknown>(null);

  const load = useCallback(async () => {
    setError(null);
    try {
      setList(await get({ offset: 0, limit: PAGE }));
    } catch (problem) {
      setError(problem);
    }
  }, [get]);

  const loadMore = useCallback(async () => {
    const next = await get({ offset: list?.people.length ?? 0, limit: PAGE });
    // Somebody who came in the meantime moves the others down the list.
    const known = new Set(list?.people.map(({ username }) => username));
    setList({
      total: next.total,
      people: [
        ...(list?.people ?? []),
        ...next.people.filter(({ username }) => !known.has(username)),
      ],
    });
  }, [get, list]);

  const drop = useCallback((username: string) => {
    setList(before => {
      const people = before.people.filter(person => person.username !== username);
      return { people, total: before.total - (before.people.length - people.length) };
    });
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  return { list, error, load, loadMore, drop };
};

const AddModerator: FC<{ handle: string; onAdded: () => void }> = ({ handle, onAdded }) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const [name, setName] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const explain = (problem: unknown) => {
    const code = problem instanceof PlatformApiError ? problem.code : '';
    if (code === 'not_found') return t(Creator.unknownUser);
    return t(errorKey(problem));
  };

  const add = async (event: FormEvent) => {
    event.preventDefault();
    const username = name.trim().replace(/^@/, '');
    if (!username || busy) return;
    setBusy(true);
    try {
      await platformApi.addChannelModerator(handle, username);
      toast({ type: 'success', title: t(Users.promoteDone, { name: username }) });
      setName('');
      onAdded();
    } catch (problem) {
      setError(explain(problem));
    }
    setBusy(false);
  };

  return (
    <form className={styles.add} onSubmit={add}>
      <Field label={t(Creator.addModerator)} hint={t(Creator.moderatorHint)} error={error}>
        {control => (
          <div className={styles.addRow}>
            <TextInput
              {...control}
              value={name}
              maxLength={26}
              autoComplete="off"
              autoCapitalize="none"
              spellCheck={false}
              placeholder={t(Creator.username)}
              onChange={event => {
                setName(event.target.value);
                setError('');
              }}
            />
            <Button type="submit" size="large" busy={busy} disabled={!name.trim()}>
              {t(Localization.Frontend.BrowserNotifyModal.iosAddButton)}
            </Button>
          </div>
        )}
      </Field>
    </form>
  );
};

type PeopleProps = {
  people: PeopleList;
  empty: { icon: typeof UserGroupIcon; title: string; hint: string };
  row: (person: ChannelPerson) => React.ReactNode;
};

const People: FC<PeopleProps> = ({ people: { list, error, load, loadMore }, empty, row }) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const [busy, setBusy] = useState(false);

  if (error) {
    return (
      <div className={styles.failed}>
        <LoadFailed error={error} retry={load} />
      </div>
    );
  }
  if (!list) {
    return (
      <div className={styles.loading}>
        <Loader />
      </div>
    );
  }
  if (list.people.length === 0) {
    return (
      <EmptyState icon={<Icon icon={empty.icon} size={20} />} title={empty.title}>
        {empty.hint}
      </EmptyState>
    );
  }

  const more = async () => {
    setBusy(true);
    try {
      await loadMore();
    } catch (problem) {
      toast({ type: 'error', title: t(errorKey(problem)) });
    }
    setBusy(false);
  };

  return (
    <>
      <ul className={styles.people}>{list.people.map(row)}</ul>
      {list.people.length < list.total && (
        <div className={styles.more}>
          <Button busy={busy} onClick={more}>
            {t(Shell.showMore)}
          </Button>
        </div>
      )}
    </>
  );
};

// What is left of a ban. Nothing for one without an end.
const minutesUntil = (until: string | undefined) =>
  until ? Math.max(1, Math.ceil((new Date(until).getTime() - Date.now()) / 60_000)) : undefined;

// The button that takes the focus over from one whose row goes away.
const nextButton = (button: HTMLElement): HTMLElement | null => {
  const row = button.closest('li');
  return (row?.nextElementSibling ?? row?.previousElementSibling)?.querySelector('button');
};

// The people around the channel: who follows, who helps and who is banned.
export const CommunityPage: FC = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const numbers = useNumbers();
  const formats = useFormats();
  const handle = useSession().account.username;
  const [view, setView] = useState<View>('followers');
  // Whose row waits for the server.
  const [busyWith, setBusyWith] = useState('');

  const followers = usePeople(platformApi.getCreatorFollowers);
  const moderators = usePeople(
    useCallback(() => platformApi.getChannelModerators(handle), [handle]),
  );
  const bans = usePeople(useCallback(query => platformApi.getChannelBans(handle, query), [handle]));

  // Takes somebody off a list, says how it went and offers the way back.
  const takeOff = async (
    { currentTarget }: MouseEvent<HTMLElement>,
    { username: name }: ChannelPerson,
    list: PeopleList,
    remove: () => Promise<void>,
    done: string,
    undo: () => Promise<void>,
  ) => {
    setBusyWith(name);
    const next = nextButton(currentTarget);
    try {
      await remove();
      if (document.activeElement === currentTarget) next?.focus();
      list.drop(name);
      toast({ type: 'success', title: done, action: { label: t(Creator.undo), onClick: undo } });
    } catch (error) {
      toast({ type: 'error', title: t(errorKey(error)) });
    }
    setBusyWith('');
  };

  const putBack = async (list: PeopleList, add: () => Promise<void>, done: string) => {
    try {
      await add();
      toast({ type: 'success', title: done });
    } catch (error) {
      toast({ type: 'error', title: t(errorKey(error)) });
    }
    await list.load();
  };

  const demote = (event: MouseEvent<HTMLElement>, person: ChannelPerson) => {
    const name = person.username;
    return takeOff(
      event,
      person,
      moderators,
      () => platformApi.removeChannelModerator(handle, name),
      t(Users.demoteDone, { name }),
      () =>
        putBack(
          moderators,
          () => platformApi.addChannelModerator(handle, name),
          t(Users.promoteDone, { name }),
        ),
    );
  };

  const lift = (event: MouseEvent<HTMLElement>, person: ChannelPerson) => {
    const { username: name, reason, until } = person;
    return takeOff(
      event,
      person,
      bans,
      () => platformApi.unbanFromChannel(handle, name),
      t(Users.unbanDone, { name }),
      () =>
        putBack(
          bans,
          () => platformApi.banFromChannel(handle, name, { reason, minutes: minutesUntil(until) }),
          t(Localization.Frontend.Moderation.userBanned, { name }),
        ),
    );
  };

  const since = (person: ChannelPerson) => (
    <time dateTime={person.since}>{t(Creator.since, { date: formats.date(person.since) })}</time>
  );

  const count = ({ list }: PeopleList) =>
    list && <span className={styles.count}>{numbers.short(list.total)}</span>;

  return (
    <div className={styles.page}>
      <PageHeader title={t(Creator.community)} />
      <div className={styles.views}>
        <SegmentedControl
          label={t(Creator.community)}
          value={view}
          onValueChange={next => setView(next as View)}
          options={[
            {
              value: 'followers',
              label: t(Localization.Frontend.Page.followers),
              accessory: count(followers),
            },
            { value: 'moderators', label: t(Users.viewModerators), accessory: count(moderators) },
            { value: 'bans', label: t(Users.banned), accessory: count(bans) },
          ]}
        />
      </div>
      <Panel flush>
        {view === 'followers' && (
          <People
            people={followers}
            empty={{
              icon: UserGroupIcon,
              title: t(Creator.noFollowers),
              hint: t(Creator.noFollowersHint),
            }}
            row={person => <PersonRow key={person.username} person={person} time={since(person)} />}
          />
        )}
        {view === 'moderators' && (
          <>
            <AddModerator handle={handle} onAdded={moderators.load} />
            <People
              people={moderators}
              empty={{
                icon: Shield01Icon,
                title: t(Users.noModerators),
                hint: t(Creator.noModeratorsHint),
              }}
              row={person => (
                <PersonRow
                  key={person.username}
                  person={person}
                  time={since(person)}
                  action={
                    <Button
                      size="small"
                      busy={busyWith === person.username}
                      aria-label={`${t(Creator.remove)}: ${person.username}`}
                      onClick={event => demote(event, person)}
                    >
                      {t(Creator.remove)}
                    </Button>
                  }
                />
              )}
            />
          </>
        )}
        {view === 'bans' && (
          <People
            people={bans}
            empty={{
              icon: UserBlock01Icon,
              title: t(Users.noBanned),
              hint: t(Creator.noBannedHint),
            }}
            row={person => (
              <PersonRow
                key={person.username}
                person={person}
                note={person.reason ? <bdi>{person.reason}</bdi> : t(Creator.noReason)}
                time={
                  person.until
                    ? t(Creator.until, { date: formats.dateTime(person.until) })
                    : t(Creator.forGood)
                }
                action={
                  <Button
                    size="small"
                    busy={busyWith === person.username}
                    aria-label={`${t(Users.unban)}: ${person.username}`}
                    onClick={event => lift(event, person)}
                  >
                    {t(Users.unban)}
                  </Button>
                }
              />
            )}
          />
        )}
      </Panel>
    </div>
  );
};
