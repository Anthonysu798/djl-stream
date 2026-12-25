import { FC, ReactNode, useEffect, useRef } from 'react';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { errorKey } from '../../errors';
import { LoadFailed, Notice } from '../Notice/Notice';
import { StreamGrid, StreamGridSkeleton } from '../StreamCard/StreamGrid';
import { useChannelPages } from '../useChannelPages';
import styles from './ChannelPages.module.scss';

export type ChannelPagesProps = {
  pages: ReturnType<typeof useChannelPages>;
  // What stands here when no channel matches.
  empty: { title: string; text: string; action: ReactNode };
  hideCategory?: boolean;
  // How many channels there will be, where that is known before they are.
  expected?: number;
};

const MOST_BLANKS = 12;

// A list of live channels with the button for more of them. A button and not
// endless scrolling, because the footer has to stay within reach.
export const ChannelPages: FC<ChannelPagesProps> = ({
  pages,
  empty,
  hideCategory,
  expected = MOST_BLANKS,
}) => {
  const { t } = useTranslation();
  const { channels, error, retry, hasMore, loadMore, loadingMore } = pages;
  const list = useRef<HTMLDivElement>(null);
  const more = useRef<HTMLDivElement>(null);
  const firstNew = useRef<number | null>(null);

  // The keyboard goes on at the first of the new channels. The button is behind
  // all of them by then, or gone.
  useEffect(() => {
    const { activeElement, body } = document;
    if (firstNew.current === null || !(channels?.length > firstNew.current)) return;
    if (activeElement === body || more.current?.contains(activeElement)) {
      const links = list.current?.querySelectorAll<HTMLElement>('li > a');
      links?.[firstNew.current]?.focus({ preventScroll: true });
    }
    firstNew.current = null;
  }, [channels]);

  if (!channels) {
    return error ? (
      <LoadFailed error={error} retry={retry} />
    ) : (
      <StreamGridSkeleton count={Math.min(expected, MOST_BLANKS)} />
    );
  }
  if (channels.length === 0) {
    return (
      <Notice title={empty.title} actions={empty.action}>
        {empty.text}
      </Notice>
    );
  }
  return (
    <>
      <div ref={list}>
        <StreamGrid channels={channels} hideCategory={hideCategory} />
      </div>
      {hasMore && (
        <div ref={more} className={styles.more}>
          {error && <p role="alert">{t(errorKey(error))}</p>}
          <Button
            onClick={() => {
              firstNew.current = channels.length;
              loadMore();
            }}
            busy={loadingMore}
          >
            {t(Localization.Platform.Discover.loadMore)}
          </Button>
        </div>
      )}
    </>
  );
};
