import { act, renderHook, waitFor } from '@testing-library/react';
import { Loaded, usePages } from '../components/admin/platform/usePages';

test('the last row of the last page goes at once, and the page before it comes', async () => {
  let total = 3;
  let answerFirstPage: (answer: Loaded<string>) => void;
  const ask = jest.fn(({ offset }: { offset: number }) =>
    offset === 0 && total === 2
      ? new Promise<Loaded<string>>(resolve => {
          answerFirstPage = resolve;
        })
      : Promise.resolve({ total, rows: offset < total ? [`row ${offset}`] : [] }),
  );
  const { result } = renderHook(() => usePages(ask, 2));
  await waitFor(() => expect(result.current.rows).toEqual(['row 0']));
  act(() => result.current.pagination.onChange(2));
  await waitFor(() => expect(result.current.rows).toEqual(['row 2']));

  total = 2;
  await act(() => result.current.load());
  await waitFor(() => expect(result.current.pagination.current).toBe(1));
  expect(result.current.rows).toEqual([]);
  expect(result.current.isLoading).toBe(true);

  await act(async () => answerFirstPage({ total, rows: ['row 0'] }));
  expect(result.current.rows).toEqual(['row 0']);
  expect(result.current.isLoading).toBe(false);
});
