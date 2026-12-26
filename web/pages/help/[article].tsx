import { ReactElement } from 'react';
import { GetStaticPaths, GetStaticProps } from 'next';
import { HELP_ARTICLES, articleBySlug, leadOf } from '../../components/platform/info/articles';
import { HelpArticlePage } from '../../components/platform/info/HelpArticlePage';
import { PageHead } from '../../components/platform/info/PageHead';
import { PlatformLayout } from '../../components/platform/Shell/PlatformLayout';
import { useTranslation } from '../../utils/useTranslation';

type Props = { slug: string };

export const getStaticPaths: GetStaticPaths = () => ({
  paths: HELP_ARTICLES.map(({ slug }) => ({ params: { article: slug } })),
  fallback: false,
});

export const getStaticProps: GetStaticProps<Props> = ({ params }) => ({
  props: { slug: String(params.article) },
});

export default function HelpArticleRoute({ slug }: Props) {
  const { t } = useTranslation();
  const article = articleBySlug(slug);
  return (
    <>
      <PageHead title={t(article.title)} description={t(leadOf(article))} />
      <HelpArticlePage article={article} />
    </>
  );
}

HelpArticleRoute.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
