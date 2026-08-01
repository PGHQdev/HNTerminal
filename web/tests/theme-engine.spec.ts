import { expect, test } from "@playwright/test";

const stories = Array.from({ length: 120 }, (_, index) => ({
  id: 5000 - index,
  title: `Theme engine story ${index + 1}`,
  url: `https://example.com/story-${index + 1}`,
  score: 900 - index,
  descendants: 20 + index,
  by: `user${index}`,
  time: 1_800_000_000 - index * 60,
  type: "story",
  velocity: 12,
  heat: 0.8,
  controversy: index === 2 ? 1.2 : 0.2,
}));

test.beforeEach(async ({ page }) => {
  await page.route("**/api/section/*", (route) =>
    route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(stories) }),
  );
  await page.route("**/api/item/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        id: 5000, title: "Theme engine story 1", url: "https://example.com/story-1",
        points: 900, by: "user0", author: { id: "user0", created: 1_700_000_000, karma: 100 },
        controversy: 0.2,
        comments: [{ id: 6000, by: "reply", text: "Hello", time: 1_800_000_000, children: [] }],
      }),
    }),
  );
  await page.route("**/api/favicon/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "image/svg+xml",
      body: '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>',
    }),
  );
});

test("applies a valid saved theme during boot", async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("hnterminal:theme", "ibm-blue"));
  await page.goto("/");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "ibm-blue");
  await expect(page.locator(".row").first()).toBeVisible();
});

test("falls back to Akihabara for an invalid saved theme", async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("hnterminal:theme", "matrix"));
  await page.goto("/");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "akihabara");
});

test("still renders when storage access throws", async ({ page }) => {
  await page.addInitScript(() => {
    Storage.prototype.getItem = () => { throw new Error("blocked"); };
    Storage.prototype.setItem = () => { throw new Error("blocked"); };
  });
  await page.goto("/");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "akihabara");
  await expect(page.locator(".row").first()).toBeVisible();
});

test("lists all themes in three named groups", async ({ page }) => {
  await page.goto("/");
  await page.keyboard.press("t");
  await expect(page.getByRole("dialog", { name: "Choose theme" })).toBeVisible();
  await expect(page.getByRole("group", { name: "Japan" }).getByRole("radio")).toHaveCount(5);
  await expect(page.getByRole("group", { name: "Classic Terminal" }).getByRole("radio")).toHaveCount(5);
  await expect(page.getByRole("group", { name: "Hacker News" }).getByRole("radio")).toHaveCount(1);
  await expect(page.getByRole("radio", { name: /Akihabara/ })).toHaveAttribute("aria-checked", "true");
});

test("selects with the keyboard, persists, and restores trigger focus", async ({ page }) => {
  await page.goto("/");
  await page.keyboard.press("t");
  await page.getByRole("radio", { name: /IBM Blue/ }).focus();
  await page.keyboard.press("Enter");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "ibm-blue");
  await expect(page.getByRole("button", { name: /Theme: IBM Blue/ })).toBeFocused();
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "ibm-blue");
});

test("Escape closes without applying a focused option", async ({ page }) => {
  await page.goto("/");
  await page.keyboard.press("t");
  await page.getByRole("radio", { name: /^Classic\b/ }).focus();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog", { name: "Choose theme" })).toBeHidden();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "akihabara");
});

test("arrow keys wrap through options and Enter confirms", async ({ page }) => {
  await page.goto("/");
  await page.keyboard.press("t");
  await expect(page.getByRole("radio", { name: /^Akihabara\b/ })).toBeFocused();
  await page.keyboard.press("ArrowUp");
  await expect(page.getByRole("radio", { name: /^Classic\b/ })).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(page.getByRole("radio", { name: /^Akihabara\b/ })).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(page.getByRole("radio", { name: /^Kanagawa Wave\b/ })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "kanagawa-wave");
});

test("theme shortcut is inert while a story detail owns the keyboard", async ({ page }) => {
  await page.goto("/");
  await page.locator(".cmt").first().click();
  await expect(page.locator(".detail")).toBeVisible();
  await page.keyboard.press("t");
  await expect(page.getByRole("dialog", { name: "Choose theme" })).toBeHidden();
  await expect(page.locator(".detail")).toBeVisible();
});

test("theme changes preserve section, cursor, and scroll position", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("tab", { name: "Ask" }).click();
  await page.locator(".scroll").evaluate((element) => { element.scrollTop = 440; });
  const target = page.getByRole("option").filter({ hasText: "Theme engine story 23" });
  await expect(target).toBeVisible();
  await target.click();
  const before = await page.locator(".scroll").evaluate((element) => element.scrollTop);
  await page.keyboard.press("t");
  await page.getByRole("radio", { name: /Sakura/ }).click();
  await expect(page.getByRole("tab", { name: "Ask" })).toHaveAttribute("aria-selected", "true");
  await expect(page.locator(".row[aria-selected='true']")).toContainText("Theme engine story 23");
  const after = await page.locator(".scroll").evaluate((element) => element.scrollTop);
  expect(Math.abs(after - before)).toBeLessThanOrEqual(1);
});

function colorChannels(color: string) {
  if (color.startsWith("#")) {
    const hex = color.slice(1);
    const full = hex.length === 3 ? [...hex].map((value) => value + value).join("") : hex;
    return [0, 2, 4].map((index) => Number.parseInt(full.slice(index, index + 2), 16));
  }
  return color.match(/[\d.]+/g)!.slice(0, 3).map(Number);
}

function luminance(color: string) {
  const channels = colorChannels(color).map((value) => {
    const channel = value / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * channels[0] + 0.7152 * channels[1] + 0.0722 * channels[2];
}

function contrast(a: string, b: string) {
  const [lighter, darker] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (lighter + 0.05) / (darker + 0.05);
}

test("contrast helper parses authored hex and RGB colors", () => {
  expect(contrast("#000", "rgb(255 255 255)")).toBe(21);
});

test("all themes satisfy the semantic contrast contract", async ({ page }) => {
  await page.goto("/");
  const ids = [
    "akihabara", "kanagawa-wave", "sakura", "matcha", "ronin",
    "ibm-blue", "monokai", "vt100", "amber-crt", "solarized-dark", "classic",
  ];
  for (const id of ids) {
    await page.evaluate((theme) => { document.documentElement.dataset.theme = theme; }, id);
    const colors = await page.locator("html").evaluate((root) => {
      const style = getComputedStyle(root);
      const read = (name: string) => style.getPropertyValue(name).trim();
      return {
        bg: read("--theme-bg"), surface: read("--theme-surface"),
        fg: read("--theme-fg"), muted: read("--theme-muted"),
        rule: read("--theme-rule"), focus: read("--theme-focus"), link: read("--theme-link"),
        velocity: read("--theme-velocity"), controversy: read("--theme-controversy"),
        domainCode: read("--theme-domain-code"), domainBlog: read("--theme-domain-blog"),
        stale: read("--theme-stale"),
        selection: read("--theme-selection"), selectionFg: read("--theme-selection-fg"),
      };
    });
    for (const token of ["fg", "muted", "link", "velocity", "controversy", "domainCode", "domainBlog", "stale"] as const) {
      expect(contrast(colors[token], colors.bg), `${id} ${token} on background`).toBeGreaterThanOrEqual(4.5);
      expect(contrast(colors[token], colors.surface), `${id} ${token} on surface`).toBeGreaterThanOrEqual(4.5);
    }
    for (const token of ["rule", "focus"] as const) {
      expect(contrast(colors[token], colors.bg), `${id} ${token} on background`).toBeGreaterThanOrEqual(3);
      expect(contrast(colors[token], colors.surface), `${id} ${token} on surface`).toBeGreaterThanOrEqual(3);
    }
    expect(contrast(colors.selectionFg, colors.selection), `${id} selection`).toBeGreaterThanOrEqual(4.5);
  }
});
