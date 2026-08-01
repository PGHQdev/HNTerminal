export function CommentCount(props: { value: number; onOpen: () => void }) {
  return (
    <button class="num cmt" title="Open discussion" onClick={() => props.onOpen()}>
      {props.value}
    </button>
  );
}
