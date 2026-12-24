import { ArrowRight01Icon, PlusSignIcon } from '@hugeicons/core-free-icons';
import Link from 'next/link';
import { Icon } from '@/components/ui/icon';
import { faq } from '@/lib/faq';
import { site } from '@/lib/site';

export const Faq = () => (
  <section
    id="faq"
    aria-labelledby="faq-title"
    className="shell grid gap-x-16 gap-y-10 py-20 md:py-32 lg:grid-cols-[minmax(0,5fr)_minmax(0,8fr)]"
  >
    <div className="lg:sticky lg:top-28 lg:self-start">
      <h2
        id="faq-title"
        className="max-w-[9em] text-[clamp(1.875rem,1.3rem+2.4vw,3.25rem)] leading-[1.08] tracking-[-0.03em]"
      >
        Questions people ask first
      </h2>
      <p className="mt-4 max-w-sm text-[1.0625rem] text-text-2">
        Something else?{' '}
        <a
          href={`${site.repo}/issues`}
          className="text-text underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:decoration-text"
        >
          Ask in the repository
        </a>
        .
      </p>
    </div>
    <div className="border-t">
      {faq.map(({ question, answer, more }, i) => (
        <details
          key={question}
          name="faq"
          open={i === 0}
          className="group border-b [&::details-content]:opacity-0 [&::details-content]:transition-opacity [&::details-content]:duration-200 open:[&::details-content]:opacity-100"
        >
          <summary className="flex min-h-16 list-none items-center justify-between gap-6 py-4 text-[1.0625rem] font-medium md:text-lg [&::-webkit-details-marker]:hidden">
            <h3 className="font-medium">{question}</h3>
            <span className="grid size-8 shrink-0 place-items-center rounded-full text-text-2 transition-[background-color,color,transform] duration-200 ease-enter group-open:rotate-45 group-hover:bg-wash group-hover:text-text">
              <Icon icon={PlusSignIcon} size={20} />
            </span>
          </summary>
          <div className="max-w-[40rem] pr-4 pb-6 md:pr-14">
            <p className="text-text-2">{answer}</p>
            <Link
              href={more.href}
              className="mt-2 -mb-2 inline-flex items-center gap-1 py-2 font-medium underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:decoration-text"
            >
              {more.label}
              <Icon icon={ArrowRight01Icon} size={16} />
            </Link>
          </div>
        </details>
      ))}
    </div>
  </section>
);
