export type Story = {
  id: number;
  title: string;
  url?: string;
  score: number;
  descendants: number;
  by: string;
  time: number;
  type: string;
  velocity: number;
  heat: number;
  controversy: number;
  tags?: string[];
  cluster_size?: number;
  percentile?: number;
};

// Layout contract (ticket 02): layouts are views over shared App state —
// section, cursor, rows — never owners of it. App renders the active layout's
// component with these props; a layout reflects `cursor` visually
// (scroll-into-view) and reports `onVisibleIndex` so page prefetch / infinite
// scroll keeps working.
export type LayoutHandle = { focus: () => void };

export type LayoutProps = {
  rows: Story[];
  cursor: number;
  onCursor: (index: number) => void;
  onOpen: (story: Story) => void;
  isNew: (id: number) => boolean;
  onVisibleIndex?: (index: number) => void;
  onReady?: (handle: LayoutHandle) => void;
  // Section key (top/new/ask/…) so rail selectors can scope themselves.
  sectionKey: string;
  // Opens the feature-request modal (rail action button).
  onRequestFeature?: () => void;
  // Column sorting: optional — layouts without a header row simply receive the
  // already-sorted rows and ignore these.
  sort?: import("./sort").SortState;
  onSort?: (key: import("./sort").SortKey) => void;
  onSortReset?: () => void;
};
