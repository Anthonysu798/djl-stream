import { FC } from 'react';

export type TextWithLinksProps = {
  // A text with marks like "<terms>terms</terms>".
  text: string;
  // The address for each mark.
  links: Record<string, string>;
};

const MARK = /<(\w+)>(.*?)<\/\1>/g;

// Lets a translator move the links in a sentence. They open beside the form, so
// that nothing typed is lost.
export const TextWithLinks: FC<TextWithLinksProps> = ({ text, links }) => {
  const parts = [];
  let end = 0;
  Array.from(text.matchAll(MARK)).forEach(match => {
    const [whole, name, words] = match;
    parts.push(text.slice(end, match.index));
    parts.push(
      links[name] ? (
        <a key={name} href={links[name]} target="_blank" rel="noopener noreferrer">
          {words}
        </a>
      ) : (
        words
      ),
    );
    end = match.index + whole.length;
  });
  parts.push(text.slice(end));
  return <>{parts}</>;
};
