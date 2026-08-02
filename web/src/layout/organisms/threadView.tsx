// Shared READ-ONLY thread rendering, used by BOTH the detail modal and the
// Split Reader discussion pane (ticket 09). The modal keeps its write flows
// (WriteBar / ReplyForm / EditForm / CommentNode write actions); this module
// owns only the read surface — meta line, activity strip, related stories,
// the safe-HTML sanitizer, and a read-only comment tree.
//
// Extracted verbatim in shape from App.tsx (Detail / CommentNode /
// renderSafeComment) so the modal's behaviour is unchanged; the pane reuses
// the same renderer so the two layouts read one thread identically.
import { For, Show, createSignal, type JSX } from "solid-js";
import { fmtAge } from "../format";

// ── shared types ───────────────────────────────────────────────────────────

export type Comment = {
  id: number;
  by: string;
  text: string;
  time: number;
  children: Comment[];
};

export type ActivityBucket = { start: number; count: number };
export type RelatedStory = { id: number; title: string; url?: string; points: number };

export type ItemDetail = {
  id: number;
  title: string;
  url?: string;
  points: number;
  by: string;
  author: { id: string; created: number; karma: number };
  comments: Comment[];
  controversy: number;
  activity?: ActivityBucket[];
  related?: RelatedStory[];
  truncated?: boolean;
};

// ── data + helpers ─────────────────────────────────────────────────────────

export async function fetchItem(id: number): Promise<ItemDetail> {
  const res = await fetch(`/api/item/${id}`);
  if (!res.ok) {
    const body = await res.json().catch(() => null);
    throw new Error(body?.message ?? `item/${id}: ${res.status}`);
  }
  return res.json();
}

export function fmtDate(unixSeconds: number): string {
  return unixSeconds ? new Date(unixSeconds * 1000).toLocaleDateString() : "?";
}

export function fmtBucket(unixSeconds: number): string {
  return new Date(unixSeconds * 1000).toLocaleString([], {
    month: "short",
    day: "numeric",
    hour: "numeric",
  });
}

// Tree-shape summary: total comments, max nesting depth, and widest branching.
export function shape(comments: Comment[]): { count: number; depth: number; branch: number } {
  let count = 0;
  let depth = 0;
  let branch = 0;
  const walk = (nodes: Comment[], d: number) => {
    branch = Math.max(branch, nodes.length);
    for (const n of nodes) {
      count++;
      depth = Math.max(depth, d);
      walk(n.children ?? [], d + 1);
    }
  };
  walk(comments, 1);
  return { count, depth, branch };
}

// ── safe-HTML sanitizer ─────────────────────────────────────────────────────
// Whitelist copied from the original App.tsx renderSafeComment. Used by both
// the modal's write CommentNode and the pane's read-only ReadOnlyComment so a
// single sanitizer governs all comment rendering.

const COMMENT_TAGS = new Set([
  "P", "A", "I", "B", "PRE", "CODE", "BLOCKQUOTE", "UL", "OL", "LI",
]);

export function renderSafeComment(target: HTMLElement, raw: string) {
  const parsed = new DOMParser()
    .parseFromString(`<div>${raw}</div>`, "text/html")
    .body.firstElementChild;
  if (!parsed) return;
  const copy = (source: Node, destination: Node) => {
    if (source.nodeType === Node.TEXT_NODE) {
      destination.appendChild(document.createTextNode(source.textContent ?? ""));
      return;
    }
    if (!(source instanceof HTMLElement)) return;
    if (["SCRIPT", "STYLE", "IFRAME", "IMG", "SVG", "OBJECT"].includes(source.tagName)) return;
    if (!COMMENT_TAGS.has(source.tagName)) {
      source.childNodes.forEach((child) => copy(child, destination));
      return;
    }
    const element = document.createElement(source.tagName.toLowerCase());
    if (source.tagName === "A") {
      const href = source.getAttribute("href") ?? "";
      try {
        const url = new URL(href);
        if (url.protocol === "http:" || url.protocol === "https:") {
          element.setAttribute("href", url.href);
          element.setAttribute("target", "_blank");
          element.setAttribute("rel", "noopener noreferrer");
        }
      } catch {
        // Unsafe or relative links are rendered as text without navigation.
      }
    }
    source.childNodes.forEach((child) => copy(child, element));
    destination.appendChild(element);
  };
  target.replaceChildren();
  parsed.childNodes.forEach((child) => copy(child, target));
}

// ── read-only comment tree ─────────────────────────────────────────────────
// `psr-thread` (not `thread`) so the modal's `c` shortcut — which falls back
// to `document.querySelector(".thread")` — never targets the pane's tree when
// both happen to be in the DOM (modal overlays the pane).

function ReadOnlyComment(props: { c: Comment }) {
  const [collapsed, setCollapsed] = createSignal(false);
  const kids = () => props.c.children ?? [];
  const hidden = () => shape([props.c]).count - 1;
  return (
    <div class="comment">
      <div class="chead">
        <button
          class="toggle"
          aria-expanded={collapsed() ? "false" : "true"}
          onClick={() => setCollapsed(!collapsed())}
        >
          {collapsed() ? "+" : "−"}
        </button>
        <span class="cby">{props.c.by}</span>
        <span class="cage muted">{fmtAge(props.c.time)}</span>
        <Show when={collapsed() && kids().length > 0}>
          <span class="muted"> ({hidden()} hidden)</span>
        </Show>
      </div>
      <Show when={!collapsed()}>
        <div
          class="ctext"
          ref={(el) => {
            renderSafeComment(el, props.c.text);
          }}
        />
        <Show when={kids().length > 0}>
          <div class="ckids">
            <For each={kids()}>{(k) => <ReadOnlyComment c={k} />}</For>
          </div>
        </Show>
      </Show>
    </div>
  );
}

export function ReadOnlyThread(props: { comments: Comment[]; truncated?: boolean }) {
  return (
    <div class="psr-thread thread">
      <Show
        when={props.comments.length > 0}
        fallback={<p class="psr-empty">No discussion — this item has no comments.</p>}
      >
        <For each={props.comments}>{(c) => <ReadOnlyComment c={c} />}</For>
      </Show>
      <Show when={props.truncated}>
        <p class="psr-empty">comments truncated at safety limit</p>
      </Show>
    </div>
  );
}

// ── meta + activity + related ───────────────────────────────────────────────

export function ThreadMeta(props: { detail: ItemDetail }) {
  const summary = () => shape(props.detail.comments);
  return (
    <>
      <div class="dmeta muted">
        {props.detail.points} points · by {props.detail.by} (karma{" "}
        {props.detail.author.karma}, since {fmtDate(props.detail.author.created)}) ·{" "}
        {summary().count} comments · depth {summary().depth} · branch{" "}
        {summary().branch}
        <Show when={props.detail.controversy >= 1}>
          <span class="ctv"> · controversy {props.detail.controversy.toFixed(1)}×</span>
        </Show>
        <Show when={props.detail.truncated}>
          <span class="stale"> · comments truncated at safety limit</span>
        </Show>
      </div>
      <Show when={(props.detail.activity?.length ?? 0) > 0}>
        <div class="activity" aria-label="Comment activity by hour">
          <span class="activity-label">activity</span>
          <For each={props.detail.activity}>
            {(bucket) => (
              <span
                class="activity-bar"
                title={`${fmtBucket(bucket.start)}: ${bucket.count} comments`}
                style={{ "--n": String(bucket.count) }}
              />
            )}
          </For>
        </div>
      </Show>
      <Show when={(props.detail.related?.length ?? 0) > 0}>
        <section class="related" aria-label="Related stories">
          <span class="related-label">related</span>
          <For each={props.detail.related}>
            {(story) => (
              <a href={story.url ?? `https://news.ycombinator.com/item?id=${story.id}`}>
                {story.title} ({story.points})
              </a>
            )}
          </For>
        </section>
      </Show>
    </>
  );
}

// Ghost comment blocks: keep the pane's shape while a cold fetch flies.
export function ThreadSkeleton(): JSX.Element {
  const widths = [92, 78, 85, 60, 88, 45, 70];
  return (
    <div class="psr-skel" aria-hidden="true">
      <For each={[0, 1, 2]}>
        {() => (
          <div class="psr-skel-comment">
            <div class="psr-skel-line" style={{ width: "22ch", height: "8px" }} />
            <For each={widths}>
              {(w, i) => (
                <div
                  class="psr-skel-line"
                  style={{ width: `${w}%`, "animation-delay": `${i() * 90}ms` }}
                />
              )}
            </For>
          </div>
        )}
      </For>
    </div>
  );
}
