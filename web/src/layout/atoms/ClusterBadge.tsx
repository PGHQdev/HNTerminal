export function ClusterBadge(props: { size: number }) {
  return (
    <span class="cluster" title={`${props.size} near-duplicate submissions`}>
      ×{props.size}
    </span>
  );
}
