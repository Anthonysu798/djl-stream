import { FC, useEffect, useLayoutEffect, useRef } from 'react';
import Link from 'next/link';
import { ArrowDown01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { intlLocale } from '../../../utils/format';
import { useSelectedLanguage } from '../../../utils/i18n';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { Button } from '../Button/Button';
import { ChannelLink } from '../links';
import { usePlatformInfo } from '../session';
import { ContentsList } from './ContentsList';
import { LEGAL_DOCUMENTS } from './legal';
import { LegalDocument, LegalNames, LegalWords } from './legal/types';
import { useCurrentSection } from './useCurrentSection';
import { useFrench } from './useFrench';
import { useOperator } from './useOperator';
import styles from './LegalPage.module.scss';

const { Account, Info } = Localization.Platform;

const ENGLISH: LegalWords = {
  operator: 'the operator of this site',
  contact: (
    <>
      the operator of this site through the links on{' '}
      <ChannelLink handle="main">the site’s own channel</ChannelLink>
    </>
  ),
  law: law => law || 'the law of the place where the operator of this site is based',
};

const useNames = (words: LegalWords): LegalNames => {
  const site = usePlatformInfo()?.name || 'DJL Stream';
  const { name, address, contact, law, link, privacyPerson, privacyContact, privacyLink } =
    useOperator();
  return {
    site,
    operator: name || words.operator,
    contact: link ? <a href={link}>{contact}</a> : words.contact,
    privacyContact: privacyLink ? <a href={privacyLink}>{privacyContact}</a> : words.contact,
    privacyPerson,
    law: words.law(law),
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

// There is nothing to lay out while the pages are exported, and React says so.
const useIsomorphicLayoutEffect = typeof window === 'undefined' ? useEffect : useLayoutEffect;

// The French text is longer than the English one that it replaces. Whoever followed
// a link to a section, and is still there, stays there.
const useStayAtSection = (text: string, current?: string) => {
  const reading = useRef<string>(undefined);
  const before = useRef(text);
  useEffect(() => {
    reading.current = current;
  }, [current]);
  useIsomorphicLayoutEffect(() => {
    if (before.current === text) return;
    before.current = text;
    const linked = window.location.hash.slice(1);
    if (linked && (reading.current ?? linked) === linked) {
      document.getElementById(linked)?.scrollIntoView();
    }
  }, [text]);
};

export type LegalPageProps = {
  // In English.
  document: LegalDocument;
  // The translated title.
  title: string;
};

// One of the legal documents, with the others at its side. It is in French while
// the site is, and in English with any other language.
export const LegalPage: FC<LegalPageProps> = ({ document: english, title }) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const { french, hasFailed } = useFrench();
  const shown = french ? french.DOCUMENTS[english.slug] : english;
  const textLang = french ? 'fr' : 'en';
  const names = useNames(french ? french.words : ENGLISH);
  const date = useDate(shown.effective);
  const current = useCurrentSection(shown.sections.map(({ id }) => id));
  const smallContents = useRef<HTMLDetailsElement>(null);
  useStayAtSection(textLang, current);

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
          {/* Always there, so that screen readers read out what comes into it. */}
          <div role="status">
            {hasFailed && (
              <div className={styles.note}>
                {t(Account.languageFailed)}{' '}
                <Button variant="primary" size="small" onClick={() => window.location.reload()}>
                  {t(Account.tryAgain)}
                </Button>
              </div>
            )}
          </div>
          {lang !== 'en' && !hasFailed && (
            <p role="note" className={styles.note}>
              {t(Info.legalLanguages)}
            </p>
          )}

          <details ref={smallContents} className={styles.smallContents}>
            <summary>
              {t(Info.onThisPage)}
              <Icon icon={ArrowDown01Icon} size={18} />
            </summary>
            <div lang={textLang} dir="ltr">
              <ContentsList
                label={t(Info.onThisPage)}
                sections={shown.sections}
                current={current}
                onChoose={() => smallContents.current?.removeAttribute('open')}
              />
            </div>
          </details>

          <div lang={textLang} dir="ltr" className={styles.text}>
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

        <aside className={styles.contents} aria-labelledby="on-this-page">
          <h2 id="on-this-page">{t(Info.onThisPage)}</h2>
          <div lang={textLang} dir="ltr">
            <ContentsList label={t(Info.onThisPage)} sections={shown.sections} current={current} />
          </div>
        </aside>
      </div>
    </div>
  );
};
