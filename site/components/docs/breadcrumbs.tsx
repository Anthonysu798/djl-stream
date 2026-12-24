import Link from 'next/link';
import { BreadcrumbJsonLd, type Crumb } from '@/components/seo/json-ld';

// The path to the page, for readers and for search engines.
export const Breadcrumbs = ({ items }: { items: Crumb[] }) => (
  <nav aria-label="Breadcrumbs">
    <ol className="-my-2.5 flex flex-wrap items-center gap-x-2 text-sm text-text-3">
      {items.map(({ name, path }, i) => (
        <li key={path} className="flex items-center gap-x-2">
          {i > 0 && <span aria-hidden="true">/</span>}
          {i < items.length - 1 ? (
            <Link
              href={path}
              className="inline-flex min-h-11 items-center transition-colors duration-150 hover:text-text"
            >
              {name}
            </Link>
          ) : (
            <span aria-current="page" className="text-text-2">
              {name}
            </span>
          )}
        </li>
      ))}
    </ol>
    <BreadcrumbJsonLd items={items} />
  </nav>
);
