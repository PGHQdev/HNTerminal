import { For, Show, createEffect, createSignal, onCleanup, onMount } from "solid-js";
import { createVirtualizer } from "@tanstack/solid-virtual";
import { Age } from "../atoms/Age";
import { CommentCount } from "../atoms/CommentCount";
import { Domain } from "../atoms/Domain";
import { Rank } from "../atoms/Rank";
import { Score } from "../atoms/Score";
import { MOBILE_QUERY, MOBILE_ROW_H, ROW_H } from "../columns";
import { domainCategory, fmtAge, hostname } from "../format";
import type { SearchHit } from "../../search/types";
import "../search.css";

const SEARCH_COLUMNS = ["#", "title", "pts", "cmt", "age", "domain", "by"] as const;

export type SearchResultsHandle = {
  focus: () => void;
};

export function SearchResults(props: {
  hits: SearchHit[];
  cursor: number;
  onCursor: (i: number) => void;
  onOpen: (hit: SearchHit) => void;
  loading: boolean;
  error: string | null;
  onReady?: (handle: SearchResultsHandle) => void;
}) {
  let scrollRef: HTMLDivElement | undefined;
  const [mobile, setMobile] = createSignal(
    typeof window !== "undefined" ? window.matchMedia(MOBILE_QUERY).matches : false,
  );
  onMount(() => {
    const mmq = window.matchMedia(MOBILE_QUERY);
    const syncMobile = () => setMobile(mmq.matches);
    mmq.addEventListener("change", syncMobile);
    onCleanup(() => mmq.removeEventListener("change", syncMobile));
  });
  const virt = createVirtualizer({
    get count() {
      return props.hits.length;
    },
    getScrollElement: () => scrollRef ?? null,
    estimateSize: () => (mobile() ? MOBILE_ROW_H : ROW_H),
    overscan: 12,
  });

  const [sbw, setSbw] = createSignal(0);
  const measureSbw = () =>
    scrollRef && setSbw(scrollRef.offsetWidth - scrollRef.clientWidth);
  createEffect(() => {
    props.hits;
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
    <div class="search-results">
      <Show when={props.error}>
        <p class="msg">{props.error}</p>
      </Show>
      <Show when={props.loading && props.hits.length === 0}>
        <p class="msg">Searching…</p>
      </Show>
      <Show when={!props.loading && !props.error && props.hits.length === 0}>
        <p class="msg muted">Type at least two characters to search.</p>
      </Show>
      <div class="search-cols head" style={{ "--sbw": `${sbw()}px` }}>
        <For each={[...SEARCH_COLUMNS]}>
          {(label) => (
            <span classList={{ num: label !== "title" && label !== "domain" && label !== "by" }}>
              {label}
            </span>
          )}
        </For>
      </div>
      <div
        ref={scrollRef}
        class="scroll search-scroll"
        tabindex="0"
        role="listbox"
        aria-label="Search results — j/k to move, a or Enter or double-click to open"
        style={{ "--row-h": `${ROW_H}px` }}
      >
        <div class="rows" style={{ height: `${virt.getTotalSize()}px` }}>
          <For each={virt.getVirtualItems()}>
            {(vi) => {
              const hit = () => props.hits[vi.index];
              return (
                <Show when={hit()}>
                  {(h) => {
                    const dom = () => hostname(h().url);
                    const cat = () => domainCategory(dom());
                    return (
                      <div
                        class="search-cols row"
                        role="option"
                        aria-selected={vi.index === props.cursor}
                        classList={{ selected: vi.index === props.cursor }}
                        onClick={() => props.onCursor(vi.index)}
                        onDblClick={() => props.onOpen(h())}
                        style={{
                          transform: `translateY(${vi.start}px)`,
                          "--row-h": `${ROW_H}px`,
                        }}
                      >
                        <Rank value={vi.index + 1} />
                        <span class="title-cell">
                          <a class="title" href={h().url ?? `https://news.ycombinator.com/item?id=${h().id}`}>
                            {h().title}
                          </a>
                        </span>
                        <Score value={h().points} />
                        <CommentCount value={h().num_comments} onOpen={() => props.onOpen(h())} />
                        <Age label={fmtAge(h().created_at_i)} />
                        <Domain host={dom()} category={cat()} />
                        <span class="muted search-by">{h().author}</span>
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
  );
}
