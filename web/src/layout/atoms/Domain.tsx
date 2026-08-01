import { Show } from "solid-js";

export function Domain(props: { host: string; category: string }) {
  return (
    <span class="domain muted" classList={{ [`cat-${props.category}`]: !!props.category }}>
      <Show when={props.host}>
        <img
          class="favicon"
          src={`/api/favicon/${props.host}`}
          alt=""
          loading="lazy"
          onError={(e) => (e.currentTarget.style.display = "none")}
        />
      </Show>
      {props.host}
    </span>
  );
}
