// ROW_H is the desktop row height: single line, ellipsized title. Density
// comes from structure (ruled grid, aligned columns), not from wrapping.
export const ROW_H = 22;

// Mobile rows are taller but not by much: 36px holds a 2-line title clamp
// (12px font x 1.25 line-height = 30px of text + 3px vertical breathing room
// per side). Half the old 70px three-line treatment, still readable.
export const MOBILE_ROW_H = 36;

// Below this width titles clamp at two lines and the low-value columns
// (vel, age, domain) drop out so the title takes the width.
export const MOBILE_QUERY = "(max-width: 700px)";

export const CLASSIC_GRID_COLUMNS = ["#", "title", "pts", "vel", "cmt", "age", "domain"] as const;
export type ClassicGridColumn = (typeof CLASSIC_GRID_COLUMNS)[number];
