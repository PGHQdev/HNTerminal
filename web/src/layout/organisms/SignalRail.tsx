import { For, Show } from "solid-js";
import { fmtVel } from "../format";
import { RisingItem } from "../molecules/RisingItem";
import {
  selectBreakout,
  selectControversy,
  selectDomainMovers,
  selectUnansweredAsks,
  type DomainMover,
} from "../railSelectors";
import { RISING_MIN_COUNT, selectRising } from "../rising";
import { openSupport } from "../../support/kofi";
import type { Story } from "../types";

/**
 * Signal rail — the second-column zone (CONTEXT.md "Zoning"). Each section
 * is a different read over the same loaded rows: rising by heat, breakout by
 * percentile+age, controversy by comments-per-point, domains by frequency.
 * Unanswered asks appears only when the rows carry Ask items (Ask section).
 */
export function SignalRail(props: {
  rows: Story[];
  sectionKey: string;
  cursorId: number | undefined;
  onSelectStory: (story: Story) => void;
  onRequestFeature: () => void;
}) {
  const rising = () => selectRising(props.rows);
  // Rising stays gated at RISING_MIN_COUNT like the old rail: a one-item
  // section reads as broken. Other sections gate on > 0 — presence IS signal.
  const showRising = () => rising().length >= RISING_MIN_COUNT;
  const breakout = () => selectBreakout(props.rows);
  const controversy = () => selectControversy(props.rows);
  const domains = () => selectDomainMovers(props.rows);
  const asks = () => (props.sectionKey === "ask" ? selectUnansweredAsks(props.rows) : []);

  return (
    <aside class="rising-rail" aria-label="Signals">
      <Show when={showRising()}>
        <h2 class="rising-heading">rising</h2>
        <div class="rising-list">
          <For each={rising()}>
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
      </Show>

      <Show when={breakout().length > 0}>
        <h2 class="rising-heading">breakout</h2>
        <div class="rising-list">
          <For each={breakout()}>
            {(story) => (
              <RisingItem
                title={story.title}
                velocityLabel={`p${story.percentile}`}
                selected={story.id === props.cursorId}
                onSelect={() => props.onSelectStory(story)}
              />
            )}
          </For>
        </div>
      </Show>

      <Show when={controversy().length > 0}>
        <h2 class="rising-heading">controversy</h2>
        <div class="rising-list">
          <For each={controversy()}>
            {(story) => (
              <RisingItem
                title={story.title}
                velocityLabel={`${story.descendants}c/${story.score}p`}
                selected={story.id === props.cursorId}
                onSelect={() => props.onSelectStory(story)}
              />
            )}
          </For>
        </div>
      </Show>

      <Show when={asks().length > 0}>
        <h2 class="rising-heading">unanswered asks</h2>
        <div class="rising-list">
          <For each={asks()}>
            {(story) => (
              <RisingItem
                title={story.title}
                velocityLabel={`${story.score}p${story.descendants}c`}
                selected={story.id === props.cursorId}
                onSelect={() => props.onSelectStory(story)}
              />
            )}
          </For>
        </div>
      </Show>

      <Show when={domains().length > 0}>
        <h2 class="rising-heading">domains</h2>
        <div class="rising-list">
          <For each={domains()}>
            {(d: DomainMover) => (
              <div class="rail-domain" title={d.domain}>
                <span class="rail-domain-name">{d.domain}</span>
                <span class="rail-domain-count" aria-hidden="true">×{d.count}</span>
              </div>
            )}
          </For>
        </div>
      </Show>

      <div class="rail-actions">
        <button type="button" class="rail-action" onClick={() => props.onRequestFeature()}>
          Request a feature
        </button>
        <button type="button" class="rail-action" onClick={() => openSupport()}>
          Support me
        </button>
      </div>
    </aside>
  );
}
