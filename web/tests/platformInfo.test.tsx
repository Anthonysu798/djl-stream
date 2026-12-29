import '@testing-library/jest-dom';
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { Provider, createStore } from 'jotai';
import { ReactElement } from 'react';
import { TextEncoder } from 'util';
import { hydrateRoot, type Root } from 'react-dom/client';
import { HelpHome } from '../components/platform/info/HelpHome';
import { HelpArticlePage } from '../components/platform/info/HelpArticlePage';
import {
  HELP_ARTICLES,
  TOP_ARTICLES,
  articleBySlug,
  textsOf,
} from '../components/platform/info/articles';
import { LEGAL_DOCUMENTS, legalBySlug } from '../components/platform/info/legal';
import * as french from '../components/platform/info/legal/fr';
import { lawInFrench } from '../components/platform/info/legal/fr/names';
import { LegalIndex } from '../components/platform/info/LegalIndex';
import { LegalPage } from '../components/platform/info/LegalPage';
import { searchArticles } from '../components/platform/info/searchArticles';
import { LegalDocument } from '../components/platform/info/legal/types';
import { contactLink } from '../components/platform/info/useOperator';
import { platformInfoAtom } from '../components/platform/session';
import translation from '../i18n/en/translation.json';
import { PlatformOperator } from '../interfaces/platform';
import { showLanguage } from '../utils/i18n';

// The renderer of the server wants what Node has and the test environment does not.
Object.assign(global, { TextEncoder });
const { renderToString } = jest.requireActual('react-dom/server');

const mockRouter = {
  query: {} as Record<string, string>,
  isReady: true,
  asPath: '/',
  replace: jest.fn(),
};
jest.mock('next/router', () => ({ useRouter: () => mockRouter }));

const english = (key: string) => {
  const [, area, name] = key.split('.');
  return translation.Platform[area as 'Info']?.[name as 'refusedTitle'] ?? key;
};

const NOBODY: PlatformOperator = {
  name: '',
  address: '',
  contact: '',
  law: '',
  privacyPerson: '',
  privacyContact: '',
};

const show = (element: ReactElement, operator = NOBODY) => {
  const store = createStore();
  store.set(platformInfoAtom, {
    name: 'Tom & Jerry TV',
    signupsOpen: true,
    emailEnabled: true,
    streaming: 0,
    watching: 0,
    operator,
  });
  return render(<Provider store={store}>{element}</Provider>);
};

afterEach(() => {
  cleanup();
  mockRouter.query = {};
  mockRouter.replace.mockClear();
});

describe('the help', () => {
  test('only links to articles that exist', () => {
    const known = new Set(HELP_ARTICLES.map(({ slug }) => slug));
    expect(known.size).toBe(HELP_ARTICLES.length);
    const linked = [...TOP_ARTICLES, ...HELP_ARTICLES.flatMap(({ related }) => related)];
    expect(linked.filter(slug => !known.has(slug))).toEqual([]);
    expect(HELP_ARTICLES.filter(({ slug, related }) => related.includes(slug))).toEqual([]);
  });

  test('finds articles by all words, in any case and without accents', () => {
    expect(searchArticles('ÓBS key', english)[0].article.slug).toBe('go-live');
    expect(searchArticles('  ', english)).toEqual([]);
    expect(searchArticles('obs giraffe', english)).toEqual([]);
  });

  test('forgives the ending of a word when nothing has it', () => {
    expect(searchArticles('banned', english)[0].article.slug).toBe('moderators');
    expect(searchArticles('deleting accounts', english)[0].article.slug).toBe('delete-account');
  });

  test('puts articles with the word in the title first and shows where it is', () => {
    const found = searchArticles('password', english);
    expect(found[0].article.slug).toBe('change-password');
    expect(found.length).toBeGreaterThan(2);
    found.slice(1).forEach(({ excerpt }) => expect(excerpt.toLowerCase()).toContain('password'));
  });

  test('replaces the topics with results while somebody searches', async () => {
    show(<HelpHome />);
    expect(screen.getByRole('heading', { name: 'Streaming' })).toBeInTheDocument();
    const search = screen.getByRole('searchbox', { name: 'Search the help' });

    fireEvent.change(search, { target: { value: 'streak' } });
    expect(await screen.findByRole('status')).toHaveTextContent('1 answer');
    expect(screen.getByRole('link', { name: /levels and streaks/ })).toHaveAttribute(
      'href',
      expect.stringMatching(/^\/help\/levels\/?$/),
    );
    expect(screen.queryByRole('heading', { name: 'Streaming' })).not.toBeInTheDocument();

    fireEvent.change(search, { target: { value: 'giraffe' } });
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('No answer has'));
  });

  test('takes over the search of the address, for the way back from an article', async () => {
    mockRouter.query = { find: 'suspended' };
    show(<HelpHome />);
    expect(screen.getByRole('searchbox')).toHaveValue('suspended');
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: '' } });
    expect(await screen.findByRole('heading', { name: 'Streaming' })).toBeInTheDocument();
    await waitFor(() => expect(mockRouter.replace).toHaveBeenCalled(), { timeout: 2000 });
  });

  test('shows every text of an article and who runs the site', () => {
    HELP_ARTICLES.forEach(article => {
      const { container, unmount } = show(<HelpArticlePage article={article} />);
      textsOf(article).forEach(key => expect(container).toHaveTextContent(english(key)));
      expect(container).toHaveTextContent('The people who run Tom & Jerry TV can help.');
      unmount();
    });
  });

  test('numbers the steps of going live', () => {
    show(<HelpArticlePage article={articleBySlug('go-live')} />);
    const steps = within(screen.getByRole('article')).getByRole('list');
    expect(steps.tagName).toBe('OL');
    expect(within(steps).getAllByRole('listitem')).toHaveLength(3);
  });
});

describe('the legal pages', () => {
  const page = (slug: string) => {
    const { document, title } = legalBySlug(slug);
    return <LegalPage document={document} title={english(title)} />;
  };

  test('have an address for every section, and links between them work', () => {
    const addresses = new Set(
      LEGAL_DOCUMENTS.flatMap(({ document: { slug, sections } }) => [
        `/legal/${slug}`,
        ...sections.map(({ id }) => `/legal/${slug}#${id}`),
      ]),
    );
    HELP_ARTICLES.forEach(({ slug }) => addresses.add(`/help/${slug}`));
    ['/browse', '/main/', '/legal/copyright-notice'].forEach(address => addresses.add(address));

    LEGAL_DOCUMENTS.forEach(({ document: { slug, sections } }) => {
      expect(new Set(sections.map(({ id }) => id)).size).toBe(sections.length);
      // The frame of the site has this id for its skip link.
      expect(sections.map(({ id }) => id)).not.toContain('content');
      const { container, unmount } = show(page(slug));
      const links = [...container.querySelectorAll('a[href^="/"]')].map(link =>
        link.getAttribute('href').replace(/(.)\/(?=#|$)/, '$1'),
      );
      links
        .filter(link => link !== '/main')
        .forEach(link => expect([link, addresses.has(link)]).toEqual([link, true]));
      sections.forEach(({ id }) => {
        expect(container.querySelector(`section[id="${id}"] h2`)).not.toBeNull();
        expect(container.querySelectorAll(`a[href="#${id}"]`).length).toBeGreaterThan(1);
      });
      unmount();
    });
  });

  test('name the site, and the operator as long as nobody filled that in', () => {
    show(page('terms'));
    expect(screen.getByRole('article')).toHaveTextContent(
      'Tom & Jerry TV is a website for live video. It is run by the operator of this site',
    );
    expect(screen.getByText(/In effect since December 28, 2026/)).toBeInTheDocument();
    expect(screen.queryByRole('note')).not.toBeInTheDocument();
  });

  test('say in other languages which versions there are, and stay in English', async () => {
    await showLanguage('de');
    show(page('privacy'));
    expect(screen.getByRole('note')).toHaveTextContent('auf Englisch und Französisch');
    const text = screen.getByRole('heading', { name: /When you chat/ }).closest('[lang]');
    expect(text).toHaveAttribute('lang', 'en');
    expect(text).toHaveAttribute('dir', 'ltr');
    cleanup();
    await showLanguage('en');
  });

  test('ask for the same age everywhere', () => {
    show(page('terms'));
    expect(screen.getByRole('article')).toHaveTextContent('at least 14 years old');
    cleanup();
    show(page('privacy'));
    expect(screen.getByRole('article')).toHaveTextContent('not for children under 14');
    expect(english('Platform.Account.acceptTerms')).toContain('14');
  });
});

describe('the legal pages in French', () => {
  const page = (slug: string) => (
    <LegalPage document={legalBySlug(slug).document} title={legalBySlug(slug).title} />
  );

  afterEach(async () => {
    cleanup();
    await act(() => showLanguage('en'));
  });

  // Has to be the first one here, as the French texts are only fetched once.
  test('take over the exported English page together with the language', async () => {
    const app = <Provider store={createStore()}>{page('terms')}</Provider>;
    const container = document.createElement('div');
    document.body.append(container);
    // The renderer finds a window here, and warns about effects that need one.
    const log = jest.spyOn(console, 'error').mockImplementation(() => undefined);
    container.innerHTML = renderToString(app);
    log.mockRestore();
    expect(container).toHaveTextContent('at least 14 years old');

    window.localStorage.setItem('djl-language', 'fr');
    const problems: unknown[] = [];
    let root: Root;
    await act(async () => {
      root = hydrateRoot(container, app, { onRecoverableError: error => problems.push(error) });
      await Promise.resolve();
    });
    // The language arrives, and the text changes at once with it.
    await act(async () => {
      await showLanguage('fr');
    });
    expect(container).toHaveTextContent('au moins 14 ans');
    expect(container).not.toHaveTextContent('years old');
    expect(problems).toEqual([]);

    act(() => root.unmount());
    container.remove();
    window.localStorage.clear();
  });

  test('have the sections and the dates of the English ones', () => {
    const shape = ({ slug, effective, sections }: LegalDocument) => ({
      slug,
      effective,
      sections: sections.map(({ id }) => id),
    });
    expect(Object.values(french.DOCUMENTS).map(shape)).toEqual(
      LEGAL_DOCUMENTS.map(({ document }) => shape(document)),
    );
  });

  test('have the same links, lists and tables', async () => {
    const parts = (container: HTMLElement) =>
      [...container.querySelectorAll('article section')].map(section => [
        section.id,
        section.querySelectorAll('p').length,
        section.querySelectorAll('li').length,
        section.querySelectorAll('tr').length,
        [...section.querySelectorAll('a[href^="/"]')].map(link => link.getAttribute('href')).sort(),
      ]);
    const all = LEGAL_DOCUMENTS.map(({ document: { slug } }) => slug);
    const inEnglish = all.map(slug => {
      const { container, unmount } = show(page(slug));
      const found = parts(container);
      unmount();
      return found;
    });
    await showLanguage('fr');
    for (let i = 0; i < all.length; i += 1) {
      const { container, unmount } = show(page(all[i]));
      // eslint-disable-next-line no-await-in-loop
      await waitFor(() => expect(container.querySelector('article [lang="fr"]')).not.toBeNull());
      expect(parts(container)).toEqual(inEnglish[i]);
      unmount();
    }
  });

  test('replace the English text, with a note in French', async () => {
    show(page('terms'));
    expect(screen.getByRole('article')).toHaveTextContent('at least 14 years old');
    await act(async () => {
      await showLanguage('fr');
    });
    const article = screen.getByRole('article');
    await waitFor(() => expect(article).toHaveTextContent('au moins 14 ans'));
    expect(screen.getByRole('note')).toHaveTextContent('la plus favorable');
    expect(article).toHaveTextContent('Il est exploité par l’exploitant de ce site');
    expect(article).not.toHaveTextContent('years old');
    expect(screen.getByText(/au moins 14 ans/).closest('[lang]')).toHaveAttribute('lang', 'fr');

    await act(async () => {
      await showLanguage('en');
    });
    expect(screen.getByRole('article')).toHaveTextContent('at least 14 years old');
    expect(screen.queryByRole('note')).not.toBeInTheDocument();
  });

  test('keep whoever followed a link to a section there', async () => {
    const scroll = jest.fn();
    window.HTMLElement.prototype.scrollIntoView = scroll;
    window.history.replaceState(null, '', '/#liability');
    // Everything after this section is further down the page.
    const { sections } = legalBySlug('terms').document;
    const linked = sections.findIndex(({ id }) => id === 'liability');
    const position = jest
      .spyOn(window.HTMLElement.prototype, 'getBoundingClientRect')
      .mockImplementation(function top(this: HTMLElement) {
        return {
          top: sections.findIndex(({ id }) => id === this.id) > linked ? 900 : 0,
        } as DOMRect;
      });
    show(page('terms'));
    expect(scroll).not.toHaveBeenCalled();
    await act(async () => {
      await showLanguage('fr');
    });
    await waitFor(() => expect(scroll).toHaveBeenCalledTimes(1));
    expect(scroll.mock.instances[0]).toHaveAttribute('id', 'liability');
    position.mockRestore();
    window.history.replaceState(null, '', '/');
  });

  test('are described in French in the list of all of them', async () => {
    await showLanguage('fr');
    show(<LegalIndex />);
    expect(await screen.findByText(french.DOCUMENTS.cookies.description)).toBeInTheDocument();
  });

  test('say the law of the operator in French', () => {
    expect(lawInFrench('the laws of Ontario, Canada')).toBe('les lois de l’Ontario (Canada)');
    expect(lawInFrench('the laws of the Province of Quebec')).toBe('les lois du Québec');
    expect(lawInFrench('the law of Canada')).toBe('les lois du Canada');
    expect(lawInFrench('German law')).toContain('«\u00a0German law\u00a0»');
    expect(french.words.law('')).toContain('l’endroit où l’exploitant');
  });
});

describe('who runs the site', () => {
  const operator: PlatformOperator = {
    ...NOBODY,
    name: 'Jerry Media Ltd',
    address: '1 Cheese Road, Toronto',
    contact: 'help@example.com',
    law: 'the laws of Ontario, Canada',
  };
  const terms = <LegalPage document={legalBySlug('terms').document} title="Terms" />;
  const text = () => screen.getByRole('article').textContent;

  test('is in the legal pages and the help once it is filled in', () => {
    const { unmount } = show(terms, operator);
    expect(text()).toContain('It is run by Jerry Media Ltd (');
    expect(text()).toContain('Jerry Media Ltd, 1 Cheese Road, Toronto.');
    expect(text()).toContain('These terms are governed by the laws of Ontario, Canada.');
    expect(text()).not.toContain('operator of this site');
    screen
      .getAllByRole('link', { name: 'help@example.com' })
      .forEach(link => expect(link).toHaveAttribute('href', 'mailto:help@example.com'));
    unmount();

    show(<HelpArticlePage article={articleBySlug('moderators')} />, operator);
    expect(screen.getByRole('link', { name: 'Write to help@example.com' })).toBeInTheDocument();
  });

  test('is told as far as it is known, also before the server has answered', () => {
    const { unmount } = show(terms, { ...operator, contact: '', law: '' });
    expect(text()).toContain('Jerry Media Ltd');
    expect(text()).toContain('governed by the law of the place where');
    expect(screen.getAllByRole('link', { name: /own channel/ }).length).toBeGreaterThan(0);
    unmount();

    show(terms, undefined);
    expect(text()).toContain('It is run by the operator of this site');
    cleanup();
    render(<Provider store={createStore()}>{terms}</Provider>);
    expect(text()).toContain('It is run by the operator of this site');
  });

  test('can name somebody else for personal data, in both languages', () => {
    const privacy = <LegalPage document={legalBySlug('privacy').document} title="Privacy" />;
    const linksTo = (address: string) =>
      document.querySelectorAll(`article a[href="mailto:${address}"]`).length;

    const { unmount } = show(privacy, operator);
    expect(text()).toContain('is whoever leads it: the owner or, in a company, its head. Write to');
    const places = linksTo('help@example.com');
    expect(places).toBeGreaterThan(3);
    unmount();

    const officer = { privacyPerson: 'Privacy officer', privacyContact: 'privacy@example.com' };
    const { unmount: close } = show(privacy, { ...operator, ...officer });
    expect(text()).toContain('In charge of protecting personal data: Privacy officer. Write to');
    expect(text()).not.toContain('whoever leads it');
    expect(linksTo('privacy@example.com')).toBe(places);
    expect(linksTo('help@example.com')).toBe(0);
    close();

    // The other documents keep the general contact.
    show(terms, { ...operator, ...officer });
    expect(linksTo('privacy@example.com')).toBe(0);
    expect(linksTo('help@example.com')).toBeGreaterThan(0);

    const names = {
      site: 'Radio',
      operator: 'Jerry',
      address: '',
      law: '',
      contact: 'GENERAL',
      privacyContact: 'PRIVACY',
      privacyPerson: 'Privacy officer',
    };
    const wordsOf = (from: LegalDocument) => {
      const { container } = render(
        <>
          {from.sections.map(({ id, body }) => (
            <div key={id}>{body(names)}</div>
          ))}
        </>,
      );
      return container.textContent;
    };
    [legalBySlug('privacy').document, french.DOCUMENTS.privacy].forEach(from => {
      const words = wordsOf(from);
      expect(words).not.toContain('GENERAL');
      expect(words.split('PRIVACY')).toHaveLength(places + 1);
      expect(words).toContain('Privacy officer.');
    });
  });

  test('gets a link only for an email address or a secure page', () => {
    // eslint-disable-next-line no-script-url
    const unsafe = ['', 'http://example.com', 'javascript:alert(1)', 'https://', 'a@b.c?bcc=d@e.f'];
    expect(unsafe.map(contactLink)).toEqual(unsafe.map(() => undefined));
    expect(contactLink('help@example.com')).toBe('mailto:help@example.com');
    expect(contactLink('https://example.com/contact')).toBe('https://example.com/contact');

    show(terms, { ...operator, contact: unsafe[2] });
    expect(document.querySelector('[href^="javascript"]')).toBeNull();
    expect(text()).not.toContain('alert');
  });
});
