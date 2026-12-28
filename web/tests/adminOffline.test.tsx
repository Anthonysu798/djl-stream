import { render, screen, within } from '@testing-library/react';
import { AdminFixture } from '../components/admin/shell/AdminFixture';
import { Offline } from '../components/admin/Offline';
import { ConfigDetails } from '../types/config-section';
import { Localization } from '../types/localization';

jest.mock('../utils/i18n', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

const { checkPassword, checkPasswordShort, done, toDo } = Localization.Admin.Offline;

const renderChecklist = (adminPasswordIsDefault?: boolean) =>
  render(
    <AdminFixture adminPasswordIsDefault={adminPasswordIsDefault}>
      <Offline logs={[]} config={{} as ConfigDetails} />
    </AdminFixture>,
  );

describe('admin password in the setup checklist', () => {
  it.each([
    [true, toDo],
    [false, done],
  ])('follows whether it is the default (%s), and leads to its setting', (isDefault, state) => {
    renderChecklist(isDefault);
    const link = screen.getByText(checkPassword).closest('a');
    expect(link).toHaveAttribute('href', '/admin/config/server');
    expect(within(link).getByRole('img')).toHaveAccessibleName(state);
  });

  it('asks for a longer one', () => {
    render(
      <AdminFixture adminPasswordIsDefault={false} config={{ adminPasswordIsShort: true }}>
        <Offline logs={[]} config={{} as ConfigDetails} />
      </AdminFixture>,
    );
    const link = screen.getByText(checkPasswordShort).closest('a');
    expect(within(link).getByRole('img')).toHaveAccessibleName(toDo);
  });

  it('is left out while the server has not told', () => {
    renderChecklist();
    expect(screen.queryByText(checkPassword)).not.toBeInTheDocument();
  });
});
