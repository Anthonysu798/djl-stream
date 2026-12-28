import { FC, useState } from 'react';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { saveFile } from '../../../../utils/saveFile';
import { useTranslation } from '../../../../utils/useTranslation';
import { useToastStack } from '../../../arc/toast-stack/toast-stack';
import { Button } from '../../Button/Button';
import { errorKey } from '../../errors';
import { useSession } from '../../session';
import { SettingsRow } from './SettingsFrame';
import styles from './settings.module.scss';

const { Account } = Localization.Platform;

// A copy of what the site knows about somebody, which privacy laws give them a
// right to.
export const ExportSetting: FC = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { account } = useSession();
  const [isBusy, setIsBusy] = useState(false);

  const download = async () => {
    setIsBusy(true);
    try {
      const data = await platformApi.exportAccount();
      const day = new Date().toISOString().slice(0, 10);
      saveFile(
        `djl-stream-${account.username}-${day}.json`,
        'application/json',
        JSON.stringify(data, null, '\t'),
      );
    } catch (error) {
      toast({ type: 'error', title: t(errorKey(error)) });
    }
    setIsBusy(false);
  };

  return (
    <SettingsRow title={t(Account.exportData)} help={t(Account.exportHelp)}>
      <div className={styles.end}>
        <Button size="small" busy={isBusy} onClick={download}>
          {t(Account.exportData)}
        </Button>
      </div>
    </SettingsRow>
  );
};
