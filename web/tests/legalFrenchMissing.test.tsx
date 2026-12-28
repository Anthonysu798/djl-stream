import '@testing-library/jest-dom';
import { act, render, screen } from '@testing-library/react';
import { Provider } from 'jotai';
import { legalBySlug } from '../components/platform/info/legal';
import { LegalPage } from '../components/platform/info/LegalPage';
import { showLanguage } from '../utils/i18n';

jest.mock('next/router', () => ({ useRouter: () => ({ query: {}, isReady: true, asPath: '/' }) }));
jest.mock('../components/platform/info/legal/fr', () => {
  throw new Error('offline');
});

test('the English text stays when the French one does not arrive, and says why', async () => {
  const log = jest.spyOn(console, 'error').mockImplementation(() => undefined);
  render(
    <Provider>
      <LegalPage document={legalBySlug('terms').document} title="Conditions d'utilisation" />
    </Provider>,
  );
  await act(async () => {
    await showLanguage('fr');
  });
  expect(await screen.findByRole('button', { name: 'Réessayer' })).toBeInTheDocument();
  expect(screen.getByRole('status')).toHaveTextContent('Impossible de charger cette langue');
  // The other note would promise a text that is not there.
  expect(screen.queryByRole('note')).not.toBeInTheDocument();
  const text = screen.getByText(/at least 14 years old/);
  expect(text.closest('[lang]')).toHaveAttribute('lang', 'en');
  expect(log).toHaveBeenCalledWith(expect.stringContaining('French legal'), expect.any(Error));
  log.mockRestore();
});
