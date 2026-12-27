export type Approach = 'own' | 'hosted' | 'parts';

export const approaches: Record<Approach, { name: string; note: string }> = {
  own: { name: 'Your own DJL Stream', note: 'One program on your server' },
  hosted: { name: 'A hosted platform', note: 'An account on someone else’s' },
  parts: { name: 'Built from parts', note: 'Media server, player and chat' },
};

export type Cell = { short: string; more: string };
export type Row = { name: string } & Record<Approach, Cell>;

export const groups: { title: string; rows: Row[] }[] = [
  {
    title: 'What you gain',
    rows: [
      {
        name: 'Rules',
        own: {
          short: 'Yours',
          more: 'You decide who may sign up, what may be streamed and who has to go.',
        },
        hosted: { short: 'Theirs', more: 'Their terms decide what stays up.' },
        parts: { short: 'Yours', more: 'The same freedom.' },
      },
      {
        name: 'Data about viewers',
        own: { short: 'On your server', more: 'In a directory you can copy or delete.' },
        hosted: { short: 'On theirs', more: 'You see what the platform shares.' },
        parts: { short: 'Yours to place', more: 'Spread over the parts you picked.' },
      },
      {
        name: 'Recordings',
        own: {
          short: 'On your disk',
          more: 'For your own channel, once you turn them on. Others are not recorded.',
        },
        hosted: { short: 'Often included', more: 'How long they are kept is up to the platform.' },
        parts: { short: 'If you add them', more: 'Many media servers can write files.' },
      },
    ],
  },
  {
    title: 'What it asks of you',
    rows: [
      {
        name: 'Bandwidth',
        own: { short: 'You pay', more: 'Every viewer adds to it. S3-compatible storage can help.' },
        hosted: { short: 'They pay', more: 'Usually no matter how many people come.' },
        parts: { short: 'You pay', more: 'The same, or a delivery network on top.' },
      },
      {
        name: 'Finding an audience',
        own: {
          short: 'Up to you',
          more: 'People come by your links, search engines and the Fediverse, and find the other channels there.',
        },
        hosted: { short: 'Built in', more: 'People already there may find you.' },
        parts: { short: 'Up to you', more: 'The same as running your own.' },
      },
      {
        name: 'When it breaks',
        own: { short: 'You fix it', more: 'The admin says what is wrong and what to do about it.' },
        hosted: { short: 'They fix it', more: 'You can report it and wait.' },
        parts: { short: 'You fix it', more: 'After finding out which part it was.' },
      },
    ],
  },
];
