import { act, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react';
import { ReactNode } from 'react';
import { ToggleSwitch } from '../components/admin/ToggleSwitch';
import { TokenDialog } from '../components/admin/integrations/TokenDialog';
import { postConfigUpdateToAPI } from '../utils/config-constants';
import { ServerStatusContext } from '../utils/server-status-context';
import { hasUnsavedChanges, useUnsavedChanges } from '../utils/unsavedChanges';
import { useDraft, useDraftFields } from '../utils/useDraft';
import { useListSetting } from '../utils/useListSetting';

jest.mock('next-export-i18n', () => ({ useTranslation: () => ({ t: (key: string) => key }) }));
jest.mock('../utils/config-constants', () => ({
  ...jest.requireActual('../utils/config-constants'),
  postConfigUpdateToAPI: jest.fn(),
}));

type Post = Parameters<typeof postConfigUpdateToAPI>[0];
const post = postConfigUpdateToAPI as jest.Mock<Promise<void>, [Post]>;

describe('useDraft', () => {
  const setup = () => renderHook(({ saved }) => useDraft(saved), { initialProps: { saved: 'a' } });

  test('follows the saved value until it is edited', () => {
    const { result, rerender } = setup();
    rerender({ saved: 'b' });
    expect(result.current[0]).toBe('b');
  });

  test('keeps what was typed while a save was under way', () => {
    const { result, rerender } = setup();
    act(() => result.current[1]('ab'));
    act(() => result.current[1]('abc'));
    rerender({ saved: 'ab' });
    expect(result.current[0]).toBe('abc');
  });
});

test('useDraftFields keeps an edit in one field when another is saved', () => {
  const { result, rerender } = renderHook(({ saved }) => useDraftFields(saved), {
    initialProps: { saved: { name: 'a', summary: 'x' } },
  });
  act(() => result.current[1]({ name: 'b', summary: 'draft' }));
  rerender({ saved: { name: 'b', summary: 'x' } });
  expect(result.current[0]).toEqual({ name: 'b', summary: 'draft' });
  rerender({ saved: { name: 'c', summary: 'x' } });
  expect(result.current[0]).toEqual({ name: 'c', summary: 'draft' });
});

test('useDraftFields drops a field that the saved value no longer has', () => {
  const { result, rerender } = renderHook(({ saved }) => useDraftFields<any>(saved), {
    initialProps: { saved: { enabled: false, webhook: '' } as any },
  });
  rerender({ saved: { enabled: false } });
  expect(result.current[0].webhook).toBeUndefined();
});

test('unsaved changes are forgotten once saved or unmounted', () => {
  const { rerender, unmount } = renderHook(({ dirty }) => useUnsavedChanges(dirty), {
    initialProps: { dirty: true },
  });
  expect(hasUnsavedChanges()).toBe(true);
  rerender({ dirty: false });
  expect(hasUnsavedChanges()).toBe(false);
  rerender({ dirty: true });
  unmount();
  expect(hasUnsavedChanges()).toBe(false);
});

describe('settings that save themselves', () => {
  const setFieldInConfigState = jest.fn();
  const wrapper = ({ children }: { children: ReactNode }) => (
    <ServerStatusContext.Provider value={{ setFieldInConfigState } as any}>
      {children}
    </ServerStatusContext.Provider>
  );
  beforeEach(() => jest.clearAllMocks());

  test('a failed list edit goes back to the last list the server accepted', async () => {
    const answers: ((ok: boolean) => void)[] = [];
    post.mockImplementation(
      ({ onSuccess, onError }) =>
        new Promise(resolve => {
          answers.push(ok => {
            if (ok) onSuccess('');
            else onError('no');
            resolve();
          });
        }),
    );
    const { result } = renderHook(
      () => useListSetting({ apiPath: '/tags', fieldName: 'tags', values: ['one'] }),
      { wrapper },
    );
    act(() => result.current.handleCreateString('two'));
    await waitFor(() => expect(answers).toHaveLength(1));
    act(() => result.current.handleCreateString('three'));
    await act(async () => answers[0](true));
    await waitFor(() => expect(answers).toHaveLength(2));
    await act(async () => answers[1](false));
    expect(result.current.values).toEqual(['one', 'two']);
    expect(setFieldInConfigState).toHaveBeenLastCalledWith(
      expect.objectContaining({ value: ['one', 'two'] }),
    );
  });

  test.each([true, false])('a switch reports a change only when it was saved: %s', async ok => {
    post.mockImplementation(async ({ onSuccess, onError }) => (ok ? onSuccess('') : onError('no')));
    const onChange = jest.fn();
    render(<ToggleSwitch fieldName="x" apiPath="/x" useSubmit onChange={onChange} />, { wrapper });
    await act(async () => {
      fireEvent.click(screen.getByRole('switch'));
    });
    expect(onChange).toHaveBeenCalledTimes(ok ? 1 : 0);
  });
});

test('pressing Enter twice creates one token', async () => {
  const onCreate = jest.fn(() => new Promise<string>(() => {}));
  render(<TokenDialog open onClose={() => {}} onCreate={onCreate} />);
  const name = document.getElementById('token-name') as HTMLInputElement;
  fireEvent.change(name, { target: { value: 'bot' } });
  fireEvent.click(screen.getAllByRole('checkbox')[0]);
  await act(async () => {
    fireEvent.submit(name.form);
  });
  await act(async () => {
    fireEvent.submit(name.form);
  });
  expect(onCreate).toHaveBeenCalledTimes(1);
});
