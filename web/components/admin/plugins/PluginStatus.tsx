import { FC } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { Plugin } from '../../../interfaces/plugin';
import { Localization } from '../../../types/localization';
import { Pill, PillProps } from '../data/Pill';

const { Plugins: P } = Localization.Admin;

const statusOf = (plugin: Plugin): { tone: PillProps['tone']; label: string; hint?: string } => {
  if (plugin.pendingPermissions?.length > 0) {
    return {
      tone: 'warning',
      label: P.statusPendingApproval,
      hint: P.statusPendingApprovalTooltip,
    };
  }
  if (plugin.lastError) return { tone: 'error', label: P.statusError };
  if (plugin.autoDisabled) {
    return { tone: 'error', label: P.statusAutoDisabled, hint: P.statusAutoDisabledTooltip };
  }
  if (plugin.loaded) return { tone: 'ok', label: P.statusRunning };
  if (plugin.enabled) return { tone: 'warning', label: P.statusEnabledNotLoaded };
  return { tone: 'neutral', label: P.statusDisabled };
};

export const PluginStatus: FC<{ plugin: Plugin }> = ({ plugin }) => {
  const { t } = useTranslation();
  const { tone, label } = statusOf(plugin);
  return <Pill tone={tone}>{t(label)}</Pill>;
};

// Why a plugin is waiting or was stopped, and what to do about it.
export const PluginStatusHint: FC<{ plugin: Plugin; className?: string }> = ({
  plugin,
  className,
}) => {
  const { t } = useTranslation();
  const { hint } = statusOf(plugin);
  return hint ? <p className={className}>{t(hint)}</p> : null;
};
