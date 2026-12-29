import { FC, useState } from 'react';
import { useSelectedLanguage } from '../../../utils/i18n';
import { ArrowUpRight01Icon } from '@hugeicons/core-free-icons';
import { textDirection } from '../../../utils/format';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { BrandMark } from '../../common/BrandMark/BrandMark';
import { Icon } from '../../ui/Icon/Icon';
import { ThemeToggle } from '../shell/ThemeToggle';
import { SignInForm, SignInFormProps, SignInMood } from './SignInForm';
import { Studio, StreamState } from './Studio';
import styles from './SignInScreen.module.scss';

export type SignInScreenProps = Pick<SignInFormProps, 'onSignedIn' | 'submit'> & {
  // The streamer's own name for the server, once known.
  serverName?: string;
  stream?: StreamState;
};

const { SignIn, Shell } = Localization.Admin;

export const SignInScreen: FC<SignInScreenProps> = ({
  serverName = '',
  stream,
  onSignedIn,
  submit,
}) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const [mood, setMood] = useState<SignInMood>('idle');

  return (
    <div className={styles.screen} dir={textDirection(lang)}>
      <main className={styles.side}>
        <BrandMark size={36} withName />
        <div className={styles.form}>
          <h1>{t(SignIn.title)}</h1>
          <p className={styles.lead}>{t(SignIn.lead)}</p>
          <SignInForm onSignedIn={onSignedIn} onMood={setMood} submit={submit} />
        </div>
        <div className={styles.foot}>
          <a href="/" className={styles.link}>
            {t(Shell.viewPage)}
            <Icon icon={ArrowUpRight01Icon} size={16} mirrors />
          </a>
          <ThemeToggle />
        </div>
      </main>
      <Studio name={serverName} stream={stream} mood={mood} />
    </div>
  );
};
