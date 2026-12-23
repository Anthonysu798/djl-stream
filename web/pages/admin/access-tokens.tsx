import { ReactElement, useEffect, useState } from 'react';
import { Button } from 'antd';
import { Add01Icon, Delete02Icon, Key01Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import {
  fetchData,
  ACCESS_TOKENS,
  DELETE_ACCESS_TOKEN,
  CREATE_ACCESS_TOKEN,
} from '../../utils/apis';
import { Localization } from '../../types/localization';
import { useToastStack } from '../../components/arc/toast-stack/toast-stack';
import { confirmAction } from '../../components/admin/data/confirmAction';
import { DataColumn, DataTable } from '../../components/admin/data/DataTable';
import { formatWhen } from '../../components/admin/data/formatWhen';
import { Pill, PillGroup } from '../../components/admin/data/Pill';
import { RowAction, RowActions } from '../../components/admin/data/RowActions';
import { SecretValue } from '../../components/admin/data/SecretValue';
import { tokenScopes } from '../../components/admin/integrations/scopes';
import { TokenDialog } from '../../components/admin/integrations/TokenDialog';
import { EmptyState, PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { Icon } from '../../components/ui/Icon/Icon';
import styles from '../../components/admin/data/pages.module.scss';

const { AccessTokens: A, Data } = Localization.Admin;

type AccessToken = {
  accessToken: string;
  displayName: string;
  scopes: string[];
  lastUsed?: string | null;
};

const AccessTokens = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const [tokens, setTokens] = useState<AccessToken[]>([]);
  const [loading, setLoading] = useState(true);
  const [isDialogOpen, setIsDialogOpen] = useState(false);

  const getAccessTokens = async () => {
    try {
      const result = await fetchData(ACCESS_TOKENS);
      setTokens(Array.isArray(result) ? result : []);
    } catch (error) {
      toast({ type: 'error', title: t(A.loadFailed), description: error?.message });
    }
    setLoading(false);
  };

  useEffect(() => {
    getAccessTokens();
  }, []);

  const createToken = async (name: string, scopes: string[]) => {
    const newToken: AccessToken = await fetchData(CREATE_ACCESS_TOKEN, {
      method: 'POST',
      data: { name, scopes },
    });
    setTokens(current => [...current, newToken]);
    return newToken.accessToken;
  };

  const deleteToken = ({ accessToken, displayName }: AccessToken) =>
    confirmAction({
      title: t(A.deleteTitle, { name: displayName }),
      content: t(A.deleteBody),
      okText: t(A.delete),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: async () => {
        try {
          await fetchData(DELETE_ACCESS_TOKEN, { method: 'POST', data: { token: accessToken } });
          toast({ type: 'success', title: t(A.deleted, { name: displayName }) });
          await getAccessTokens();
          return true;
        } catch (error) {
          toast({ type: 'error', title: t(A.deleteFailed), description: error?.message });
          return false;
        }
      },
    });

  const columns: DataColumn<AccessToken>[] = [
    {
      title: t(A.name),
      dataIndex: 'displayName',
      key: 'displayName',
      narrow: 'lead',
      render: name => <strong className={styles.lead}>{name}</strong>,
    },
    {
      title: t(A.token),
      dataIndex: 'accessToken',
      key: 'accessToken',
      narrow: 'block',
      render: (value, { displayName }) => (
        <SecretValue value={value} copyLabel={t(A.copyToken, { name: displayName })} />
      ),
    },
    {
      title: t(A.scopes),
      dataIndex: 'scopes',
      key: 'scopes',
      narrow: 'block',
      render: (scopes: string[]) => (
        <PillGroup>
          {tokenScopes
            .filter(scope => scopes?.includes(scope.value))
            .map(scope => (
              <Pill
                key={scope.value}
                tone={scope.sensitive ? 'warning' : 'neutral'}
                title={t(scope.description)}
              >
                {t(scope.name)}
              </Pill>
            ))}
        </PillGroup>
      ),
    },
    {
      title: t(A.lastUsed),
      dataIndex: 'lastUsed',
      key: 'lastUsed',
      width: '9rem',
      render: lastUsed =>
        lastUsed ? (
          <span className={styles.meta}>{formatWhen(lastUsed)}</span>
        ) : (
          <span className={styles.never}>{t(A.never)}</span>
        ),
    },
    {
      key: 'actions',
      width: '4rem',
      narrow: 'actions',
      render: (_, token) => (
        <RowActions>
          <RowAction
            danger
            icon={Delete02Icon}
            label={t(A.deleteNamed, { name: token.displayName })}
            onClick={() => deleteToken(token)}
          />
        </RowActions>
      ),
    },
  ];

  const createButton = (
    <Button
      type="primary"
      icon={<Icon icon={Add01Icon} size={16} />}
      onClick={() => setIsDialogOpen(true)}
    >
      {t(A.newToken)}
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
        actions={tokens.length > 0 && createButton}
      />
      <Panel flush>
        <DataTable
          rowKey="accessToken"
          columns={columns}
          dataSource={tokens}
          loading={loading}
          empty={
            <EmptyState
              icon={<Icon icon={Key01Icon} size={20} />}
              title={t(A.empty)}
              action={createButton}
            >
              {t(A.emptyHint)}
            </EmptyState>
          }
        />
      </Panel>
      <TokenDialog
        open={isDialogOpen}
        onClose={() => setIsDialogOpen(false)}
        onCreate={createToken}
      />
    </>
  );
};

AccessTokens.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};

export default AccessTokens;
