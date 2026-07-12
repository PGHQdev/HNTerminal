import { createResource, For, Show } from "solid-js";

type Story = {
  id: number;
  title: string;
  url?: string;
  score: number;
  descendants: number;
  by: string;
  time: number;
  type: string;
};

async function fetchTop(): Promise<Story[]> {
  const res = await fetch("/api/section/top");
  if (!res.ok) throw new Error(`section/top: ${res.status}`);
  return res.json();
}

export function App() {
  const [stories] = createResource(fetchTop);

  return (
    <main>
      <h1>Dense HN Reader</h1>
      <Show when={stories.error}>
        <p>Failed to load: {String(stories.error)}</p>
      </Show>
      <Show when={stories.loading}>
        <p>Loading…</p>
      </Show>
      <ol>
        <For each={stories()}>
          {(s) => (
            <li>
              <a href={s.url ?? `https://news.ycombinator.com/item?id=${s.id}`}>
                {s.title}
              </a>{" "}
              — {s.score} points, {s.descendants} comments, by {s.by}
            </li>
          )}
        </For>
      </ol>
    </main>
  );
}
