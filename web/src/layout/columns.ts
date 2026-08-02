// ROW_H is the desktop row height: two lines, because story titles clamp at
// two lines there (mobile wraps them fully at a fixed 3-line height).
export const ROW_H = 44;

// Mobile rows: fixed 70px = three title lines. HN titles cap at ~80 chars,
// which fits three lines even on a 320px phone — so "title always fully
// visible" holds without variable-height virtualization.
export const MOBILE_ROW_H = 70;

// Below this width titles wrap fully (no clamp) and secondary columns drop out
// so the title takes the width. Decided: "the title is always fully visible"
// (option c — mobile full wrap, desktop 2-line clamp).
export const MOBILE_QUERY = "(max-width: 700px)";

export const CLASSIC_GRID_COLUMNS = ["#", "title", "pts", "vel", "cmt", "age", "domain"] as const;
export type ClassicGridColumn = (typeof CLASSIC_GRID_COLUMNS)[number];
