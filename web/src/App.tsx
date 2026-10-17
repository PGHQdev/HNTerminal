import {
  createResource,
  createMemo,
  createSignal,
  createEffect,
  on,
  onCleanup,
  onMount,
  For,
  Show,
} from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import { Dialog } from "@kobalte/core/dialog";
import { type ClassicGridHandle } from "./layout/organisms/ClassicGrid";
import { CommandLine, type CommandLineHandle } from "./layout/molecules/CommandLine";
import { SearchResults, type SearchResultsHandle } from "./layout/organisms/SearchResults";
import { BrandMark } from "./layout/atoms/BrandMark";
import { ROW_H } from "./layout/columns";
import { fmtAge } from "./layout/format";
import type { Story } from "./layout/types";
import { fetchSearch, shouldFetchSearchQuery } from "./search/api";
import type { SearchHit } from "./search/types";
import {
  accumulatedProgress,
  appendStories,
  SECTION_PAGE_SIZE,
  shouldPrefetchNext,
  type SectionPageResponse,
} from "./section/pagination";
import {
  DEFAULT_SECTION,
  SECTIONS,
  isSectionKey,
  sectionPath,
  type SectionKey,
} from "./section/sections";
import { nextSort, sortStories, type SortKey, type SortState } from "./layout/sort";
import { createThemePreference, type ThemeStorage } from "./theme/themePreference";
import { isThemeId, type ThemeId } from "./theme/themes";
import { ThemePicker } from "./theme/ThemePicker";
import { createLayoutPreference } from "./layout/layoutPreference";
import { findLayout, isLayoutId, type LayoutId } from "./layout/layouts";
import { LayoutPicker } from "./layout/LayoutPicker";
import { createFontPreference } from "./font/fontPreference";
import { normalizeFontValue } from "./font/fonts";
import { FontPicker } from "./font/FontPicker";
import {
  ThreadMeta,
  fetchItem,
  renderSafeComment,
  shape,
  type Comment,
  type ItemDetail,
} from "./layout/organisms/threadView";
import { parseAndDispatch, helpText } from "./commands/dispatch";
import { WriteBar } from "./layout/molecules/WriteBar";
import { EditForm } from "./layout/molecules/EditForm";
import { ReplyForm } from "./layout/molecules/ReplyForm";
import { createHnWriteClient, WRITE_FEATURE_ENABLED } from "./hnWrite/client";
import { runWriteAction } from "./hnWrite/actions";
import { detectTransport } from "./hnWrite/browserTransport";
import {
  hnDeleteConfirmUrl,
} from "./hnWrite/deepLinks";
import { shouldShowInstall, readInstallDismissed, writeInstallDismissed } from "./pwa/installPrompt";
import { FeatureRequestDialog } from "./layout/molecules/FeatureRequestDialog";
import { WaitlistDialog } from "./layout/molecules/WaitlistDialog";
import { rememberOpenedItem, itemApiPaths } from "./pwa/openedItems";
import {
  initAnalytics,
  disposeAnalytics,
  isAnalyticsEnabled,
  setAnalyticsOptOut,
  trackPageView,
  trackSectionView,
  trackStoryOpen,
  trackStoryOpenExternal,
  trackSearch,
  trackSearchResultOpen,
  trackThemeChange,
  trackLayoutChange,
  trackFontChange,
  trackTopicFilter,
  trackError,
  trackPwaInstall,
  trackPwaUpdate,
  trackCommentCollapse,
} from "./analytics";
import { prefetchUrls, sectionPagePath } from "./pwa/prefetch";
import { getPwa } from "./pwa/register";
import { resolveBanner, bannerMessage, listOfflineMiss } from "./pwa/status";
import "./theme/themes.css";
import "./layout/write-bar.css";
import "./app.css";

function hitToStory(hit: SearchHit): Story {
  return {
    id: hit.id,
    title: hit.title,
    url: hit.url,
    score: hit.points,
    descendants: hit.num_comments,
    by: hit.author,
    time: hit.created_at_i,
    type: "story",
    velocity: 0,
    heat: 0,
    controversy: 0,
  };
}

type SectionPayload = SectionPageResponse & { stale: boolean };
type TopicCount = { tag: string; count: number };

type BeforeInstallPromptEvent = Event & {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
};

async function fetchTopics(key: string): Promise<TopicCount[]> {
  const res = await fetch(`/api/topics/${key}`);
  if (!res.ok) throw new Error(`topics/${key}: ${res.status}`);
  return res.json();
}

async function fetchSectionPage(key: string, page: number): Promise<SectionPayload> {
  const res = await fetch(`/api/section/${key}?page=${page}`);
  if (!res.ok) {
    const body = await res.json().catch(() => null);
    throw new Error(body?.message ?? `section/${key}: ${res.status}`);
  }
  const payload: SectionPageResponse = await res.json();
  if (payload.pageSize !== SECTION_PAGE_SIZE) {
    throw new Error(`section/${key}: unexpected page size`);
  }
  return { ...payload, stale: res.headers.get("X-HNTerminal-Stale") === "true" };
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
  const params = useParams<{ section?: string }>();
  const navigate = useNavigate();
  const storage = safeLocalStorage() ?? { getItem: () => null, setItem: () => undefined };
  const pwa = getPwa();
  const [online, setOnline] = createSignal(navigator.onLine);
  const [deferredPrompt, setDeferredPrompt] = createSignal<BeforeInstallPromptEvent | null>(null);
  const [installDismissed, setInstallDismissed] = createSignal(readInstallDismissed(storage));
  const [updateReady, setUpdateReady] = createSignal(false);
  const [detailCached, setDetailCached] = createSignal(false);
  pwa.onNeedRefresh(() => setUpdateReady(true));

  const preference = createThemePreference({ root: document.documentElement, storage });
  const [theme, setTheme] = createSignal<ThemeId>(preference.current);
  const [themePickerOpen, setThemePickerOpen] = createSignal(false);
  const [featureDialogOpen, setFeatureDialogOpen] = createSignal(false);
  const [waitlistOpen, setWaitlistOpen] = createSignal(false);

  const selectTheme = (next: ThemeId) => {
    const prev = theme();
    preference.select(next);
    setTheme(next);
    if (prev !== next) trackThemeChange(prev, next);
  };

  // STUB-HOOK (ticket 04): layout mirror of the theme preference above.
  const layoutPreference = createLayoutPreference({ root: document.documentElement, storage });
  const [layout, setLayout] = createSignal<LayoutId>(layoutPreference.current);
  const [layoutPickerOpen, setLayoutPickerOpen] = createSignal(false);
  const selectLayout = (next: LayoutId) => {
    const prev = layout();
    layoutPreference.select(next);
    setLayout(next);
    if (prev !== next) trackLayoutChange(prev, next);
  };

  const fontPreference = createFontPreference({ root: document.documentElement, storage });
  const [font, setFont] = createSignal<string>(fontPreference.current);
  const [fontPickerOpen, setFontPickerOpen] = createSignal(false);
  const selectFont = (next: string) => {
    const prev = font();
    fontPreference.select(next);
    setFont(fontPreference.current);
    if (prev !== fontPreference.current) trackFontChange(prev, fontPreference.current);
  };

  // Section is the URL path (/top, /ask, …). Unknown segments soft-fallback to /top.
  const section = createMemo((): SectionKey => {
    const raw = params.section;
    return isSectionKey(raw) ? raw : DEFAULT_SECTION;
  });
  const setSection = (key: string) => {
    if (!isSectionKey(key) || key === section()) return;
    navigate(sectionPath(key));
  };
  createEffect(() => {
    const raw = params.section;
    if (raw != null && !isSectionKey(raw)) {
      navigate(sectionPath(DEFAULT_SECTION), { replace: true });
    }
  });
  createEffect(() => {
    const sec = SECTIONS.find((s) => s.key === section());
    document.title = sec ? `HNTerminal — ${sec.label}` : "HNTerminal";
  });
  // Keyboard cursor: which row j/k selection sits on. Reset on section switch,
  // since the list underneath changes.
  const [cursor, setCursor] = createSignal(0);
  // Deepest row the grid viewport has scrolled to, reported by ClassicGrid.
  const [visibleIndex, setVisibleIndex] = createSignal(0);
  const [topics] = createResource(section, fetchTopics);
  const [accumulated, setAccumulated] = createSignal<Story[]>([]);
  const [loadedPages, setLoadedPages] = createSignal(0);
  const [total, setTotal] = createSignal(0);
  const [totalPages, setTotalPages] = createSignal(0);
  const [pageInFlight, setPageInFlight] = createSignal(false);
  const [failedPrefetchPage, setFailedPrefetchPage] = createSignal<number | null>(null);
  const [sectionError, setSectionError] = createSignal<Error | null>(null);
  const [stale, setStale] = createSignal(false);
  let sectionRequest = 0;

  const loadPage = async (key: string, page: number, request: number) => {
    setPageInFlight(true);
    try {
      const result = await fetchSectionPage(key, page);
      if (request !== sectionRequest || key !== section()) return;
      setAccumulated((current) => (page === 0 ? result.stories : appendStories(current, result.stories)));
      setLoadedPages((current) => Math.max(current, result.page + 1));
      setTotal(result.total);
      setTotalPages(result.totalPages);
      if (page === 0) setStale(result.stale);
      if (page > 0) setFailedPrefetchPage(null);
      setSectionError(null);
      if (online()) prefetchUrls([sectionPagePath(key, page)]);
    } catch (err) {
      if (request === sectionRequest && key === section()) {
        if (page === 0) {
          const e = err instanceof Error ? err : new Error(String(err));
          setSectionError(e);
          trackError("section_load", e.message, key);
        } else setFailedPrefetchPage(page);
      }
    } finally {
      if (request === sectionRequest && key === section()) setPageInFlight(false);
    }
  };

  // Only a section change reloads the feed. Analytics reads below must not
  // subscribe this effect to preferences and discard the reader's position.
  createEffect(on(section, (key) => {
    const request = ++sectionRequest;
    setAccumulated([]);
    setLoadedPages(0);
    setTotal(0);
    setTotalPages(0);
    setPageInFlight(false);
    setFailedPrefetchPage(null);
    setSectionError(null);
    setStale(false);
    setVisibleIndex(0);
    void loadPage(key, 0, request);

    const sec = SECTIONS.find((s) => s.key === key);
    if (sec) {
      const props = {
        section_key: sec.key,
        section_label: sec.label,
        layout: layout(),
        theme: theme(),
      };
      trackSectionView(props);
      trackPageView(props);
    }
  }));

  const [topic, setTopic] = createSignal("");
  // Rendered rows plus, when a topic filter is on, where each one sits in the
  // accumulated list — the prefetch threshold is measured in that space.
  const filtered = createMemo(() => {
    const all = accumulated();
    const selected = topic();
    if (!selected) return { rows: all, indices: null as number[] | null };
    const rows: Story[] = [];
    const indices: number[] = [];
    all.forEach((story, index) => {
      if (story.tags?.includes(selected)) {
        rows.push(story);
        indices.push(index);
      }
    });
    return { rows, indices };
  });
  // Column sorting: a client-side lens over the loaded list (see sort.ts).
  // The cursor follows the selected story by id — re-sorting must never lose
  // your place.
  const [sort, setSort] = createSignal<SortState>(null);
  const resortKeepingSelection = (next: SortState) => {
    const currentStory = rows()[cursor()];
    setSort(next);
    const idx = rows().findIndex((s) => s.id === currentStory?.id);
    if (idx >= 0) setCursor(idx);
  };
  const handleSort = (key: SortKey) => resortKeepingSelection(nextSort(sort(), key));
  const handleSortReset = () => resortKeepingSelection(null);

  const rows = createMemo(() => sortStories(filtered().rows, sort()));

  createEffect(() => {
    const key = section();
    const page = loadedPages();
    const loadedCount = accumulated().length;
    if (
      shouldPrefetchNext({
        progress: accumulatedProgress({
          cursor: cursor(),
          lastVisible: visibleIndex(),
          loadedCount,
          filteredIndices: filtered().indices,
        }),
        loadedCount,
        loadedPages: page,
        totalPages: totalPages(),
        inFlight: pageInFlight(),
      }) &&
      failedPrefetchPage() !== page
    ) {
      void loadPage(key, page, sectionRequest);
    }
  });

  // The story whose discussion is open, or null for the grid.
  const [selected, setSelected] = createSignal<Story | null>(null);

  const openItem = (story: Story) => {
    const opened = rememberOpenedItem(storage, story.id);
    if (online()) prefetchUrls(itemApiPaths(opened));
    setDetailCached(false);
    setSelected(story);
    trackStoryOpen({
      story_id: story.id,
      section: section(),
      has_url: !!story.url,
      score: story.score,
      descendants: story.descendants,
      velocity: story.velocity,
      heat: story.heat,
      controversy: story.controversy,
    });
  };

  createEffect(() => {
    if (!selected()) setDetailCached(false);
  });

  const bannerKind = createMemo(() =>
    resolveBanner({
      online: online(),
      upstreamStale: stale(),
      hasCachedContent: accumulated().length > 0 || detailCached(),
      offlineMiss: listOfflineMiss({
        online: online(),
        pageInFlight: pageInFlight(),
        accumulatedLength: accumulated().length,
        sectionError: sectionError() !== null,
        detailCached: detailCached(),
      }),
    }),
  );

  const promptInstall = async () => {
    const prompt = deferredPrompt();
    if (!prompt) return;
    trackPwaInstall("prompted");
    await prompt.prompt();
    try {
      const { outcome } = await prompt.userChoice;
      trackPwaInstall(outcome === "accepted" ? "installed" : "dismissed");
    } catch {
      // userChoice unavailable — still clear the prompt
    }
    setDeferredPrompt(null);
  };

  const dismissInstall = () => {
    trackPwaInstall("dismissed");
    writeInstallDismissed(storage);
    setInstallDismissed(true);
  };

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

  createEffect(() => {
    section();
    setCursor(0);
    setTopic("");
  });

  const [searchActive, setSearchActive] = createSignal(false);
  const [searchQuery, setSearchQuery] = createSignal("");
  const [searchHits, setSearchHits] = createSignal<SearchHit[]>([]);
  const [searchCursor, setSearchCursor] = createSignal(0);
  const [searchLoading, setSearchLoading] = createSignal(false);
  const [searchError, setSearchError] = createSignal<string | null>(null);
  const [cmdValue, setCmdValue] = createSignal("");
  const [cmdStatus, setCmdStatus] = createSignal("");

  createEffect(() => {
    if (!searchActive()) return;
    const q = searchQuery();
    const ctrl = new AbortController();
    setSearchLoading(shouldFetchSearchQuery(q));
    const timer = setTimeout(async () => {
      if (!shouldFetchSearchQuery(q)) {
        setSearchHits([]);
        setSearchError(null);
        setSearchLoading(false);
        return;
      }
      try {
        const res = await fetchSearch(q, 0, ctrl.signal);
        setSearchHits(res.hits);
        setSearchCursor(0);
        setSearchError(null);
        trackSearch(q.length, res.hits.length);
      } catch (err) {
        if (ctrl.signal.aborted) return;
        setSearchHits([]);
        setSearchError(err instanceof Error ? err.message : String(err));
      } finally {
        if (!ctrl.signal.aborted) setSearchLoading(false);
      }
    }, 200);
    onCleanup(() => {
      clearTimeout(timer);
      ctrl.abort();
    });
  });

  let gridHandle: ClassicGridHandle | undefined;
  let searchHandle: SearchResultsHandle | undefined;
  let cmdlineHandle: CommandLineHandle | undefined;

  const focusCmdline = () => cmdlineHandle?.focus();

  const enterSearch = (q: string) => {
    setSearchActive(true);
    setSearchQuery(q);
    setCmdStatus("");
    queueMicrotask(() => cmdlineHandle?.blur());
  };

  const exitSearch = () => {
    setSearchActive(false);
    setSearchQuery("");
    setSearchHits([]);
    setSearchCursor(0);
    setSearchError(null);
    setSearchLoading(false);
    queueMicrotask(() => gridHandle?.focus());
  };

  const cmdlineStatus = createMemo(() => {
    const feedback = cmdStatus();
    if (feedback) return feedback;
    if (searchActive()) {
      const parts = ["search"];
      const q = searchQuery().trim();
      if (q && shouldFetchSearchQuery(q)) {
        parts.push(`${searchHits().length} hits`);
      }
      parts.push("esc exits");
      return parts.join(" · ");
    }
    const parts: string[] = [section()];
    const loaded = accumulated().length;
    const tot = total();
    if (tot > loaded) parts.push(`loaded ${loaded} of ${tot}`);
    return parts.join(" · ");
  });

  const shouldShowCmdStatus = (message: string) =>
    message.includes("\n") || message.includes(":") || message.includes("unknown");

  const handleCmdSubmit = (line: string) => {
    const result = parseAndDispatch(line, {
      section: section(),
      searchActive: searchActive(),
      analyticsEnabled: isAnalyticsEnabled(),
      setAnalyticsOptOut,
      setSection,
      enterSearch,
      exitSearch,
      openThemePicker: () => setThemePickerOpen(true),
      setThemeById: (id) => {
        if (!isThemeId(id)) return false;
        selectTheme(id);
        return true;
      },
      openLayoutPicker: () => setLayoutPickerOpen(true),
      setLayoutById: (id) => {
        if (!isLayoutId(id)) return false;
        selectLayout(id);
        return true;
      },
      openFontPicker: () => setFontPickerOpen(true),
      setFont: (value) => {
        const normalized = normalizeFontValue(value);
        if (!normalized) return null;
        selectFont(normalized);
        return normalized;
      },
    });
    if (result.kind === "noop") return;
    if (result.kind === "status") {
      setCmdStatus(shouldShowCmdStatus(result.message) ? result.message : "");
      if (result.clearPrompt) setCmdValue("");
    }
  };

  const move = (delta: number) =>
    setCursor((c) => {
      const n = rows().length;
      if (n === 0) return 0;
      return Math.max(0, Math.min(n - 1, c + delta));
    });
  const moveSearch = (delta: number) =>
    setSearchCursor((c) => {
      const n = searchHits().length;
      if (n === 0) return 0;
      return Math.max(0, Math.min(n - 1, c + delta));
    });
  const jumpSection = (delta: number) => {
    const i = SECTIONS.findIndex((s) => s.key === section());
    setSection(SECTIONS[(i + delta + SECTIONS.length) % SECTIONS.length].key);
  };

  // Grid-level shortcuts. Inert while the discussion is open — Kobalte's Dialog
  // owns the keyboard then (focus trap + Escape); `c` is Detail's own listener.
  const onKey = (e: KeyboardEvent) => {
    if (selected() || themePickerOpen() || layoutPickerOpen() || fontPickerOpen()) return;
    const target = e.target as HTMLElement | null;
    const inCmdline = target?.classList.contains("cmdline-input") ?? false;
    if (target?.matches("input, textarea, select, [contenteditable=\"true\"]") && !inCmdline) return;

    if (inCmdline) {
      if (e.key === "?") {
        e.preventDefault();
        setCmdStatus(helpText());
        return;
      }
      if (e.key === "Escape") {
        e.preventDefault();
        cmdlineHandle?.blur();
        setCmdStatus("");
        // One Escape always leaves search mode — blurring the input must not
        // strand the user on the results view.
        if (searchActive()) exitSearch();
        return;
      }
      return;
    }

    if (e.key === "/" || e.key === "s" || e.key === ":") {
      e.preventDefault();
      focusCmdline();
      return;
    }

    if (e.key === "?") {
      e.preventDefault();
      setCmdStatus(helpText());
      return;
    }

    if (searchActive()) {
      switch (e.key) {
        case "Escape":
          if (!searchQuery().trim()) exitSearch();
          else exitSearch();
          break;
        case "j":
          moveSearch(1);
          break;
        case "k":
          moveSearch(-1);
          break;
        case "a":
        case "o":
        case "Enter": {
          const hit = searchHits()[searchCursor()];
          if (hit) {
            trackSearchResultOpen(hit.id, searchCursor());
            openItem(hitToStory(hit));
          }
          break;
        }
        case "[":
        case "]":
          break;
        case "t":
          setThemePickerOpen(true);
          break;
        case "L":
          setLayoutPickerOpen(true);
          break;
        case "F":
          setFontPickerOpen(true);
          break;
        default:
          return;
      }
      e.preventDefault();
      return;
    }

    switch (e.key) {
      case "j":
        move(1);
        break;
      case "k":
        move(-1);
        break;
      case "a":
      case "o":
      case "Enter": {
        const s = rows()[cursor()];
        if (s) openItem(s);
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
      case "L":
        setLayoutPickerOpen(true);
        break;
      case "F":
        setFontPickerOpen(true);
        break;
      default:
        return;
    }
    e.preventDefault();
  };
  onMount(() => {
    initAnalytics();

    const onOnline = () => setOnline(true);
    const onOffline = () => setOnline(false);
    const onBeforeInstall = (e: Event) => {
      e.preventDefault();
      setDeferredPrompt(e as BeforeInstallPromptEvent);
    };
    window.addEventListener("online", onOnline);
    window.addEventListener("offline", onOffline);
    window.addEventListener("beforeinstallprompt", onBeforeInstall);
    window.addEventListener("keydown", onKey);
    onCleanup(() => {
      disposeAnalytics();
      window.removeEventListener("online", onOnline);
      window.removeEventListener("offline", onOffline);
      window.removeEventListener("beforeinstallprompt", onBeforeInstall);
      window.removeEventListener("keydown", onKey);
    });
  });

  return (
    <main class="app" style={{ "--row-h": `${ROW_H}px` }}>
      <header class="topbar">
        <span class="brand" aria-label="Hacker News Terminal">
          <span class="brand-mark" aria-hidden="true">
            <BrandMark />
          </span>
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
                onClick={() => {
                // Clicking a tab expresses intent to browse; search mode must
                // not keep the results view pinned over it.
                if (searchActive()) exitSearch();
                setSection(s.key);
              }}
              >
                {s.label}
              </button>
            )}
          </For>
        </nav>
        <button type="button" class="waitlist-btn" onClick={() => setWaitlistOpen(true)}>
          Join waitlist
        </button>
        <div class="switcher-group">
          <LayoutPicker
            open={layoutPickerOpen()}
            current={layout()}
            onOpenChange={setLayoutPickerOpen}
            onSelect={selectLayout}
          />
          <FontPicker
            open={fontPickerOpen()}
            current={font()}
            onOpenChange={setFontPickerOpen}
            onSelect={selectFont}
          />
          <ThemePicker
            open={themePickerOpen()}
            current={theme()}
            onOpenChange={setThemePickerOpen}
            onSelect={selectTheme}
          />
        </div>
      </header>
      <nav class="topics" aria-label="Filter by topic">
        <button
          class="topic"
          classList={{ active: topic() === "" }}
          onClick={() => {
            setTopic("");
            trackTopicFilter(section(), "");
          }}
        >
          all
        </button>
        <For each={topics() ?? []}>
          {(t) => (
            <button
              class="topic"
              classList={{ active: topic() === t.tag }}
              onClick={() => {
                setTopic(t.tag);
                trackTopicFilter(section(), t.tag);
              }}
            >
              {t.tag} {t.count}
            </button>
          )}
        </For>
      </nav>

      <div class="status-slot">
        <Show when={shouldShowInstall({ deferredPrompt: !!deferredPrompt(), dismissed: installDismissed() })}>
          <p class="msg pwa-install" role="status">
            Install HNTerminal?{" "}
            <button type="button" class="linkish" onClick={() => void promptInstall()}>
              Install
            </button>
            {" · "}
            <button type="button" class="linkish" onClick={dismissInstall}>
              Not now
            </button>
          </p>
        </Show>
        <Show when={updateReady()}>
          <p class="msg pwa-update" role="status">
            Update available —{" "}
            <button
              type="button"
              class="linkish"
              onClick={() => {
                trackPwaUpdate("reloaded");
                pwa.update();
                setUpdateReady(false);
              }}
            >
              reload
            </button>
          </p>
        </Show>
        <Show when={!searchActive() && bannerMessage(bannerKind())}>
          {(msg) => (
            <p
              class="msg"
              classList={{
                stale: bannerKind() === "upstream-stale",
                offline: bannerKind() === "offline-cached" || bannerKind() === "offline-miss",
              }}
              role="status"
            >
              {msg()}
            </p>
          )}
        </Show>
        <Show when={!searchActive() && sectionError() && bannerKind() !== "offline-miss"}>
          <p class="msg">Failed to load: {String(sectionError())}</p>
        </Show>
        <Show when={!searchActive() && pageInFlight() && accumulated().length === 0}>
          <p class="msg">Loading…</p>
        </Show>
        <Show when={!searchActive() && !pageInFlight() && !sectionError() && rows().length === 0}>
          <p class="msg">No stories in this section.</p>
        </Show>
      </div>

      <Show
        when={searchActive()}
        fallback={
          (() => {
            const ActiveLayout = findLayout(layout()).component;
            return (
              <ActiveLayout
                rows={rows()}
                cursor={cursor()}
                onCursor={setCursor}
                onOpen={openItem}
                isNew={isNew}
                onVisibleIndex={setVisibleIndex}
                sectionKey={section()}
                onRequestFeature={() => setFeatureDialogOpen(true)}
                sort={sort()}
                onSort={handleSort}
                onSortReset={handleSortReset}
                onReady={(handle) => {
                  gridHandle = handle;
                }}
              />
            );
          })()
        }
      >
        <SearchResults
          hits={searchHits()}
          cursor={searchCursor()}
          onCursor={setSearchCursor}
          onOpen={(hit) => openItem(hitToStory(hit))}
          loading={searchLoading()}
          error={searchError()}
          onReady={(handle) => {
            searchHandle = handle;
          }}
        />
      </Show>

      <CommandLine
        status={cmdlineStatus()}
        value={cmdValue()}
        onValue={setCmdValue}
        onSubmit={handleCmdSubmit}
        onReady={(handle) => {
          cmdlineHandle = handle;
        }}
      />

      <FeatureRequestDialog
        open={featureDialogOpen()}
        onOpenChange={setFeatureDialogOpen}
        context={{ section: section(), layout: layout(), theme: theme() }}
      />

      <WaitlistDialog open={waitlistOpen()} onOpenChange={setWaitlistOpen} />

      <Show when={selected()}>
        {(s) => (
          <Detail
            story={s()}
            onDetailLoaded={() => setDetailCached(true)}
            onStatus={setCmdStatus}
            onClose={() => {
              setSelected(null);
              if (searchActive()) searchHandle?.focus();
              else gridHandle?.focus();
            }}
          />
        )}
      </Show>
    </main>
  );
}

function openExternal(url: string, storyId?: number) {
  try {
    const domain = storyId ? new URL(url).hostname : "";
    if (storyId) trackStoryOpenExternal(storyId, domain);
  } catch {
    // ignore unparseable urls
  }
  // noopener only: the referrer (origin-only cross-site) lets target sites
  // attribute their traffic to hnterminal.com.
  window.open(url, "_blank", "noopener");
}

function Detail(props: {
  story: Story;
  onClose: () => void;
  onStatus: (message: string) => void;
  onDetailLoaded?: () => void;
}) {
  const [detail] = createResource(() => props.story.id, fetchItem);
  createEffect(() => {
    if (detail()) props.onDetailLoaded?.();
  });
  createEffect(() => {
    const err = detail.error;
    if (err) trackError("detail_load", String(err));
  });
  const writeClient = createHnWriteClient(detectTransport());
  const [username, setUsername] = createSignal<string | null>(null);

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
                target="_blank"
                rel="noopener"
                onClick={() => {
                  const url = props.story.url;
                  if (!url) return;
                  try {
                    trackStoryOpenExternal(props.story.id, new URL(url).hostname);
                  } catch {
                    // unparseable url — still open it
                  }
                }}
              >
                {props.story.title}
              </Dialog.Title>
              <Dialog.CloseButton class="close" aria-label="Close">
                ×
              </Dialog.CloseButton>
            </div>
            <Show when={WRITE_FEATURE_ENABLED}>
          <WriteBar
            itemId={props.story.id}
            onStatus={props.onStatus}
            onSession={(state) => {
              setUsername(state.kind === "connected" ? state.username : null);
            }}
          />
        </Show>

            <Show when={detail()}>
              {(d) => (
                <>
                  <ThreadMeta detail={d()} />
                  <div class="thread">
                    <For each={d().comments}>
                      {(c) => (
                        <CommentNode
                          c={c}
                          username={username()}
                          writeClient={writeClient}
                          onStatus={props.onStatus}
                        />
                      )}
                    </For>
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

function CommentNode(props: {
  c: Comment;
  username: string | null;
  writeClient: ReturnType<typeof createHnWriteClient>;
  onStatus: (message: string) => void;
}) {
  const [collapsed, setCollapsed] = createSignal(false);
  const [pending, setPending] = createSignal(false);
  const [replyOpen, setReplyOpen] = createSignal(false);
  const [editOpen, setEditOpen] = createSignal(false);
  const kids = () => props.c.children ?? [];
  const hidden = () => shape([props.c]).count - 1;
  const showOwnActions = () => props.username !== null && props.username === props.c.by;

  const act = async (
    op: "reply" | "editComment" | "deleteComment",
    payload: Record<string, unknown>,
    deepLinkUrl: string,
  ) => {
    if (pending()) return;
    setPending(true);
    try {
      const result = await runWriteAction({
        client: props.writeClient,
        op,
        payload,
        deepLinkUrl,
        openExternal,
      });
      props.onStatus(result.message);
    } finally {
      setPending(false);
    }
  };

  return (
    <div class="comment">
      <div class="chead">
        <button
          class="toggle"
          aria-expanded={collapsed() ? "false" : "true"}
          onClick={() => {
            const next = !collapsed();
            setCollapsed(next);
            trackCommentCollapse(next ? "collapse" : "expand");
          }}
        >
          {collapsed() ? "+" : "−"}
        </button>
        <span class="cby">{props.c.by}</span>
        <span class="cage muted">{fmtAge(props.c.time)}</span>
        <Show when={WRITE_FEATURE_ENABLED}>
          <button
            type="button"
            class="write-act"
            disabled={pending()}
            onClick={() => setReplyOpen((open) => !open)}
          >
            {replyOpen() ? "hide reply" : "reply"}
          </button>
          <Show when={showOwnActions()}>
            <button
              type="button"
              class="write-act"
              disabled={pending()}
              onClick={() => setEditOpen((open) => !open)}
            >
              {editOpen() ? "hide edit" : "edit"}
            </button>
            <button
              type="button"
              class="write-act"
              disabled={pending()}
              onClick={() =>
                act("deleteComment", { itemId: props.c.id }, hnDeleteConfirmUrl(props.c.id))
              }
            >
              delete
            </button>
          </Show>
        </Show>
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
        <Show when={replyOpen() && WRITE_FEATURE_ENABLED}>
          <ReplyForm
            parentId={props.c.id}
            client={props.writeClient}
            onStatus={props.onStatus}
            onClose={() => setReplyOpen(false)}
          />
        </Show>
        <Show when={editOpen() && WRITE_FEATURE_ENABLED}>
          <EditForm
            itemId={props.c.id}
            initialHtml={props.c.text}
            client={props.writeClient}
            onStatus={props.onStatus}
            onClose={() => setEditOpen(false)}
          />
        </Show>
        <Show when={kids().length > 0}>
          <div class="ckids">
            <For each={kids()}>
              {(k) => (
                <CommentNode
                  c={k}
                  username={props.username}
                  writeClient={props.writeClient}
                  onStatus={props.onStatus}
                />
              )}
            </For>
          </div>
        </Show>
      </Show>
    </div>
  );
}
