import { FC, Fragment } from 'react';
import { LinkifyIt } from 'linkify-it';

const finder = new LinkifyIt({ fuzzyLink: true, fuzzyEmail: true });
const SAFE = /^(https?:|mailto:)/i;

export type LinkedTextProps = { children: string };

// Plain text with the web and email addresses in it turned into links.
export const LinkedText: FC<LinkedTextProps> = ({ children: text }) => {
  const matches = (finder.match(text || '') ?? []).filter(({ url }) => SAFE.test(url));
  let end = 0;
  return (
    <>
      {matches.map(match => {
        const before = text.slice(end, match.index);
        end = match.lastIndex;
        return (
          <Fragment key={match.index}>
            {before}
            <a href={match.url}>{match.text}</a>
          </Fragment>
        );
      })}
      {(text || '').slice(end)}
    </>
  );
};
