const HN_BASE = "https://news.ycombinator.com";

export function hnItemUrl(id: number): string {
  return `${HN_BASE}/item?id=${id}`;
}

export function hnReplyUrl(id: number): string {
  return `${HN_BASE}/reply?id=${id}`;
}

export function hnSubmitUrl(): string {
  return `${HN_BASE}/submit`;
}

export function hnEditUrl(id: number): string {
  return `${HN_BASE}/edit?id=${id}`;
}

export function hnDeleteConfirmUrl(id: number): string {
  return `${HN_BASE}/delete-confirm?id=${id}`;
}

export function hnLoginUrl(): string {
  return `${HN_BASE}/login`;
}
