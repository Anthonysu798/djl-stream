import { useCallback, useEffect, useRef } from 'react';
import { useRouter } from 'next/router';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { hasUnsavedChanges } from '../../../utils/unsavedChanges';
import { confirmAction } from '../data/confirmAction';

const { Shell } = Localization.Admin;

const pageOf = ({ pathname, search }: { pathname: string; search: string }) =>
  pathname.replace(/\/$/, '') + search;

// Asks before unsaved settings are lost to a link, the back button or a closed
// tab. Returns a function that does the same for navigation done in code.
export const useLeaveGuard = () => {
  const { t } = useTranslation();
  const router = useRouter();
  const question = useRef<ReturnType<typeof confirmAction>>(undefined);

  const guard = useCallback(
    (leave: () => void) => {
      if (!hasUnsavedChanges()) {
        leave();
        return;
      }
      // Pressing back twice asks once.
      question.current?.destroy();
      question.current = confirmAction({
        title: t(Shell.leaveTitle),
        content: t(Shell.leaveBody),
        okText: t(Shell.leave),
        cancelText: t(Shell.stay),
        danger: true,
        onOk: leave,
      });
    },
    [t],
  );

  // The listeners stay in place while the translations and the route change.
  const latest = useRef({ guard, router });
  useEffect(() => {
    latest.current = { guard, router };
  });

  useEffect(() => {
    const onUnload = (event: BeforeUnloadEvent) => {
      if (hasUnsavedChanges()) event.preventDefault();
    };

    let isLeaving = false;
    const onClick = (event: MouseEvent) => {
      if (isLeaving || !hasUnsavedChanges() || event.button !== 0) return;
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      const link = (event.target as Element).closest?.<HTMLAnchorElement>('a[href]');
      if (!link || (link.target && link.target !== '_self')) return;
      if (link.origin !== window.location.origin || pageOf(link) === pageOf(window.location))
        return;
      event.preventDefault();
      event.stopPropagation();
      // Clicked again rather than followed, so the link's own handlers run.
      latest.current.guard(() => {
        isLeaving = true;
        link.click();
        isLeaving = false;
      });
    };

    window.addEventListener('beforeunload', onUnload);
    window.addEventListener('click', onClick, true);
    return () => {
      window.removeEventListener('beforeunload', onUnload);
      window.removeEventListener('click', onClick, true);
    };
  }, []);

  useEffect(() => {
    // Absent where there is no router, as in Storybook.
    router?.beforePopState?.(({ as }) => {
      if (!hasUnsavedChanges() || as === router.asPath) return true;
      // The address has already changed. Put it back while asking, in the shape
      // the router keeps. Its own push would overwrite the entry gone back to.
      const { asPath } = router;
      window.history.pushState({ url: asPath, as: asPath, options: {}, __N: true }, '', asPath);
      latest.current.guard(() => latest.current.router.push(as));
      return false;
    });
    return () => router?.beforePopState?.(() => true);
  }, [router?.asPath]);

  return guard;
};
