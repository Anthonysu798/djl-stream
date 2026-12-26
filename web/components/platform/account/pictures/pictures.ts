// The server takes pictures of up to 200 KB. As a data URL one takes a third
// more, and stays below that too.
const MAX_BYTES = 146_000;

// The part of a picture that is kept: its middle, and how far it is zoomed in.
export type Crop = { x: number; y: number; zoom: number };

type Size = { width: number; height: number };

// The rectangle of the picture that a crop shows, with a given shape.
export const cropArea = (picture: Size, aspect: number, { x, y, zoom }: Crop) => {
  const width = Math.min(picture.width, picture.height * aspect) / zoom;
  const height = width / aspect;
  const within = (middle: number, part: number, whole: number) =>
    Math.min(Math.max(middle - part / 2, 0), whole - part);
  return {
    left: within(x, width, picture.width),
    top: within(y, height, picture.height),
    width,
    height,
  };
};

// Keeps the crop from leaving the picture.
export const clampCrop = (picture: Size, aspect: number, crop: Crop): Crop => {
  const area = cropArea(picture, aspect, crop);
  return { x: area.left + area.width / 2, y: area.top + area.height / 2, zoom: crop.zoom };
};

// Opens a file as a picture. Fails for everything the browser can't show.
export const openPicture = async (file: File): Promise<HTMLImageElement> => {
  const picture = new Image();
  picture.src = URL.createObjectURL(file);
  try {
    await picture.decode();
    if (!picture.naturalWidth) throw new Error('the picture has no size');
  } catch (error) {
    URL.revokeObjectURL(picture.src);
    throw error;
  }
  return picture;
};

const draw = (picture: HTMLImageElement, area: ReturnType<typeof cropArea>, size: Size) => {
  const canvas = document.createElement('canvas');
  canvas.width = size.width;
  canvas.height = size.height;
  const context = canvas.getContext('2d');
  context.imageSmoothingQuality = 'high';
  context.drawImage(
    picture,
    area.left,
    area.top,
    area.width,
    area.height,
    0,
    0,
    size.width,
    size.height,
  );
  return canvas;
};

const encode = (canvas: HTMLCanvasElement, type: string, quality: number) =>
  new Promise<Blob | null>(resolve => {
    canvas.toBlob(resolve, type, quality);
  });

const asDataUrl = (blob: Blob) =>
  new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result as string);
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(blob);
  });

// JPEG has no transparency, and would show it black.
const onWhite = (canvas: HTMLCanvasElement) => {
  const context = canvas.getContext('2d');
  context.globalCompositeOperation = 'destination-over';
  context.fillStyle = '#fff';
  context.fillRect(0, 0, canvas.width, canvas.height);
};

// Cuts a picture and makes it small enough to send, as a data URL.
export const cutPicture = async (
  picture: HTMLImageElement,
  crop: Crop,
  target: Size,
): Promise<string> => {
  const natural = { width: picture.naturalWidth, height: picture.naturalHeight };
  const area = cropArea(natural, target.width / target.height, crop);
  // Never larger than the picture itself.
  const scale = Math.min(1, area.width / target.width);

  for (let shrink = scale; ; shrink *= 0.75) {
    const canvas = draw(picture, area, {
      width: Math.max(1, Math.round(target.width * shrink)),
      height: Math.max(1, Math.round(target.height * shrink)),
    });
    const probe = await encode(canvas, 'image/webp', 0.9);
    // Safari answers with a PNG.
    const type = probe?.type === 'image/webp' ? 'image/webp' : 'image/jpeg';
    if (type === 'image/jpeg') onWhite(canvas);
    for (const quality of [0.9, 0.8, 0.65, 0.5]) {
      const blob = await encode(canvas, type, quality);
      if (!blob) throw new Error('the picture could not be encoded');
      if (blob.size <= MAX_BYTES) return asDataUrl(blob);
    }
  }
};
