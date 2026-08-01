// Points/hour, shown only once it's meaningful. ▲ marks upward movement.
export function fmtVel(v: number): string {
  return v >= 0.5 ? `${Math.round(v)}▲` : "";
}

export function fmtAge(unixSeconds: number): string {
  const s = Math.max(0, Date.now() / 1000 - unixSeconds);
  if (s < 3600) return `${Math.floor(s / 60)}m`;
  if (s < 86400) return `${Math.floor(s / 3600)}h`;
  return `${Math.floor(s / 86400)}d`;
}

export function hostname(url?: string): string {
  if (!url) return "";
  try {
    return new URL(url).hostname.replace(/^www\./, "");
  } catch {
    return "";
  }
}

// Score weight (0–1) drives the row heat gutter width.
export function weight(score: number): number {
  return Math.min(1, Math.log10(Math.max(1, score)) / 3);
}

const BLOG_HOSTS = [
  "substack.com",
  "medium.com",
  "wordpress.com",
  "blogspot.com",
  "dev.to",
  "ghost.io",
  "hashnode.dev",
];

export function domainCategory(domain: string): string {
  if (!domain) return "";
  if (domain === "github.com" || domain === "gitlab.com" || domain.endsWith(".github.io"))
    return "code";
  if (domain.endsWith(".blog") || BLOG_HOSTS.some((h) => domain === h || domain.endsWith("." + h)))
    return "blog";
  return "commercial";
}
