import { FC, useRef, useState } from 'react';
import Image from 'next/image';
import { Cancel01Icon, Image01Icon, Link01Icon, PlusSignIcon } from '@hugeicons/core-free-icons';
import { PlatformAccount } from '../../../../interfaces/platform';
import { platformApi, PlatformApiError } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useDraftFields } from '../../../../utils/useDraft';
import { useTranslation } from '../../../../utils/useTranslation';
import { useToastStack } from '../../../arc/toast-stack/toast-stack';
import { Icon } from '../../../ui/Icon/Icon';
import { Avatar } from '../../Avatar/Avatar';
import { Button } from '../../Button/Button';
import { errorKey } from '../../errors';
import { TextInput } from '../../Field/Field';
import { useSession } from '../../session';
import { useNumbers } from '../../useNumbers';
import { parseLink } from '../linkPlatform';
import { PictureField } from '../pictures/PictureField';
import { useAccountUpdate } from '../useAccountUpdate';
import { LeaveWarning } from './LeaveWarning';
import { SettingsRow } from './SettingsFrame';
import styles from './settings.module.scss';

const { Account } = Localization.Platform;

const MAX_BIO = 300;
const MAX_LINKS = 5;
const AVATAR = { width: 400, height: 400 };
const BANNER = { width: 1500, height: 500 };

const lengthOf = (text: string) => Array.from(text).length;

type Profile = { bio: string; links: string[] };

const profileOf = ({ bio, links }: PlatformAccount): Profile => ({
  bio,
  links: links.map(({ url }) => url),
});

const isFilled = (link: string) => link.trim() !== '';

export const ProfileSettings: FC = () => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const { toast } = useToastStack();
  const { account } = useSession();
  const { updateAccount } = useAccountUpdate();
  const saved = profileOf(account);
  const [draft, setDraft] = useDraftFields(saved);
  const [showProblems, setShowProblems] = useState(false);
  const [isBusy, setIsBusy] = useState(false);
  const form = useRef<HTMLFormElement>(null);
  const addButton = useRef<HTMLButtonElement>(null);
  const { bio, links } = draft as Profile;

  const isChanged =
    bio !== saved.bio || JSON.stringify(links.filter(isFilled)) !== JSON.stringify(saved.links);
  const isWrong = (link: string) => isFilled(link) && !parseLink(link);

  const focusLink = (index: number) =>
    requestAnimationFrame(() => {
      const fields = form.current?.querySelectorAll<HTMLInputElement>('input[type=url]');
      (fields?.[index] ?? addButton.current)?.focus();
    });
  const setLinks = (next: string[]) => setDraft(current => ({ ...current, links: next }));

  const save = async () => {
    if (isBusy) return;
    const wrong = links.findIndex(isWrong);
    if (wrong >= 0) {
      setShowProblems(true);
      focusLink(wrong);
      return;
    }
    setIsBusy(true);
    try {
      const next = await platformApi.updateProfile({
        bio: bio.trim(),
        links: links.filter(isFilled).map(parseLink),
      });
      updateAccount(next);
      const kept = profileOf(next);
      // What was typed in the meantime stays.
      setDraft(current => ({
        bio: current.bio === bio ? kept.bio : current.bio,
        links: current.links === links ? kept.links : current.links,
      }));
      setShowProblems(false);
      toast({ type: 'success', title: t(Account.saved) });
    } catch (error) {
      const isAboutLinks = error instanceof PlatformApiError && error.field === 'links';
      if (isAboutLinks) setShowProblems(true);
      toast({ type: 'error', title: t(isAboutLinks ? Account.linkInvalid : errorKey(error)) });
    }
    setIsBusy(false);
  };

  return (
    <>
      <SettingsRow title={t(Account.picture)} help={t(Account.pictureHelp)}>
        <PictureField
          round
          size={AVATAR}
          hasPicture={Boolean(account.avatarUrl)}
          save={image => platformApi.setAvatar({ image })}
          remove={platformApi.removeAvatar}
        >
          <Avatar name={account.username} src={account.avatarUrl} size={72} />
        </PictureField>
      </SettingsRow>
      <SettingsRow title={t(Account.banner)} help={t(Account.bannerHelp)}>
        <PictureField
          size={BANNER}
          hasPicture={Boolean(account.bannerUrl)}
          save={image => platformApi.setBanner({ image })}
          remove={platformApi.removeBanner}
        >
          <div className={styles.banner}>
            {account.bannerUrl ? (
              <img src={account.bannerUrl} alt="" />
            ) : (
              <Icon icon={Image01Icon} size={28} />
            )}
          </div>
        </PictureField>
      </SettingsRow>
      <form
        ref={form}
        noValidate
        onSubmit={event => {
          event.preventDefault();
          save();
        }}
      >
        <SettingsRow title={t(Account.bio)} help={<span id="bio-help">{t(Account.bioHelp)}</span>}>
          <div className={styles.textarea}>
            <textarea
              rows={4}
              aria-label={t(Account.bio)}
              aria-describedby="bio-help bio-count"
              value={bio}
              onChange={event => {
                const text = Array.from(event.target.value).slice(0, MAX_BIO).join('');
                setDraft(current => ({ ...current, bio: text }));
              }}
            />
            <span id="bio-count" className={styles.count}>
              {numbers.exact(lengthOf(bio))} / {numbers.exact(MAX_BIO)}
            </span>
          </div>
        </SettingsRow>
        <SettingsRow title={t(Account.links)} help={t(Account.linksHelp)}>
          <ul className={styles.links}>
            {links.map((link, index) => {
              const number = numbers.exact(index + 1);
              const hasProblem = showProblems && isWrong(link);
              const platform = parseLink(link)?.platform;
              return (
                // The order never changes.
                <li key={index}>
                  <TextInput
                    type="url"
                    inputMode="url"
                    autoCapitalize="none"
                    spellCheck={false}
                    placeholder="https://"
                    aria-label={t(Account.linkNumber, { number })}
                    aria-invalid={hasProblem || undefined}
                    aria-describedby={hasProblem ? `link-${index}` : undefined}
                    value={link}
                    onChange={event =>
                      setLinks(links.map((each, at) => (at === index ? event.target.value : each)))
                    }
                    prefix={
                      platform && !platform.includes('.') ? (
                        <Image
                          src={`/img/platformlogos/${platform}.svg`}
                          alt=""
                          width={16}
                          height={16}
                          className={styles.logo}
                        />
                      ) : (
                        <Icon icon={Link01Icon} size={20} />
                      )
                    }
                    suffix={
                      <Button
                        size="small"
                        variant="quiet"
                        icon={Cancel01Icon}
                        aria-label={t(Account.removeLink, { number })}
                        onClick={() => {
                          setLinks(links.filter((_, at) => at !== index));
                          focusLink(Math.max(0, index - 1));
                        }}
                      />
                    }
                  />
                  {hasProblem && (
                    <p id={`link-${index}`} className={styles.problem}>
                      {t(Account.linkInvalid)}
                    </p>
                  )}
                </li>
              );
            })}
          </ul>
          {links.length < MAX_LINKS && (
            <Button
              ref={addButton}
              size="small"
              icon={PlusSignIcon}
              onClick={() => {
                setLinks([...links, '']);
                focusLink(links.length);
              }}
            >
              {t(Account.addLink)}
            </Button>
          )}
        </SettingsRow>
        {isChanged && (
          <div className={styles.saveBar}>
            <span role="status">{t(Account.unsaved)}</span>
            <div>
              <Button
                variant="quiet"
                disabled={isBusy}
                onClick={() => {
                  setDraft(saved);
                  setShowProblems(false);
                }}
              >
                {t(Account.discard)}
              </Button>
              <Button type="submit" variant="primary" busy={isBusy}>
                {t(Account.save)}
              </Button>
            </div>
          </div>
        )}
      </form>
      <LeaveWarning when={isChanged} />
    </>
  );
};
