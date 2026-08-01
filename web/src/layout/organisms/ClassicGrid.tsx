import {
  For,
  Show,
  createEffect,
  createSignal,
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
import { CLASSIC_GRID_COLUMNS, ROW_H } from "../columns";
import { domainCategory, fmtAge, fmtVel, hostname, weight } from "../format";
import { TitleCell } from "../molecules/TitleCell";
import type { Story } from "../types";
import "../classic-grid.css";

export type ClassicGridHandle = {
  focus: () => void;
};

export function ClassicGrid(props: {
  rows: Story[];
  cursor: number;
  onCursor: (index: number) => void;
  onOpen: (story: Story) => void;
  isNew: (id: number) => boolean;
  onReady?: (handle: ClassicGridHandle) => void;
}) {
  let scrollRef: HTMLDivElement | undefined;
  const virt = createVirtualizer({
    get count() {
      return props.rows.length;
    },
    getScrollElement: () => scrollRef ?? null,
    estimateSize: () => ROW_H,
    overscan: 12,
  });

  const [sbw, setSbw] = createSignal(0);
  const measureSbw = () =>
    scrollRef && setSbw(scrollRef.offsetWidth - scrollRef.clientWidth);
  createEffect(() => {
    props.rows;
    requestAnimationFrame(measureSbw);
  });
  createEffect(() => {
    virt.scrollToIndex(props.cursor);
  });
  onMount(() => {
    window.addEventListener("resize", measureSbw);
    onCleanup(() => window.removeEventListener("resize", measureSbw));
    props.onReady?.({ focus: () => scrollRef?.focus() });
    scrollRef?.focus();
  });

  return (
    <>
      <div class="grid-cols head" style={{ "--sbw": `${sbw()}px` }}>
        <For each={[...CLASSIC_GRID_COLUMNS]}>
          {(label) => <span classList={{ num: label !== "title" && label !== "domain" }}>{label}</span>}
        </For>
      </div>
      <div
        ref={scrollRef}
        class="scroll"
        tabindex="0"
        role="listbox"
        aria-label="Stories — j/k to move, a to open, [ ] to switch section"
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
    </>
  );
}
