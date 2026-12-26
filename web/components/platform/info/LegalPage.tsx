import { FC, useRef } from 'react';
import Link from 'next/link';
import { ArrowDown01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { intlLocale } from '../../../utils/format';
import { useSelectedLanguage } from '../../../utils/i18n';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { ChannelLink } from '../links';
import { usePlatformInfo } from '../session';
import { ContentsList } from './ContentsList';
import { LEGAL_DOCUMENTS } from './legal';
import { LegalDocument, LegalNames } from './legal/types';
import { useCurrentSection } from './useCurrentSection';
import { useOperator } from './useOperator';
import styles from './LegalPage.module.scss';

const { Info } = Localization.Platform;

const useNames = (): LegalNames => {
  const site = usePlatformInfo()?.name || 'DJL Stream';
  const { name, address, contact, law, link } = useOperator();
  return {
    site,
    operator: name || 'the operator of this site',
    contact: link ? (
      <a href={link}>{contact}</a>
    ) : (
      <>
        the operator of this site through the links on{' '}
        <ChannelLink handle="main">the site’s own channel</ChannelLink>
      </>
    ),
    law: law || 'the law of the place where the operator of this site is based',
    address,
  };
};

const useDate = (day: string) => {
  const { lang } = useSelectedLanguage();
  // The day is the same everywhere, wherever the reader is.
  return new Intl.DateTimeFormat(intlLocale(lang), { dateStyle: 'long', timeZone: 'UTC' }).format(
    new Date(`${day}T00:00:00Z`),
  );
};

export type LegalPageProps = {
  document: LegalDocument;
  // The translated title.
  title: string;
};

// One of the legal documents, with the others at its side.
export const LegalPage: FC<LegalPageProps> = ({ document: shown, title }) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const names = useNames();
  const date = useDate(shown.effective);
  const current = useCurrentSection(shown.sections.map(({ id }) => id));
  const smallContents = useRef<HTMLDetailsElement>(null);

  return (
    <div className={styles.page}>
      <div className={styles.columns}>
        <nav aria-label={t(Info.legal)} className={styles.documents}>
          <ul>
            {LEGAL_DOCUMENTS.map(({ document: { slug }, title: name }) => (
              <li key={slug}>
                <Link
                  href={`/legal/${slug}`}
                  aria-current={slug === shown.slug ? 'page' : undefined}
                >
                  {t(name)}
                </Link>
              </li>
            ))}
          </ul>
        </nav>

        <article className={styles.document}>
          <h1>{title}</h1>
          <p className={styles.date}>{t(Info.effective, { date })}</p>
          {lang !== 'en' && (
            <p role="note" className={styles.note}>
              {t(Info.onlyEnglish)}
            </p>
          )}

          <details ref={smallContents} className={styles.smallContents}>
            <summary>
              {t(Info.onThisPage)}
              <Icon icon={ArrowDown01Icon} size={18} />
            </summary>
            <div lang="en" dir="ltr">
              <ContentsList
                label={t(Info.onThisPage)}
                sections={shown.sections}
                current={current}
                onChoose={() => smallContents.current?.removeAttribute('open')}
              />
            </div>
          </details>

          <div lang="en" dir="ltr" className={styles.text}>
            {shown.intro(names)}
            {shown.sections.map(({ id, title: heading, body }) => (
              <section key={id} id={id}>
                <h2>
                  {heading}
                  <a href={`#${id}`} aria-label={t(Info.linkToSection, { section: heading })}>
                    #
                  </a>
                </h2>
                {body(names)}
              </section>
            ))}
          </div>
        </article>

        <aside className={styles.contents}>
          <h2>{t(Info.onThisPage)}</h2>
          <div lang="en" dir="ltr">
            <ContentsList label={t(Info.onThisPage)} sections={shown.sections} current={current} />
          </div>
        </aside>
      </div>
    </div>
  );
};
