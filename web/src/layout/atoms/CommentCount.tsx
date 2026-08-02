export function CommentCount(props: { value: number; onOpen: () => void }) {
  return (
    <button
      class="num cmt"
      type="button"
      title="Open comments"
      aria-label={`Open comments (${props.value})`}
      onClick={(e) => {
        e.stopPropagation();
        props.onOpen();
      }}
    >
      {props.value}
    </button>
  );
}
