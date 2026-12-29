import { FC, useCallback, useEffect, useState } from 'react';
import { Button } from 'antd';
import { Delete02Icon, PencilEdit02Icon, PlusSignIcon } from '@hugeicons/core-free-icons';
import { Category } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { useCategoryName } from '../../platform/useCategoryName';
import { Icon } from '../../ui/Icon/Icon';
import { confirmAction } from '../data/confirmAction';
import { DataColumn, DataTable } from '../data/DataTable';
import { formatNumber } from '../data/formatWhen';
import { LoadFailed } from '../data/LoadFailed';
import { RowAction, RowActions } from '../data/RowActions';
import { PageHeader, Panel } from '../ui/AdminPage';
import { CategoryDialog } from './CategoryDialog';
import { noticeSignedOut, usePlatformRequest } from './usePlatformRequest';
import pages from '../data/pages.module.scss';

const { Discover, Operator } = Localization.Platform;
const { Data, Recordings, Users } = Localization.Admin;

// These have translated names, which a new one would not replace.
const isBuiltIn = ({ slug }: Category) => Object.hasOwn(Discover.Categories, slug);

// What streams can be about.
export const CategoriesPage: FC = () => {
  const { t } = useTranslation();
  const run = usePlatformRequest();
  const nameOf = useCategoryName();
  // Null until the server has answered.
  const [categories, setCategories] = useState<Category[] | null>(null);
  const [failed, setFailed] = useState(false);
  const [editing, setEditing] = useState<Category | 'new' | null>(null);

  const load = useCallback(async () => {
    try {
      setCategories(await platformApi.getCategories());
      setFailed(false);
    } catch (error) {
      noticeSignedOut(error);
      setFailed(true);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const save = async (slug: string, name: string) => {
    const worked = await run(
      () => platformApi.savePlatformCategory(slug, { name }),
      t(Operator.categorySaved, { name }),
    );
    if (worked) load();
    return worked;
  };

  const remove = (category: Category) => {
    const name = nameOf(category);
    confirmAction({
      title: t(Users.deleteTitle, { name }),
      content: t(Operator.deleteBody),
      okText: t(Recordings.delete, { name }),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: async () => {
        const worked = await run(
          () => platformApi.deletePlatformCategory(category.slug),
          t(Users.deleteDone, { name }),
        );
        if (worked) load();
        return worked;
      },
    });
  };

  const columns: DataColumn<Category>[] = [
    {
      title: t(Users.name),
      key: 'name',
      narrow: 'lead',
      render: (_, category) => <span className={pages.lead}>{nameOf(category)}</span>,
    },
    {
      title: t(Operator.address),
      key: 'slug',
      width: '30%',
      render: (_, { slug }) => <span className={pages.meta}>/category/{slug}</span>,
    },
    {
      title: t(Operator.liveNow),
      key: 'channels',
      width: '9rem',
      align: 'end',
      render: (_, { channels }) => formatNumber(channels),
    },
    {
      key: 'actions',
      width: '6rem',
      narrow: 'actions',
      render: (_, category) => (
        <RowActions>
          {!isBuiltIn(category) && (
            <RowAction
              icon={PencilEdit02Icon}
              label={t(Operator.rename, { name: category.name })}
              onClick={() => setEditing(category)}
            />
          )}
          <RowAction
            danger
            icon={Delete02Icon}
            label={t(Recordings.delete, { name: nameOf(category) })}
            onClick={() => remove(category)}
          />
        </RowActions>
      ),
    },
  ];

  return (
    <>
      <PageHeader
        title={t(Operator.categories)}
        description={t(Operator.categoriesHint)}
        actions={
          <Button
            type="primary"
            icon={<Icon icon={PlusSignIcon} size={16} />}
            onClick={() => setEditing('new')}
          >
            {t(Operator.addCategory)}
          </Button>
        }
      />
      <Panel flush>
        {failed ? (
          <LoadFailed onRetry={load} />
        ) : (
          <DataTable
            columns={columns}
            dataSource={categories ?? []}
            loading={!categories}
            rowKey="slug"
          />
        )}
      </Panel>
      {editing && (
        <CategoryDialog
          category={editing === 'new' ? undefined : editing}
          taken={(categories ?? []).map(({ slug }) => slug)}
          onClose={() => setEditing(null)}
          onSave={save}
        />
      )}
    </>
  );
};
