export function RisingItem(props: {
  title: string;
  velocityLabel: string;
  selected: boolean;
  onSelect: () => void;
}) {
  return (
    <button
      type="button"
      class="rising-item"
      classList={{ selected: props.selected }}
      title={props.title}
      onClick={() => props.onSelect()}
    >
      <span class="rising-title">{props.title}</span>
      <span class="rising-vel" aria-hidden="true">{props.velocityLabel}</span>
    </button>
  );
}
