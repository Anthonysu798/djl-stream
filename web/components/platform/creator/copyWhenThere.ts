import { writeClipboard } from '../../arc/lib/use-copy-feedback';

// Copies a text that still has to be fetched. Safari only lets a click write to
// the clipboard right away, but takes a promise for what will be written.
export const copyWhenThere = async (text: Promise<string>): Promise<void> => {
  if (typeof ClipboardItem !== 'undefined' && navigator.clipboard?.write) {
    try {
      const blob = text.then(value => new Blob([value], { type: 'text/plain' }));
      await navigator.clipboard.write([new ClipboardItem({ 'text/plain': blob })]);
      return;
    } catch {
      // Refused, or the text could not be had. The latter throws again below.
    }
  }
  await writeClipboard(await text);
};
