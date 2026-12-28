// Has the browser save a text as a file.
export const saveFile = (name: string, type: string, text: string) => {
  const address = URL.createObjectURL(new Blob([text], { type }));
  const link = document.createElement('a');
  link.href = address;
  link.download = name;
  link.click();
  // Not at once, because some browsers only read it after the click.
  setTimeout(() => URL.revokeObjectURL(address), 10_000);
};
