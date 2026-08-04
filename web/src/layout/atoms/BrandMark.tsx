// H N over T on an 11x11 pixel grid — the letters sit in an inverted triangle.
// Same geometry as the favicon and the OG image mark; drawn as rects rather
// than glyphs so it stays crisp at the 1.25em the topbar renders it at.
const RECTS: [number, number, number, number][] = [
  [0, 0, 1, 5],
  [4, 0, 1, 5],
  [1, 2, 3, 1],
  [6, 0, 1, 5],
  [10, 0, 1, 5],
  [7, 1, 1, 1],
  [8, 2, 1, 1],
  [9, 3, 1, 1],
  [3, 6, 5, 1],
  [5, 7, 1, 4],
];

export function BrandMark() {
  return (
    <svg class="brand-glyph" viewBox="0 0 11 11" fill="currentColor" aria-hidden="true">
      {RECTS.map(([x, y, w, h]) => (
        <rect x={x} y={y} width={w} height={h} />
      ))}
    </svg>
  );
}
