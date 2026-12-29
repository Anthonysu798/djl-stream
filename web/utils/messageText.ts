// The words of a chat message, which arrives as HTML. An emoji is an image, so
// its name stands in for it. Parsing does not load or run anything.
export const messageText = (html?: string): string => {
  if (!html) return '';
  const { body } = new DOMParser().parseFromString(html, 'text/html');
  body.querySelectorAll('img').forEach(image => image.replaceWith(image.alt));
  return body.textContent.trim();
};

// The same with where each link leads, as its words can be about something else.
export const messageTextWithAddresses = (html: string): string => {
  const { body } = new DOMParser().parseFromString(html, 'text/html');
  body.querySelectorAll('a').forEach(link => {
    const address = link.getAttribute('href') ?? '';
    if (address !== link.textContent) link.append(` (${address})`);
  });
  return messageText(body.innerHTML);
};
