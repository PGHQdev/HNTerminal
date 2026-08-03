import {
  For,
  Show,
  createEffect,
  createMemo,
  createSignal,
  on,
  onCleanup,
  onMount,
} from "solid-js";
import { createVirtualizer } from "@tanstack/solid-virtual";
import { Age } from "../atoms/Age";
import { CommentCount } from "../atoms/CommentCount";
import { Domain } from "../atoms/Domain";
import { Rank } from "../atoms/Rank";
import { Score } from "../atoms/Score";
import { Velocity } from "../atoms/Velocity";
import { CLASSIC_GRID_COLUMNS, MOBILE_QUERY, MOBILE_ROW_H, ROW_H } from "../columns";
import { defaultDir, type SortKey } from "../sort";
import { domainCategory, fmtAge, fmtVel, hostname, weight } from "../format";
import { TitleCell } from "../molecules/TitleCell";
import { RISING_MIN_COUNT, selectRising } from "../rising";
import { RisingRail } from "./RisingRail";
import type { LayoutProps } from "../types";
import "../classic-grid.css";

const WIDE_QUERY = "(min-width: 1100px)";

export type ClassicGridHandle = { focus: () => void };

export function ClassicGrid(props: LayoutProps) {
  let scrollRef: HTMLDivElement | undefined;
  const [mobile, setMobile] = createSignal(
    typeof window !== "undefined" ? window.matchMedia(MOBILE_QUERY).matches : false,
  );
  // estimateSize must match the CSS row height: 22px desktop, 36px mobile
  // (.grid-cols height in classic-grid.css), or virtual rows overlap.
  const virt = createVirtualizer({
    get count() {
      return props.rows.length;
    },
    getScrollElement: () => scrollRef ?? null,
    estimateSize: () => (mobile() ? MOBILE_ROW_H : ROW_H),
    overscan: 12,
  });

  const [sbw, setSbw] = createSignal(0);
  const measureSbw = () =>
    scrollRef && setSbw(scrollRef.offsetWidth - scrollRef.clientWidth);
  createEffect(() => {
    props.rows;
    requestAnimationFrame(measureSbw);
  });
  // Only a cursor move may scroll the list. `on` is load-bearing: scrollToIndex
  // reads the virtualizer's row count, so a plain effect would also re-run when
  // a prefetched page appends and would yank a scrolling reader back to the
  // cursor.
  createEffect(on(() => props.cursor, (cursor) => virt.scrollToIndex(cursor)));

  // Deepest row the viewport has reached (overscan included). Scrolling, not
  // only j/k, has to drive the caller's prefetch — a mouse reader never moves
  // the cursor.
  createEffect(() => {
    const items = virt.getVirtualItems();
    props.onVisibleIndex?.(items.length ? items[items.length - 1].index : 0);
  });

  const [wide, setWide] = createSignal(
    typeof window !== "undefined" ? window.matchMedia(WIDE_QUERY).matches : false,
  );
  onMount(() => {
    window.addEventListener("resize", measureSbw);
    onCleanup(() => window.removeEventListener("resize", measureSbw));
    props.onReady?.({ focus: () => scrollRef?.focus() });
    scrollRef?.focus();

    const mq = window.matchMedia(WIDE_QUERY);
    const sync = () => setWide(mq.matches);
    sync();
    mq.addEventListener("change", sync);
    onCleanup(() => mq.removeEventListener("change", sync));

    const mmq = window.matchMedia(MOBILE_QUERY);
    const syncMobile = () => setMobile(mmq.matches);
    mmq.addEventListener("change", syncMobile);
    onCleanup(() => mmq.removeEventListener("change", syncMobile));
  });

  const rising = createMemo(() => selectRising(props.rows));
  const showRising = createMemo(() => rising().length >= RISING_MIN_COUNT);
  const cursorId = createMemo(() => props.rows[props.cursor]?.id);

  return (
    <div class="classic-grid" classList={{ "has-rising": showRising() }}>
      <div class="classic-grid-main">
        <div class="grid-cols head" style={{ "--sbw": `${sbw()}px` }}>
          <For each={[...CLASSIC_GRID_COLUMNS]}>
            {(label) => {
              if (label === "#") {
                // Feed order: an explicit reset when a sort is active.
                return (
                  <button
                    type="button"
                    class="sort-head"
                    classList={{ active: props.sort !== null }}
                    title="Feed order"
                    onClick={() => props.onSortReset?.()}
                  >
                    {label}
                  </button>
                );
              }
              const key = (): SortKey =>
                label === "title"
                  ? "title"
                  : label === "pts"
                    ? "score"
                    : label === "vel"
                      ? "velocity"
                      : label === "cmt"
                        ? "comments"
                        : label === "age"
                          ? "age"
                          : "domain";
              const active = () => props.sort?.key === key();
              return (
                <button
                  type="button"
                  class="sort-head"
                  classList={{ num: label !== "title" && label !== "domain", active: active() }}
                  aria-sort={active() ? (props.sort!.dir === "asc" ? "ascending" : "descending") : undefined}
                  title={`Sort by ${label}${active() ? " (click to reverse)" : `, ${defaultDir(key())} first`}`}
                  onClick={() => props.onSort?.(key())}
                >
                  {label}
                  {active() && (
                    <span class="sort-arrow" aria-hidden="true">
                      {props.sort!.dir === "asc" ? "▲" : "▼"}
                    </span>
                  )}
                </button>
              );
            }}
          </For>
        </div>
        <div
          ref={scrollRef}
          class="scroll"
          tabindex="0"
          role="listbox"
          aria-label="Stories — j/k to move, a or Enter or double-click to open comments, [ ] to switch section"
          style={{ "--row-h": `${ROW_H}px` }}
        >
          <div class="rows" style={{ height: `${virt.getTotalSize()}px` }}>
            <For each={virt.getVirtualItems()}>
              {(vi) => {
                const s = () => props.rows[vi.index];
                return (
                  <Show when={s()}>
                    {(story) => {
                      const dom = () => hostname(story().url);
                      const cat = () => domainCategory(dom());
                      return (
                        <div
                          class="grid-cols row heat-meter"
                          role="option"
                          aria-selected={vi.index === props.cursor}
                          classList={{ selected: vi.index === props.cursor }}
                          onClick={() => props.onCursor(vi.index)}
                          onDblClick={() => props.onOpen(story())}
                          style={{
                            transform: `translateY(${vi.start}px)`,
                            "--w": String(weight(story().score)),
                            "--row-h": `${ROW_H}px`,
                          }}
                        >
                          <Rank value={vi.index + 1} />
                          <TitleCell
                            title={story().title}
                            href={
                              story().url ??
                              `https://news.ycombinator.com/item?id=${story().id}`
                            }
                            isNew={props.isNew(story().id)}
                            tags={story().tags}
                            clusterSize={story().cluster_size}
                          />
                          <Score value={story().score} />
                          <Velocity label={fmtVel(story().velocity)} />
                          <CommentCount
                            value={story().descendants}
                            onOpen={() => props.onOpen(story())}
                          />
                          <Age label={fmtAge(story().time)} />
                          <Domain host={dom()} category={cat()} />
                        </div>
                      );
                    }}
                  </Show>
                );
              }}
            </For>
          </div>
        </div>
      </div>
      <Show when={showRising() && wide()}>
        <RisingRail
          items={rising()}
          cursorId={cursorId()}
          onSelectStory={(story) => {
            const index = props.rows.findIndex((row) => row.id === story.id);
            if (index >= 0) props.onCursor(index);
          }}
        />
      </Show>
    </div>
  );
}
