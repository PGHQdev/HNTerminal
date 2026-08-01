import { For } from "solid-js";
import { fmtVel } from "../format";
import { RisingItem } from "../molecules/RisingItem";
import type { Story } from "../types";

export function RisingRail(props: {
  items: Story[];
  cursorId: number | undefined;
  onSelectStory: (story: Story) => void;
}) {
  return (
    <aside class="rising-rail" aria-label="Rising">
      <h2 class="rising-heading">rising</h2>
      <div class="rising-list">
        <For each={props.items}>
          {(story) => (
            <RisingItem
              title={story.title}
              velocityLabel={fmtVel(story.velocity)}
              selected={story.id === props.cursorId}
              onSelect={() => props.onSelectStory(story)}
            />
          )}
        </For>
      </div>
    </aside>
  );
}
