// Go column labels skip 'I' by convention to avoid ambiguity with '1'.
export const GO_COLUMNS = "ABCDEFGHJKLMN";

export interface GridPoint {
  readonly row: number;
  readonly col: number;
}

export function hoshiPoints(size: number): readonly GridPoint[] {
  switch (size) {
    case 5:
      return [{ row: 2, col: 2 }];
    case 7:
      return [
        { row: 2, col: 2 },
        { row: 2, col: 4 },
        { row: 3, col: 3 },
        { row: 4, col: 2 },
        { row: 4, col: 4 },
      ];
    case 9:
      return [
        { row: 2, col: 2 },
        { row: 2, col: 6 },
        { row: 4, col: 4 },
        { row: 6, col: 2 },
        { row: 6, col: 6 },
      ];
    case 13:
      return [
        { row: 3, col: 3 },
        { row: 3, col: 9 },
        { row: 6, col: 6 },
        { row: 9, col: 3 },
        { row: 9, col: 9 },
      ];
    default:
      return [];
  }
}

export function formatCoordLabel(size: number, point: number): string {
  const row = Math.floor(point / size);
  const col = point % size;
  const colChar = GO_COLUMNS[col] ?? "?";
  const rank = size - row;
  return `${colChar}${String(rank)}`;
}

export function stepGridPoint(
  size: number,
  current: number | null,
  key: string,
): number | null {
  const center = Math.floor(size / 2);
  const base = current ?? center * size + center;
  let row = Math.floor(base / size);
  let col = base % size;

  switch (key) {
    case "ArrowUp":
      row = Math.max(0, row - 1);
      return row * size + col;
    case "ArrowDown":
      row = Math.min(size - 1, row + 1);
      return row * size + col;
    case "ArrowLeft":
      col = Math.max(0, col - 1);
      return row * size + col;
    case "ArrowRight":
      col = Math.min(size - 1, col + 1);
      return row * size + col;
    default:
      return null;
  }
}
