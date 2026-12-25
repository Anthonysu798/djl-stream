import { writeClipboard } from '../components/arc/lib/use-copy-feedback';

// Shares the address of this page: with the share sheet on touch devices, and by
// copying it elsewhere. Answers whether it was copied, which nobody would see.
export const shareLink = async (): Promise<boolean> => {
  const url = window.location.href;
  if (navigator.share && window.matchMedia('(pointer: coarse)').matches) {
    try {
      await navigator.share({ title: document.title, url });
    } catch {
      // The viewer closed the sheet.
    }
    return false;
  }
  try {
    await writeClipboard(url);
    return true;
  } catch {
    return false;
  }
};
