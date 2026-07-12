import { createResource, createMemo, createSignal, For, Show } from "solid-js";
import { createVirtualizer } from "@tanstack/solid-virtual";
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
};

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

async function fetchSection(key: string): Promise<Story[]> {
  const res = await fetch(`/api/section/${key}`);
  if (!res.ok) throw new Error(`section/${key}: ${res.status}`);
  return res.json();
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

export function App() {
  // Section is in-memory state, not a route — switching refetches, no navigation.
  const [section, setSection] = createSignal("top");
  const [stories] = createResource(section, fetchSection);
  const rows = createMemo(() => stories() ?? []);

  let scrollRef: HTMLDivElement | undefined;
  const virt = createVirtualizer({
    get count() {
      return rows().length;
    },
    getScrollElement: () => scrollRef ?? null,
    estimateSize: () => ROW_H,
    overscan: 12,
  });

  return (
    <main class="app" style={{ "--row-h": `${ROW_H}px` }}>
      <header class="topbar">
        <span class="brand">Dense HN</span>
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
      </header>
      <div class="grid-cols head">
        <span class="num">#</span>
        <span>title</span>
        <span class="num">pts</span>
        <span class="num">vel</span>
        <span class="num">cmt</span>
        <span class="num">age</span>
        <span>domain</span>
        <span>by</span>
      </div>

      <Show when={stories.error}>
        <p class="msg">Failed to load: {String(stories.error)}</p>
      </Show>
      <Show when={stories.loading}>
        <p class="msg">Loading…</p>
      </Show>

      <div ref={scrollRef} class="scroll">
        <div class="rows" style={{ height: `${virt.getTotalSize()}px` }}>
          <For each={virt.getVirtualItems()}>
            {(vi) => {
              const s = rows()[vi.index];
              return (
                <div
                  class="grid-cols row"
                  style={{
                    transform: `translateY(${vi.start}px)`,
                    "--w": String(weight(s.score)),
                  }}
                >
                  <span class="num rank">{vi.index + 1}</span>
                  <a
                    class="title"
                    href={s.url ?? `https://news.ycombinator.com/item?id=${s.id}`}
                  >
                    {s.title}
                  </a>
                  <span class="num">{s.score}</span>
                  <span class="num vel">{fmtVel(s.velocity)}</span>
                  <span class="num">{s.descendants}</span>
                  <span class="num muted">{age(s.time)}</span>
                  <span class="domain muted">{hostname(s.url)}</span>
                  <span class="by muted">{s.by}</span>
                </div>
              );
            }}
          </For>
        </div>
      </div>
    </main>
  );
}
