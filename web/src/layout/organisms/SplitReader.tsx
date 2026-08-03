// Split Reader layout organism (ticket 09). Real implementation of ticket 03's
// variant A — the calm pane. Rewritten from the throwaway prototype on branch
// `prototype/split-reader-pane` (types, structure, tests); behavior reference.
//
// Two renderings of one store: a ruled story list on the left, a live-follow
// discussion pane on the right. The pane commits the cursor's story 350ms
// after movement stops (debounce), aborts in-flight fetches on cursor move,
// and reads from the module-level threadCache LRU so revisits and layout
// switches never refetch. After each load it prefetches cursor+1's thread so
// the loader is rare. Cold loads show skeleton comment blocks; a braille
// spinner decorates the header while a fetch is flying. The previous thread
// stays visible, dimmed, until the new one lands (calm swap).
//
// Layout obligations (ticket 02): reflects props.cursor (scroll-into-view +
// highlight) and reports onVisibleIndex so page prefetch / infinite scroll
// keeps working. Folds below 1100px — pane hidden, list full width (matches
// ClassicGrid's WIDE_QUERY).
//
// Keys (ticket 02/03): h/l pane focus, j/k scroll the thread when pane focused
// (else move the list cursor), Enter/o/a open the detail modal. Capture-phase
// listener defers to the open modal so the modal's write keyboard stays clean.
import {
  For,
  Show,
  createEffect,
  createSignal,
  onCleanup,
  onMount,
} from "solid-js";
import { ROW_H } from "../columns";
import { hostname } from "../format";
import type { LayoutHandle, LayoutProps, Story } from "../types";
import { threadCache } from "./threadCache";
import {
  ReadOnlyThread,
  ThreadMeta,
  ThreadSkeleton,
  fetchItem,
  type ItemDetail,
} from "./threadView";
import { splitReaderKeyAction, type SplitFocus } from "./splitReaderKeymap";
import "./split-reader.css";

const DEBOUNCE_MS = 350;
const WIDE_QUERY = "(min-width: 1100px)";

// Braille spinner — the "working" signal that decorates content rather than
// replacing it.
const SPINNER = ["⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"];

function useSpinner(when: () => boolean) {
  const [tick, setTick] = createSignal(0);
  createEffect(() => {
    if (!when()) return;
    const t = setInterval(() => setTick((n) => n + 1), 80);
    onCleanup(() => clearInterval(t));
  });
  return () => (when() ? SPINNER[tick() % SPINNER.length] : "");
}

// Prefetch cursor+1's thread into the LRU after each load — the loader's
// inelegance is mostly how often you see it; make it rare instead. Tracked
// separately from the pane's fetch so a pane-cursor move never aborts a warm.
const prefetching = new Set<number>();
function prefetchNext(rows: Story[], currentId: number) {
  const idx = rows.findIndex((s) => s.id === currentId);
  const next = idx >= 0 ? rows[idx + 1] : undefined;
  if (!next || threadCache.has(next.id) || prefetching.has(next.id)) return;
  prefetching.add(next.id);
  fetchItem(next.id)
    .then((detail) => threadCache.set(next.id, detail))
    .catch(() => undefined)
    .finally(() => prefetching.delete(next.id));
}

export function SplitReader(props: LayoutProps) {
  // Which story the pane is committed to loading (set only after the debounce).
  const [activeId, setActiveId] = createSignal<number | null>(null);
  const [thread, setThread] = createSignal<{ id: number; detail: ItemDetail } | null>(null);
  const [loadingId, setLoadingId] = createSignal<number | null>(null);
  const [error, setError] = createSignal<string | null>(null);
  const [focus, setFocus] = createSignal<SplitFocus>("list");
  const spinning = useSpinner(() => loadingId() !== null);
  let paneScroller: HTMLDivElement | undefined;
  let listEl: HTMLDivElement | undefined;

  const cursorStory = () => props.rows[props.cursor];

  // Debounce: commit the cursor's story to the pane 350ms after movement stops.
  // A fresh cursor move clears the pending commit; activeId never advances
  // while the cursor is still moving, so a fast j-sweep makes one fetch, not
  // many.
  createEffect(() => {
    const s = cursorStory();
    if (!s) {
      setActiveId(null);
      return;
    }
    const t = setTimeout(() => setActiveId(s.id), DEBOUNCE_MS);
    onCleanup(() => clearTimeout(t));
  });

  // Fetch on commit: LRU first, then fetch with abort-on-cleanup (the next
  // committed move aborts the in-flight request).
  createEffect(() => {
    const id = activeId();
    if (id == null) return;
    const hit = threadCache.get(id);
    if (hit) {
      setThread({ id, detail: hit });
      setLoadingId(null);
      setError(null);
      prefetchNext(props.rows, id);
      return;
    }
    const ctrl = new AbortController();
    setLoadingId(id);
    setError(null);
    fetch(`/api/item/${id}`, { signal: ctrl.signal })
      .then((r) => (r.ok ? (r.json() as Promise<ItemDetail>) : Promise.reject(new Error(`${r.status}`))))
      .then((detail) => {
        threadCache.set(id, detail);
        setThread({ id, detail });
        setLoadingId(null);
        prefetchNext(props.rows, id);
      })
      .catch((e) => {
        if (ctrl.signal.aborted) return;
        setError(String(e instanceof Error ? e.message : e));
        setLoadingId(null);
      });
    onCleanup(() => ctrl.abort());
  });

  // Keep the cursor row visible in the list (scroll resets to selection).
  createEffect(() => {
    const c = props.cursor;
    listEl?.querySelector(`[data-row="${c}"]`)?.scrollIntoView({ block: "nearest" });
  });

  // Report the deepest visible row so App's prefetch / infinite scroll keeps
  // working — a Split Reader that skips this silently dead-ends the list.
  // Row height is measured, not assumed: mobile rows are taller (MOBILE_ROW_H).
  const reportVisible = () => {
    if (!listEl) return;
    const rowH = listEl.querySelector(".psr-row")?.getBoundingClientRect().height || ROW_H;
    const last = Math.min(
      Math.max(0, props.rows.length - 1),
      Math.floor((listEl.scrollTop + listEl.clientHeight) / rowH) - 1,
    );
    props.onVisibleIndex?.(Math.max(0, last));
  };

  // Capture-phase keys: runs before App's bubble-phase handler so h/l/j/k/Enter
  // are owned by the layout when the pane is active; stopPropagation prevents
  // App from double-handling. Defers to the open detail modal.
  const onKeyCapture = (e: KeyboardEvent) => {
    if (document.querySelector(".detail, .theme-dialog")) return;
    const target = e.target as HTMLElement | null;
    if (target?.matches('input, textarea, select, [contenteditable="true"]')) return;
    const action = splitReaderKeyAction(focus(), e.key);
    if (action.kind === "none") return;
    switch (action.kind) {
      case "focus":
        setFocus(action.focus);
        break;
      case "scroll":
        paneScroller?.scrollBy({ top: action.delta * 240 });
        break;
      case "move": {
        const n = props.rows.length;
        if (n === 0) break;
        props.onCursor(Math.max(0, Math.min(n - 1, props.cursor + action.delta)));
        break;
      }
      case "open": {
        const s = cursorStory();
        if (s) props.onOpen(s);
        break;
      }
    }
    e.preventDefault();
    e.stopPropagation();
  };

  const [wide, setWide] = createSignal(
    typeof window !== "undefined" ? window.matchMedia(WIDE_QUERY).matches : false,
  );
  onMount(() => {
    props.onReady?.({ focus: () => listEl?.focus() } satisfies LayoutHandle);
    listEl?.focus();
    reportVisible();
    const onScroll = () => reportVisible();
    listEl?.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("keydown", onKeyCapture, { capture: true });
    const mq = window.matchMedia(WIDE_QUERY);
    const sync = () => setWide(mq.matches);
    sync();
    mq.addEventListener("change", sync);
    onCleanup(() => {
      listEl?.removeEventListener("scroll", onScroll);
      window.removeEventListener("keydown", onKeyCapture, { capture: true });
      mq.removeEventListener("change", sync);
    });
  });

  const currentDetail = () => {
    const t = thread();
    return t && t.id === activeId() ? t.detail : null;
  };
  const previousDetail = () => {
    if (error()) return undefined; // suppress dimmed stale content on errors
    const t = thread();
    return t && t.id !== activeId() ? t.detail : undefined;
  };

  const headerTitle = () => {
    const cur = currentDetail();
    if (cur) return cur.title;
    return cursorStory()?.title ?? "…";
  };

  return (
    <div class="psr" data-focus={focus()} classList={{ "psr-folded": !wide() }}>
      <div class="psr-list" ref={listEl} tabindex="0" role="listbox" aria-label="Stories — j/k to move, h/l to focus the pane, Enter or double-click to open comments">
        <For each={props.rows}>
          {(s, i) => (
            <div
              data-row={i()}
              class="psr-row"
              classList={{ cursor: i() === props.cursor }}
              onClick={() => props.onCursor(i())}
              onDblClick={() => props.onOpen(s)}
            >
              <span class="psr-rank">{String(i() + 1).padStart(2, "0")}</span>
              <span class="psr-title">{s.title}</span>
              <span class="psr-pts">{s.score}</span>
              <span class="psr-vel">{s.velocity > 0 ? `+${Math.round(s.velocity)}` : "—"}</span>
              <span class="psr-cmt">{s.descendants}</span>
              <span class="psr-domain">{hostname(s.url)}</span>
            </div>
          )}
        </For>
        <div class="psr-fold-hint">
          split reader folds below 1100px — widen the window to see the pane
        </div>
      </div>

      <div class="psr-pane">
        <div class="psr-pane-head">
          <span class="psr-spin" aria-hidden="true">{spinning()}</span>
          <Show
            when={currentDetail()}
            fallback={<span class="psr-meta-idle">{headerTitle()}</span>}
          >
            <span class="psr-meta-title">{headerTitle()}</span>
          </Show>
        </div>

        <div class="psr-scroller" ref={paneScroller}>
          <Show when={error()}>
            {(msg) => <p class="psr-empty psr-error">Failed: {msg()}</p>}
          </Show>
          <Show when={currentDetail()}>
            {(d) => (
              <div class="psr-current">
                <ThreadMeta detail={d()} />
                <ReadOnlyThread comments={d().comments} truncated={d().truncated} />
              </div>
            )}
          </Show>
          <Show when={previousDetail()}>
            {(d) => (
              <div class="psr-dimming">
                <ThreadMeta detail={d()} />
                <ReadOnlyThread comments={d().comments} truncated={d().truncated} />
              </div>
            )}
          </Show>
          <Show when={!currentDetail() && !previousDetail() && !error()}>
            <Show
              when={loadingId()}
              fallback={<p class="psr-empty">Move the cursor — the thread follows.</p>}
            >
              <ThreadSkeleton />
            </Show>
          </Show>
        </div>
      </div>
    </div>
  );
}
