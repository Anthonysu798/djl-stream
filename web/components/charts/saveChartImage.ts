// Rasterizes a chart's SVG. Theme variables do not resolve inside a detached
// image, so the computed paint is written onto a copy first.
const PAINT = ['fill', 'stroke', 'stop-color', 'font-family', 'font-size', 'color'];

export const saveChartImage = (container: HTMLElement | null, name: string) => {
  const svg = container?.querySelector<SVGSVGElement>('svg.recharts-surface');
  if (!svg) return;

  const copy = svg.cloneNode(true) as SVGSVGElement;
  const originals = [svg, ...svg.querySelectorAll<SVGElement>('*')];
  const copies = [copy, ...copy.querySelectorAll<SVGElement>('*')];
  originals.forEach((node, index) => {
    const computed = getComputedStyle(node);
    PAINT.forEach(prop => copies[index].style.setProperty(prop, computed.getPropertyValue(prop)));
  });

  const { width, height } = svg.getBoundingClientRect();
  copy.setAttribute('xmlns', 'http://www.w3.org/2000/svg');
  copy.setAttribute('width', `${width}`);
  copy.setAttribute('height', `${height}`);

  const image = new Image();
  image.onload = () => {
    const pad = 24;
    const canvas = document.createElement('canvas');
    canvas.width = (width + pad * 2) * 2;
    canvas.height = (height + pad * 2) * 2;
    const context = canvas.getContext('2d');
    if (!context) return;
    context.scale(2, 2);
    context.fillStyle = getComputedStyle(document.body).backgroundColor;
    context.fillRect(0, 0, width + pad * 2, height + pad * 2);
    context.drawImage(image, pad, pad, width, height);
    const link = document.createElement('a');
    link.download = `${name}.png`;
    link.href = canvas.toDataURL('image/png');
    link.click();
  };
  const source = new XMLSerializer().serializeToString(copy);
  image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(source)}`;
};
