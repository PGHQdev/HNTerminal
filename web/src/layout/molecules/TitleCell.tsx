import { For, Show } from "solid-js";
import { ClusterBadge } from "../atoms/ClusterBadge";
import { NewDot } from "../atoms/NewDot";
import { StoryTag } from "../atoms/StoryTag";

export function TitleCell(props: {
  title: string;
  href: string;
  isNew: boolean;
  tags?: string[];
  clusterSize?: number;
}) {
  return (
    <span class="title-cell">
      <Show when={props.isNew}>
        <NewDot />
      </Show>
      <a class="title" href={props.href}>
        {props.title}
      </a>
      <For each={props.tags ?? []}>{(tag) => <StoryTag label={tag} />}</For>
      <Show when={(props.clusterSize ?? 0) > 1}>
        <ClusterBadge size={props.clusterSize!} />
      </Show>
    </span>
  );
}
