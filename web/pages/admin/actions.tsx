import { ReactElement, useContext, useState } from 'react';
import { Button } from 'antd';
import {
  Add01Icon,
  CodeIcon,
  CursorMagicSelection01Icon,
  Delete02Icon,
  PencilEdit02Icon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import { ExternalAction, ExternalActionUtils } from '../../interfaces/external-action';
import { API_EXTERNAL_ACTIONS, postConfigUpdateToAPI } from '../../utils/config-constants';
import { ServerStatusContext } from '../../utils/server-status-context';
import { Localization } from '../../types/localization';
import { ActionButton } from '../../components/action-buttons/ActionButton/ActionButton';
import { CopyButton } from '../../components/arc/copy-button/copy-button';
import { useToastStack } from '../../components/arc/toast-stack/toast-stack';
import { confirmAction } from '../../components/admin/data/confirmAction';
import { DataColumn, DataTable } from '../../components/admin/data/DataTable';
import { Pill } from '../../components/admin/data/Pill';
import { RowAction, RowActions } from '../../components/admin/data/RowActions';
import { ActionDialog } from '../../components/admin/integrations/ActionDialog';
import { EmptyState, PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { Icon } from '../../components/ui/Icon/Icon';
import listStyles from '../../components/admin/data/pages.module.scss';
import styles from '../../components/admin/integrations/integrations.module.scss';

const { Actions: A, Data } = Localization.Admin;

const Actions = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { serverConfig, setFieldInConfigState } = useContext(ServerStatusContext) || {};
  const actions: ExternalAction[] = serverConfig?.externalActions || [];

  // The position being edited, or -1 for a new action.
  const [editing, setEditing] = useState(-1);
  const [isDialogOpen, setIsDialogOpen] = useState(false);

  // The API takes the whole list. The table follows the saved config, so
  // nothing moves until the server has agreed. Resolves to an error message.
  const save = async (value: ExternalAction[]) => {
    let failure: string | undefined;
    await postConfigUpdateToAPI({
      apiPath: API_EXTERNAL_ACTIONS,
      data: { value },
      onSuccess: () => setFieldInConfigState({ fieldName: 'externalActions', value, path: '' }),
      onError: (message: string) => {
        failure = message || t(A.saveFailed);
      },
    });
    return failure;
  };

  const saveAction = async (action: ExternalAction) => {
    const failure = await save(
      editing >= 0
        ? actions.map((other, index) => (index === editing ? action : other))
        : [...actions, action],
    );
    if (!failure) toast({ type: 'success', title: t(A.saved, { title: action.title }) });
    return failure;
  };

  const deleteAction = (index: number) => {
    const { title } = actions[index];
    confirmAction({
      title: t(A.deleteTitle, { title }),
      content: t(A.deleteBody),
      okText: t(A.delete),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: async () => {
        const failure = await save(actions.filter((_, other) => other !== index));
        if (failure) toast({ type: 'error', title: t(A.saveFailed), description: failure });
        else toast({ type: 'success', title: t(A.deleted, { title }) });
        return !failure;
      },
    });
  };

  const openDialog = (index: number) => {
    setEditing(index);
    setIsDialogOpen(true);
  };

  const columns: DataColumn<ExternalAction>[] = [
    {
      title: t(A.button),
      key: 'title',
      width: '30%',
      narrow: 'lead',
      render: (_, action, index) => (
        <ActionButton
          primary={false}
          action={action}
          externalActionSelected={() => openDialog(index)}
        />
      ),
    },
    {
      title: t(A.details),
      dataIndex: 'description',
      key: 'description',
      narrow: 'block',
      render: description => description && <span className={listStyles.meta}>{description}</span>,
    },
    {
      title: t(A.opens),
      key: 'url',
      narrow: 'block',
      render: (_, action) => (
        <span className={styles.actionCell}>
          {action.html ? (
            <Pill icon={CodeIcon}>{t(A.html)}</Pill>
          ) : (
            <span className={styles.address}>
              <code>{action.url}</code>
              <CopyButton iconOnly variant="plain" value={action.url} label={t(A.copyUrl)} />
            </span>
          )}
          <span className={styles.actionHint}>
            {t(!action.openExternally || action.html ? A.inOverlay : A.inTab)}
          </span>
        </span>
      ),
    },
    {
      key: 'actions',
      width: '7rem',
      narrow: 'actions',
      render: (_, action, index) => (
        <RowActions>
          <RowAction
            icon={PencilEdit02Icon}
            label={t(A.editNamed, { title: action.title })}
            onClick={() => openDialog(index)}
          />
          <RowAction
            danger
            icon={Delete02Icon}
            label={t(A.deleteNamed, { title: action.title })}
            onClick={() => deleteAction(index)}
          />
        </RowActions>
      ),
    },
  ];

  const createButton = (
    <Button
      type="primary"
      icon={<Icon icon={Add01Icon} size={16} />}
      onClick={() => openDialog(-1)}
    >
      {t(A.newAction)}
    </Button>
  );

  return (
    <>
      <PageHeader
        title={t(A.title)}
        description={
          <>
            {t(A.description)}{' '}
            <a
              href="https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#integrations"
              target="_blank"
              rel="noopener noreferrer"
            >
              {t(A.docs)}
            </a>
          </>
        }
        actions={actions.length > 0 && createButton}
      />
      <Panel flush>
        <DataTable
          rowKey={ExternalActionUtils.generateKey}
          columns={columns}
          dataSource={actions}
          empty={
            <EmptyState
              icon={<Icon icon={CursorMagicSelection01Icon} size={20} />}
              title={t(A.empty)}
              action={createButton}
            >
              {t(A.emptyHint)}
            </EmptyState>
          }
        />
      </Panel>
      <ActionDialog
        open={isDialogOpen}
        action={editing >= 0 ? actions[editing] : null}
        onClose={() => setIsDialogOpen(false)}
        onSave={saveAction}
      />
    </>
  );
};

Actions.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};

export default Actions;
