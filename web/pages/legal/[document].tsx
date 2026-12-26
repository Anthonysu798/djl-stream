import { ReactElement } from 'react';
import { GetStaticPaths, GetStaticProps } from 'next';
import { LEGAL_DOCUMENTS, legalBySlug } from '../../components/platform/info/legal';
import { LegalPage } from '../../components/platform/info/LegalPage';
import { PageHead } from '../../components/platform/info/PageHead';
import { PlatformLayout } from '../../components/platform/Shell/PlatformLayout';
import { useTranslation } from '../../utils/useTranslation';

type Props = { slug: string };

export const getStaticPaths: GetStaticPaths = () => ({
  paths: LEGAL_DOCUMENTS.map(({ document }) => ({ params: { document: document.slug } })),
  fallback: false,
});

export const getStaticProps: GetStaticProps<Props> = ({ params }) => ({
  props: { slug: String(params.document) },
});

export default function LegalRoute({ slug }: Props) {
  const { t } = useTranslation();
  const { document, title } = legalBySlug(slug);
  return (
    <>
      <PageHead title={t(title)} description={document.description} />
      <LegalPage document={document} title={t(title)} />
    </>
  );
}

LegalRoute.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
