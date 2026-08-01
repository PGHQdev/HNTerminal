export const ROW_H = 22;

export const CLASSIC_GRID_COLUMNS = ["#", "title", "pts", "vel", "cmt", "age", "domain"] as const;
export type ClassicGridColumn = (typeof CLASSIC_GRID_COLUMNS)[number];
