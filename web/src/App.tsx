import {
  createResource,
  createMemo,
  createSignal,
  createEffect,
  onCleanup,
  onMount,
  For,
  Show,
} from "solid-js";
import { createVirtualizer } from "@tanstack/solid-virtual";
import { Dialog } from "@kobalte/core/dialog";
import { createThemePreference, type ThemeStorage } from "./theme/themePreference";
import type { ThemeId } from "./theme/themes";
import { ThemePicker } from "./theme/ThemePicker";
import "./theme/themes.css";
import "./app.css";

type Story = {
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

type Comment = {
  id: number;
  by: string;
  text: string;
  time: number;
  children: Comment[];
};

type ActivityBucket = { start: number; count: number };
type RelatedStory = { id: number; title: string; url?: string; points: number };

type ItemDetail = {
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

type SectionPayload = { stories: Story[]; stale: boolean };
type TopicCount = { tag: string; count: number };

async function fetchItem(id: number): Promise<ItemDetail> {
  const res = await fetch(`/api/item/${id}`);
  if (!res.ok) {
    const body = await res.json().catch(() => null);
    throw new Error(body?.message ?? `item/${id}: ${res.status}`);
  }
  return res.json();
}

function fmtDate(unixSeconds: number): string {
  return unixSeconds ? new Date(unixSeconds * 1000).toLocaleDateString() : "?";
}

function fmtBucket(unixSeconds: number): string {
  return new Date(unixSeconds * 1000).toLocaleString([], { month: "short", day: "numeric", hour: "numeric" });
}

// Tree-shape summary: total comments, max nesting depth, and widest branching
// (the largest number of direct replies to any single node).
function shape(comments: Comment[]): {
  count: number;
  depth: number;
  branch: number;
} {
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

// Row height in px — single source for both the virtualizer's size estimate
// and the CSS grid row height (injected as --row-h), so they can't desync.
const ROW_H = 22;

// Fixed enumeration — mirrors the backend section table (a small stable set,
// not worth an endpoint just to fetch six constants).
const SECTIONS = [
  { key: "top", label: "Top" },
  { key: "new", label: "New" },
  { key: "best", label: "Best" },
  { key: "ask", label: "Ask" },
  { key: "show", label: "Show" },
  { key: "jobs", label: "Jobs" },
];

async function fetchTopics(key: string): Promise<TopicCount[]> {
  const res = await fetch(`/api/topics/${key}`);
  if (!res.ok) throw new Error(`topics/${key}: ${res.status}`);
  return res.json();
}

async function fetchSection(key: string): Promise<SectionPayload> {
  const res = await fetch(`/api/section/${key}`);
  if (!res.ok) {
    const body = await res.json().catch(() => null);
    throw new Error(body?.message ?? `section/${key}: ${res.status}`);
  }
  return { stories: await res.json(), stale: res.headers.get("X-HNTerminal-Stale") === "true" };
}

function hostname(url?: string): string {
  if (!url) return "";
  try {
    return new URL(url).hostname.replace(/^www\./, "");
  } catch {
    return "";
  }
}

// Points/hour, shown only once it's meaningful. ▲ marks upward movement.
function fmtVel(v: number): string {
  return v >= 0.5 ? `${Math.round(v)}▲` : "";
}

// Controversy (comments-to-points ratio), shown only past the flame-war
// threshold: a ratio of 1 means comments equal points, above it comments win.
// The detail view's controversy is richer — the backend folds reply-chain depth
// in there, where it walks the tree — so the same story can read higher open.
function fmtCtv(c: number): string {
  return c >= 1 ? c.toFixed(1) : "";
}

function age(unixSeconds: number): string {
  const s = Math.max(0, Date.now() / 1000 - unixSeconds);
  if (s < 3600) return `${Math.floor(s / 60)}m`;
  if (s < 86400) return `${Math.floor(s / 3600)}h`;
  return `${Math.floor(s / 86400)}d`;
}

// Score weight (0–1) drives the row's heat tint, so a 1000-point story never
// reads identically to a 2-point one. Logarithmic: the low end still separates.
function weight(score: number): number {
  return Math.min(1, Math.log10(Math.max(1, score)) / 3);
}

// Domain category → a color class, so code / blog / commercial hosts read
// apart at a glance. Client-side chrome; the server ships the raw domain.
const BLOG_HOSTS = [
  "substack.com",
  "medium.com",
  "wordpress.com",
  "blogspot.com",
  "dev.to",
  "ghost.io",
  "hashnode.dev",
];
function domainCategory(domain: string): string {
  if (!domain) return "";
  if (domain === "github.com" || domain === "gitlab.com" || domain.endsWith(".github.io"))
    return "code";
  if (domain.endsWith(".blog") || BLOG_HOSTS.some((h) => domain === h || domain.endsWith("." + h)))
    return "blog";
  return "commercial";
}

// New/unread, per device, no server state (localStorage only). HN item ids
// increase monotonically, so "new since your last visit" == id above the
// highest id seen last time — one integer, no growing set, no eviction.
// ponytail: high-water-mark, not per-item read tracking; a story resurfacing
// under an old id reads as not-new, which is correct — it isn't newly posted.
const SEEN_KEY = "hnterminal:seen-highwater";
function safeLocalStorage(): ThemeStorage | null {
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

function loadHighwater(): number {
  try {
    const v = Number(safeLocalStorage()?.getItem(SEEN_KEY));
    return Number.isFinite(v) ? v : 0;
  } catch {
    return 0;
  }
}
function persistHighwater(ids: number[]) {
  const max = ids.reduce((m, id) => Math.max(m, id), loadHighwater());
  try {
    safeLocalStorage()?.setItem(SEEN_KEY, String(max));
  } catch {
    // Story rendering remains usable when persistence is unavailable.
  }
}

export function App() {
  const storage = safeLocalStorage() ?? { getItem: () => null, setItem: () => undefined };
  const preference = createThemePreference({ root: document.documentElement, storage });
  const [theme, setTheme] = createSignal<ThemeId>(preference.current);
  const [themePickerOpen, setThemePickerOpen] = createSignal(false);
  const selectTheme = (next: ThemeId) => {
    preference.select(next);
    setTheme(next);
  };

  // Section is in-memory state, not a route — switching refetches, no navigation.
  const [section, setSection] = createSignal("top");
  const [stories] = createResource(section, fetchSection);
  const [topics] = createResource(section, fetchTopics);
  const [topic, setTopic] = createSignal("");
  const rows = createMemo(() => {
    const all = stories()?.stories ?? [];
    const selected = topic();
    return selected ? all.filter((story) => story.tags?.includes(selected)) : all;
  });

  // The story whose discussion is open, or null for the grid.
  const [selected, setSelected] = createSignal<Story | null>(null);

  // Highest id seen before this session, fixed for the session so "new" markers
  // stay stable across section switches. Each loaded list advances the stored
  // water mark for next time. First-ever visit (0) marks nothing — no history
  // to be new against.
  const sessionHighwater = loadHighwater();
  const isNew = (id: number) => sessionHighwater > 0 && id > sessionHighwater;
  createEffect(() => {
    const list = rows();
    if (list.length) persistHighwater(list.map((s) => s.id));
  });

  // Keyboard cursor: which row j/k selection sits on. Reset on section switch,
  // since the list underneath changes.
  const [cursor, setCursor] = createSignal(0);
  createEffect(() => {
    section();
    setCursor(0);
    setTopic("");
  });

  let scrollRef: HTMLDivElement | undefined;
  const virt = createVirtualizer({
    get count() {
      return rows().length;
    },
    getScrollElement: () => scrollRef ?? null,
    estimateSize: () => ROW_H,
    overscan: 12,
  });

  // The rows scroll inside a container with a scrollbar; the header sits outside
  // it. Reserve the scrollbar's width on the header (as --sbw) so the flexible
  // title column matches and the fixed columns line up. Re-measured on load and
  // resize; 0 for overlay scrollbars (which take no layout width).
  const [sbw, setSbw] = createSignal(0);
  const measureSbw = () =>
    scrollRef && setSbw(scrollRef.offsetWidth - scrollRef.clientWidth);
  createEffect(() => {
    rows(); // re-measure once rows exist and the scrollbar appears
    requestAnimationFrame(measureSbw);
  });
  onMount(() => {
    window.addEventListener("resize", measureSbw);
    onCleanup(() => window.removeEventListener("resize", measureSbw));
  });

  const move = (delta: number) =>
    setCursor((c) => {
      const n = rows().length;
      if (n === 0) return 0;
      const next = Math.max(0, Math.min(n - 1, c + delta));
      virt.scrollToIndex(next); // keep the cursor row on-screen
      return next;
    });
  const jumpSection = (delta: number) => {
    const i = SECTIONS.findIndex((s) => s.key === section());
    setSection(SECTIONS[(i + delta + SECTIONS.length) % SECTIONS.length].key);
  };

  // Grid-level shortcuts. Inert while the discussion is open — Kobalte's Dialog
  // owns the keyboard then (focus trap + Escape); `c` is Detail's own listener.
  const onKey = (e: KeyboardEvent) => {
    if (selected() || themePickerOpen()) return;
    const target = e.target as HTMLElement | null;
    if (target?.matches("input, textarea, select, [contenteditable=\"true\"]")) return;
    switch (e.key) {
      case "j":
        move(1);
        break;
      case "k":
        move(-1);
        break;
      case "a":
      case "o": {
        const s = rows()[cursor()];
        if (s) setSelected(s);
        break;
      }
      case "[":
        jumpSection(-1);
        break;
      case "]":
        jumpSection(1);
        break;
      case "t":
        setThemePickerOpen(true);
        break;
      default:
        return;
    }
    e.preventDefault();
  };
  onMount(() => {
    window.addEventListener("keydown", onKey);
    scrollRef?.focus(); // give the grid a focus home so shortcuts read as "here"
  });
  onCleanup(() => window.removeEventListener("keydown", onKey));

  return (
    <main class="app" style={{ "--row-h": `${ROW_H}px`, "--sbw": `${sbw()}px` }}>
      <header class="topbar">
        <span class="brand" aria-label="Hacker News Terminal">
          <span class="brand-mark" aria-hidden="true">Y</span>
          <span class="brand-wordmark">HACKER NEWS TERMINAL</span>
        </span>
        <nav class="tabs" role="tablist">
          <For each={SECTIONS}>
            {(s) => (
              <button
                class="tab"
                role="tab"
                aria-selected={section() === s.key ? "true" : "false"}
                classList={{ active: section() === s.key }}
                onClick={() => setSection(s.key)}
              >
                {s.label}
              </button>
            )}
          </For>
        </nav>
        <ThemePicker
          open={themePickerOpen()}
          current={theme()}
          onOpenChange={setThemePickerOpen}
          onSelect={selectTheme}
        />
      </header>
      <nav class="topics" aria-label="Filter by topic">
        <button class="topic" classList={{ active: topic() === "" }} onClick={() => setTopic("")}>
          all
        </button>
        <For each={topics() ?? []}>
          {(t) => (
            <button class="topic" classList={{ active: topic() === t.tag }} onClick={() => setTopic(t.tag)}>
              {t.tag} {t.count}
            </button>
          )}
        </For>
      </nav>
      <div class="grid-cols head">
        <span class="num">#</span>
        <span>title</span>
        <span class="num">pts</span>
        <span class="num">pct</span>
        <span class="num">vel</span>
        <span class="num">cmt</span>
        <span class="num">ctv</span>
        <span class="num">age</span>
        <span>domain</span>
        <span>by</span>
      </div>

      <Show when={stories.error}>
        <p class="msg">Failed to load: {String(stories.error)}</p>
      </Show>
      <Show when={stories()?.stale}>
        <p class="msg stale" role="status">Showing cached data while Hacker News is unavailable.</p>
      </Show>
      <Show when={stories.loading}>
        <p class="msg">Loading…</p>
      </Show>
      <Show when={!stories.loading && !stories.error && rows().length === 0}>
        <p class="msg">No stories in this section.</p>
      </Show>

      <div
        ref={scrollRef}
        class="scroll"
        tabindex="0"
        role="listbox"
        aria-label="Stories — j/k to move, a to open, [ ] to switch section"
      >
        <div class="rows" style={{ height: `${virt.getTotalSize()}px` }}>
          <For each={virt.getVirtualItems()}>
            {(vi) => {
              // Read the row's data reactively: the virtualizer only recomputes
              // getVirtualItems() on count/scroll changes, so on a same-length
              // section switch <For> reuses this item and never re-runs. Binding
              // through accessors keeps the cells live; Show guards the transient
              // frame where a shrinking list leaves this index past the data.
              const s = () => rows()[vi.index];
              return (
                <Show when={s()}>
                  {(story) => {
                    const dom = () => hostname(story().url);
                    const cat = () => domainCategory(dom());
                    return (
                      <div
                        class="grid-cols row"
                        role="option"
                        aria-selected={vi.index === cursor()}
                        classList={{ selected: vi.index === cursor() }}
                        onClick={() => setCursor(vi.index)}
                        style={{
                          transform: `translateY(${vi.start}px)`,
                          "--w": String(weight(story().score)),
                        }}
                      >
                        <span class="num rank">{vi.index + 1}</span>
                        <span class="title-cell">
                          <Show when={isNew(story().id)}>
                            <span class="newdot" title="New since your last visit" />
                          </Show>
                          <a
                            class="title"
                            href={
                              story().url ??
                              `https://news.ycombinator.com/item?id=${story().id}`
                            }
                          >
                            {story().title}
                          </a>
                          <For each={story().tags ?? []}>
                            {(tag) => <span class="tag">{tag}</span>}
                          </For>
                          <Show when={(story().cluster_size ?? 0) > 1}>
                            <span class="cluster" title={`${story().cluster_size} near-duplicate submissions`}>
                              ×{story().cluster_size}
                            </span>
                          </Show>
                        </span>
                        <span class="num">{story().score}</span>
                        <span class="num pct" title="Score percentile in the latest poll corpus">
                          <Show when={story().percentile}>{(p) => `p${p()}`}</Show>
                        </span>
                        <span class="num vel">{fmtVel(story().velocity)}</span>
                        <button
                          class="num cmt"
                          title="Open discussion"
                          onClick={() => setSelected(story())}
                        >
                          {story().descendants}
                        </button>
                        <span class="num ctv" title="Comments-to-points ratio">
                          {fmtCtv(story().controversy)}
                        </span>
                        <span class="num muted">{age(story().time)}</span>
                        <span class="domain muted" classList={{ [`cat-${cat()}`]: !!cat() }}>
                          <Show when={dom()}>
                            <img
                              class="favicon"
                              src={`/api/favicon/${dom()}`}
                              alt=""
                              loading="lazy"
                              onError={(e) => (e.currentTarget.style.display = "none")}
                            />
                          </Show>
                          {dom()}
                        </span>
                        <span class="by muted">{story().by}</span>
                      </div>
                    );
                  }}
                </Show>
              );
            }}
          </For>
        </div>
      </div>

      <Show when={selected()}>
        {(s) => (
          <Detail
            story={s()}
            onClose={() => {
              setSelected(null);
              scrollRef?.focus(); // land back on the grid, not the body
            }}
          />
        )}
      </Show>
    </main>
  );
}

function Detail(props: { story: Story; onClose: () => void }) {
  const [detail] = createResource(() => props.story.id, fetchItem);
  const summary = () => shape(detail()?.comments ?? []);

  // `c` collapses/expands the thread focus is inside; when focus hasn't reached
  // a comment yet (dialog just opened) it falls back to the first thread, so the
  // key always does something. It drives CommentNode by clicking its toggle —
  // the same action a mouse takes — rather than lifting collapse into shared
  // state, which isn't worth the machinery for one shortcut.
  // ponytail: couples to CommentNode's .comment/.toggle classes (same file); if
  // those are renamed, update here too — lift collapse to a store if a third
  // caller ever needs it.
  const onKey = (e: KeyboardEvent) => {
    if (e.key !== "c" && e.key !== "A") return;
    const scope =
      (document.activeElement as HTMLElement | null)?.closest(".comment") ??
      document.querySelector(".thread");
    (scope?.querySelector(".toggle") as HTMLElement | null)?.click();
    e.preventDefault();
  };
  onMount(() => window.addEventListener("keydown", onKey));
  onCleanup(() => window.removeEventListener("keydown", onKey));

  return (
    <Dialog open onOpenChange={(open) => !open && props.onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay class="overlay" />
        <div class="overlay-positioner">
          <Dialog.Content class="detail" aria-modal="true">
            <div class="dhead">
              <Dialog.Title
                as="a"
                class="dtitle"
                href={
                  props.story.url ??
                  `https://news.ycombinator.com/item?id=${props.story.id}`
                }
              >
                {props.story.title}
              </Dialog.Title>
              <Dialog.CloseButton class="close" aria-label="Close">
                ×
              </Dialog.CloseButton>
            </div>

            <Show when={detail()}>
              {(d) => (
                <>
                  <div class="dmeta muted">
                    {d().points} points · by {d().by} (karma {d().author.karma},
                    since {fmtDate(d().author.created)}) · {summary().count}{" "}
                    comments · depth {summary().depth} · branch{" "}
                    {summary().branch}
                    <Show when={d().controversy >= 1}>
                      <span class="ctv">
                        {" "}· controversy {d().controversy.toFixed(1)}×
                      </span>
                    </Show>
                    <Show when={d().truncated}>
                      <span class="stale"> · comments truncated at safety limit</span>
                    </Show>
                  </div>
                  <Show when={(d().activity?.length ?? 0) > 0}>
                    <div class="activity" aria-label="Comment activity by hour">
                      <span class="activity-label">activity</span>
                      <For each={d().activity}>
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
                  <Show when={(d().related?.length ?? 0) > 0}>
                    <section class="related" aria-label="Related stories">
                      <span class="related-label">related</span>
                      <For each={d().related}>
                        {(story) => <a href={story.url ?? `https://news.ycombinator.com/item?id=${story.id}`}>{story.title} ({story.points})</a>}
                      </For>
                    </section>
                  </Show>
                  <div class="thread">
                    <For each={d().comments}>{(c) => <CommentNode c={c} />}</For>
                  </div>
                </>
              )}
            </Show>
            <Show when={detail.loading}>
              <p class="msg">Loading comments…</p>
            </Show>
            <Show when={detail.error}>
              <p class="msg">Failed: {String(detail.error)}</p>
            </Show>
          </Dialog.Content>
        </div>
      </Dialog.Portal>
    </Dialog>
  );
}

const COMMENT_TAGS = new Set(["P", "A", "I", "B", "PRE", "CODE", "BLOCKQUOTE", "UL", "OL", "LI"]);

function renderSafeComment(target: HTMLElement, raw: string) {
  const parsed = new DOMParser().parseFromString(`<div>${raw}</div>`, "text/html").body.firstElementChild;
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

function CommentNode(props: { c: Comment }) {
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
        <span class="cage muted">{age(props.c.time)}</span>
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
            <For each={kids()}>{(k) => <CommentNode c={k} />}</For>
          </div>
        </Show>
      </Show>
    </div>
  );
}
