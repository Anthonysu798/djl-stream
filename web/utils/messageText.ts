// The words of a chat message, which arrives as HTML. An emoji is an image, so
// its name stands in for it. Parsing does not load or run anything.
export const messageText = (html?: string): string => {
  if (!html) return '';
  const { body } = new DOMParser().parseFromString(html, 'text/html');
  body.querySelectorAll('img').forEach(image => image.replaceWith(image.alt));
  return body.textContent.trim();
};
