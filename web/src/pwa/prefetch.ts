export function sectionPagePath(key: string, page: number): string {
  return `/api/section/${key}?page=${page}`;
}

export function prefetchUrls(urls: string[]): void {
  for (const url of urls) {
    void fetch(url, { credentials: "same-origin" }).catch(() => {});
  }
}
