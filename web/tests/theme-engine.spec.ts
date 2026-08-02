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
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ stories, page: 0, pageSize: 100, total: stories.length, totalPages: 1, hasMore: false }),
    }),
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
  await page.route("**/api/topics/*", (route) =>
    route.fulfill({ status: 200, contentType: "application/json", body: "[]" }),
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

test("still renders when the localStorage getter throws", async ({ page }) => {
  await page.addInitScript(() => {
    Object.defineProperty(window, "localStorage", { configurable: true, get: () => { throw new Error("blocked"); } });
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
  // Click the rank cell — the title is an external link and a row click would navigate away.
  await target.locator(".rank").click();
  const before = await page.locator(".scroll").evaluate((element) => element.scrollTop);
  await page.keyboard.press("t");
  await page.getByRole("radio", { name: /Sakura/ }).click();
  await expect(page.getByRole("tab", { name: "Ask" })).toHaveAttribute("aria-selected", "true");
  await expect(page.locator(".row[aria-selected='true']")).toContainText("Theme engine story 23");
  const after = await page.locator(".scroll").evaluate((element) => element.scrollTop);
  expect(Math.abs(after - before)).toBeLessThanOrEqual(1);
});

test("heat uses an opaque gutter meter without changing row backgrounds", async ({ page }) => {
  await page.goto("/");
  await page.evaluate(() => { document.documentElement.dataset.theme = "akihabara"; });
  await page.keyboard.press("j");
  const rendered = await page.locator(".row").first().evaluate((row) => {
    const style = getComputedStyle(row);
    const meter = getComputedStyle(row, "::before");
    return {
      background: style.backgroundColor,
      meterBackground: meter.backgroundColor,
      meterPosition: meter.position,
      meterWidth: meter.width,
    };
  });
  expect(rendered.background).toBe("rgb(3, 7, 18)");
  expect(rendered.meterBackground).toMatch(/^color\(srgb /);
  expect(rendered.meterPosition).toBe("absolute");
  expect(Number.parseFloat(rendered.meterWidth)).toBeGreaterThan(0);
  expect(Number.parseFloat(rendered.meterWidth)).toBeLessThanOrEqual(14);

  const selected = await page.locator(".row.selected").evaluate((row) => {
    const style = getComputedStyle(row);
    const meter = getComputedStyle(row, "::before");
    return { background: style.backgroundColor, meterBackground: meter.backgroundColor, cursor: style.boxShadow };
  });
  expect(selected.background).toBe("rgb(79, 22, 21)");
  expect(selected.meterBackground).toBe("rgb(255, 253, 245)");
  expect(selected.cursor).toContain("rgb(255, 253, 245)");
});

test("Classic uses the locked brand treatment", async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("hnterminal:theme", "classic"));
  await page.goto("/");
  const masthead = await page.locator(".topbar").evaluate((el) => getComputedStyle(el).backgroundColor);
  const mark = await page.locator(".brand-mark").evaluate((el) => ({
    color: getComputedStyle(el).color,
    border: getComputedStyle(el).borderTopColor,
  }));
  const wordmark = await page.locator(".brand-wordmark").evaluate((el) => getComputedStyle(el).color);
  expect(masthead).toBe("rgb(255, 102, 0)");
  expect(mark).toEqual({ color: "rgb(255, 255, 255)", border: "rgb(255, 255, 255)" });
  expect(wordmark).toBe("rgb(36, 22, 13)");
});

test("Classic inactive tabs stay readable on the orange masthead", async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("hnterminal:theme", "classic"));
  await page.goto("/");
  const colors = await page.locator(".topbar").evaluate((topbar) => {
    const tab = topbar.querySelector(".tab:not(.active)")!;
    return {
      foreground: getComputedStyle(tab).color,
      background: getComputedStyle(topbar).backgroundColor,
    };
  });
  expect(contrast(colors.foreground, colors.background)).toBeGreaterThanOrEqual(4.5);
});

test("Kanagawa loads readable pixel artwork and keeps selection opaque", async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("hnterminal:theme", "kanagawa-wave"));
  await page.goto("/");
  const artwork = await page.locator(".app").evaluate((el) => {
    const style = getComputedStyle(el);
    return { image: style.backgroundImage, size: style.backgroundSize };
  });
  expect(artwork.image).toMatch(/kanagawa-wave\.png/);
  expect(artwork.size).toBe("cover");
  const rowBackground = await page.locator(".row:not(.selected)").first().evaluate((el) => getComputedStyle(el).backgroundColor);
  expect(rowBackground).toBe("rgba(0, 0, 0, 0)");
  const selectedBackground = await page.locator(".row.selected").evaluate((el) => getComputedStyle(el).backgroundColor);
  expect(selectedBackground).toBe("rgb(12, 50, 111)");

  const minimumContrast = await page.evaluate(async () => {
    const image = new Image();
    image.src = "/themes/kanagawa-wave.png";
    await image.decode();
    const canvas = document.createElement("canvas");
    canvas.width = image.naturalWidth;
    canvas.height = image.naturalHeight;
    const context = canvas.getContext("2d")!;
    context.drawImage(image, 0, 0);
    const pixels = context.getImageData(0, 0, canvas.width, canvas.height).data;
    const linear = (value: number) => {
      const channel = value / 255;
      return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
    };
    const lum = (r: number, g: number, b: number) =>
      0.2126 * linear(r) + 0.7152 * linear(g) + 0.0722 * linear(b);
    const foreground = lum(7, 31, 70);
    let minimum = Infinity;
    for (let index = 0; index < pixels.length; index += 4) {
      const background = lum(pixels[index], pixels[index + 1], pixels[index + 2]);
      minimum = Math.min(minimum, (Math.max(foreground, background) + 0.05) / (Math.min(foreground, background) + 0.05));
    }
    return minimum;
  });
  expect(minimumContrast).toBeGreaterThanOrEqual(4.5);
});

test("Kanagawa screen-composited artwork keeps row signals readable", async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("hnterminal:theme", "kanagawa-wave"));
  await page.goto("/");
  await expect(page.locator(".app")).toHaveCSS("background-blend-mode", "screen");
  const minimums = await page.evaluate(async () => {
    const image = new Image();
    image.src = "/themes/kanagawa-wave.png";
    await image.decode();
    const canvas = document.createElement("canvas");
    canvas.width = image.naturalWidth;
    canvas.height = image.naturalHeight;
    const context = canvas.getContext("2d")!;
    context.drawImage(image, 0, 0);
    const pixels = context.getImageData(0, 0, canvas.width, canvas.height).data;
    const linear = (value: number) => { const channel = value / 255; return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4; };
    const lum = (rgb: number[]) => rgb.reduce((sum, value, index) => sum + [0.2126, 0.7152, 0.0722][index] * linear(value), 0);
    const screen = (a: number, b: number) => 255 - ((255 - a) * (255 - b)) / 255;
    const background = [248, 252, 253];
    const colors = { fg: [7, 31, 70], muted: [71, 103, 126], link: [0, 92, 168], velocity: [138, 67, 0], controversy: [168, 21, 60], rule: [62, 119, 151], meter: [47, 112, 151] };
    return Object.fromEntries(Object.entries(colors).map(([name, foreground]) => {
      let minimum = Infinity;
      for (let index = 0; index < pixels.length; index += 4) {
        const composited = [screen(pixels[index], background[0]), screen(pixels[index + 1], background[1]), screen(pixels[index + 2], background[2])];
        const pair = [lum(foreground), lum(composited)].sort((a, b) => b - a);
        minimum = Math.min(minimum, (pair[0] + 0.05) / (pair[1] + 0.05));
      }
      return [name, minimum];
    }));
  });
  for (const token of ["fg", "muted", "link", "velocity", "controversy"] as const) expect(minimums[token], token).toBeGreaterThanOrEqual(4.5);
  for (const token of ["rule", "meter"] as const) expect(minimums[token], token).toBeGreaterThanOrEqual(3);
});

test("Akihabara keeps its glow scoped to the mark and focused trigger", async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("hnterminal:theme", "akihabara"));
  await page.goto("/");
  const glow = await page.evaluate(() => {
    const mark = document.querySelector(".brand-mark")!;
    const trigger = document.querySelector(".theme-trigger") as HTMLElement;
    trigger.focus();
    return {
      markTextShadow: getComputedStyle(mark).textShadow,
      triggerBoxShadow: getComputedStyle(trigger).boxShadow,
    };
  });
  expect(glow.markTextShadow).not.toBe("none");
  expect(glow.triggerBoxShadow).not.toBe("none");
});

test("narrow masthead keeps brand on one line and theme trigger in viewport", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.addInitScript(() => localStorage.setItem("hnterminal:theme", "classic"));
  await page.goto("/");
  const geometry = await page.evaluate(() => {
    const brand = document.querySelector(".brand")!.getBoundingClientRect();
    const trigger = document.querySelector(".theme-trigger")!.getBoundingClientRect();
    const topbar = document.querySelector(".topbar")!.getBoundingClientRect();
    return {
      brandHeight: brand.height,
      triggerRight: trigger.right,
      topbarHeight: topbar.height,
      viewportWidth: window.innerWidth,
    };
  });
  expect(geometry.brandHeight).toBeLessThanOrEqual(24);
  expect(geometry.triggerRight).toBeLessThanOrEqual(geometry.viewportWidth);
  expect(geometry.topbarHeight).toBeLessThan(70);
});

const THEME_CONTRACT = [
  {
    id: "akihabara",
    tokens: {
      "--theme-bg": "#030712", "--theme-surface": "#030712", "--theme-fg": "#FFFDF5", "--theme-muted": "#7891AD", "--theme-rule": "#2A6E9D",
      "--theme-link": "#36E7FF", "--theme-focus": "#FF3B1F", "--theme-selection": "#4F1615", "--theme-selection-fg": "#FFFDF5", "--theme-heat-hsl": "8 100% 56%",
      "--theme-velocity": "#FFE66A", "--theme-controversy": "#FF55BD", "--theme-domain-code": "#36E7FF", "--theme-domain-blog": "#A6FF6A", "--theme-stale": "#FFE66A",
      "--theme-overlay": "rgb(0 0 0 / .72)", "--theme-brand-bg": "#030712", "--theme-brand-mark": "#FF3B1F", "--theme-brand-wordmark": "#FFFDF5", "--theme-artwork": "none",
    },
  },
  {
    id: "kanagawa-wave",
    tokens: {
      "--theme-bg": "#DCEEF4", "--theme-surface": "#F8FCFD", "--theme-fg": "#071F46", "--theme-muted": "#47677E", "--theme-rule": "#3E7797",
      "--theme-link": "#005CA8", "--theme-focus": "#005CA8", "--theme-selection": "#0C326F", "--theme-selection-fg": "#FFFFFF", "--theme-heat-hsl": "199 84% 65%",
      "--theme-velocity": "#8A4300", "--theme-controversy": "#A8153C", "--theme-domain-code": "#005CA8", "--theme-domain-blog": "#285F65", "--theme-stale": "#8A4300",
      "--theme-overlay": "rgb(7 31 70 / .55)", "--theme-brand-bg": "#DCEEF4", "--theme-brand-mark": "#005CA8", "--theme-brand-wordmark": "#071F46", "--theme-artwork": "url('/themes/kanagawa-wave.png')",
    },
  },
  {
    id: "sakura",
    tokens: {
      "--theme-bg": "#FFF7FA", "--theme-surface": "#FFF7FA", "--theme-fg": "#351927", "--theme-muted": "#8C6071", "--theme-rule": "#AF8495",
      "--theme-link": "#006B8F", "--theme-focus": "#9D174D", "--theme-selection": "#9D174D", "--theme-selection-fg": "#FFFFFF", "--theme-heat-hsl": "336 74% 52%",
      "--theme-velocity": "#A74B00", "--theme-controversy": "#BE123C", "--theme-domain-code": "#6941C6", "--theme-domain-blog": "#006B8F", "--theme-stale": "#A74B00",
      "--theme-overlay": "rgb(53 25 39 / .50)", "--theme-brand-bg": "#FFF7FA", "--theme-brand-mark": "#9D174D", "--theme-brand-wordmark": "#351927", "--theme-artwork": "none",
    },
  },
  {
    id: "matcha",
    tokens: {
      "--theme-bg": "#F4F1DF", "--theme-surface": "#F4F1DF", "--theme-fg": "#27351F", "--theme-muted": "#65725A", "--theme-rule": "#819070",
      "--theme-link": "#285F65", "--theme-focus": "#476B35", "--theme-selection": "#476B35", "--theme-selection-fg": "#FFFFFF", "--theme-heat-hsl": "95 34% 31%",
      "--theme-velocity": "#955600", "--theme-controversy": "#9D3434", "--theme-domain-code": "#285F65", "--theme-domain-blog": "#476B35", "--theme-stale": "#955600",
      "--theme-overlay": "rgb(39 53 31 / .50)", "--theme-brand-bg": "#F4F1DF", "--theme-brand-mark": "#476B35", "--theme-brand-wordmark": "#27351F", "--theme-artwork": "none",
    },
  },
  {
    id: "ronin",
    tokens: {
      "--theme-bg": "#0B0C0E", "--theme-surface": "#0B0C0E", "--theme-fg": "#DDD7CB", "--theme-muted": "#7C7973", "--theme-rule": "#5F5F5F",
      "--theme-link": "#9DB6CD", "--theme-focus": "#C23B3F", "--theme-selection": "#4A181C", "--theme-selection-fg": "#DDD7CB", "--theme-heat-hsl": "358 52% 49%",
      "--theme-velocity": "#C69B4B", "--theme-controversy": "#E34B4F", "--theme-domain-code": "#9DB6CD", "--theme-domain-blog": "#B3AE79", "--theme-stale": "#C69B4B",
      "--theme-overlay": "rgb(0 0 0 / .74)", "--theme-brand-bg": "#0B0C0E", "--theme-brand-mark": "#C23B3F", "--theme-brand-wordmark": "#DDD7CB", "--theme-artwork": "none",
    },
  },
  {
    id: "ibm-blue",
    tokens: {
      "--theme-bg": "#061955", "--theme-surface": "#061955", "--theme-fg": "#F2F6FF", "--theme-muted": "#7CA4DF", "--theme-rule": "#3A74CF",
      "--theme-link": "#9FDFFF", "--theme-focus": "#62E9FF", "--theme-selection": "#145BAB", "--theme-selection-fg": "#F2F6FF", "--theme-heat-hsl": "211 79% 37%",
      "--theme-velocity": "#5AF3FF", "--theme-controversy": "#FF6F7D", "--theme-domain-code": "#62E9FF", "--theme-domain-blog": "#B8F1FF", "--theme-stale": "#FFE66A",
      "--theme-overlay": "rgb(0 6 35 / .72)", "--theme-brand-bg": "#061955", "--theme-brand-mark": "#62E9FF", "--theme-brand-wordmark": "#F2F6FF", "--theme-artwork": "none",
    },
  },
  {
    id: "monokai",
    tokens: {
      "--theme-bg": "#272822", "--theme-surface": "#272822", "--theme-fg": "#F8F8F2", "--theme-muted": "#928F7F", "--theme-rule": "#71726A",
      "--theme-link": "#66D9EF", "--theme-focus": "#66D9EF", "--theme-selection": "#3E3D32", "--theme-selection-fg": "#F8F8F2", "--theme-heat-hsl": "80 76% 53%",
      "--theme-velocity": "#E6DB74", "--theme-controversy": "#F94A88", "--theme-domain-code": "#66D9EF", "--theme-domain-blog": "#A6E22E", "--theme-stale": "#E6DB74",
      "--theme-overlay": "rgb(0 0 0 / .68)", "--theme-brand-bg": "#272822", "--theme-brand-mark": "#A6E22E", "--theme-brand-wordmark": "#F8F8F2", "--theme-artwork": "none",
    },
  },
  {
    id: "vt100",
    tokens: {
      "--theme-bg": "#030303", "--theme-surface": "#030303", "--theme-fg": "#E8EADF", "--theme-muted": "#7E8179", "--theme-rule": "#60635D",
      "--theme-link": "#D8DAD2", "--theme-focus": "#FFFFFF", "--theme-selection": "#E8EADF", "--theme-selection-fg": "#030303", "--theme-heat-hsl": "67 11% 90%",
      "--theme-velocity": "#FFFFFF", "--theme-controversy": "#FFFFFF", "--theme-domain-code": "#E8EADF", "--theme-domain-blog": "#E8EADF", "--theme-stale": "#FFFFFF",
      "--theme-overlay": "rgb(0 0 0 / .78)", "--theme-brand-bg": "#030303", "--theme-brand-mark": "#E8EADF", "--theme-brand-wordmark": "#E8EADF", "--theme-artwork": "none",
    },
  },
  {
    id: "amber-crt",
    tokens: {
      "--theme-bg": "#110A01", "--theme-surface": "#110A01", "--theme-fg": "#FFB43B", "--theme-muted": "#9F7029", "--theme-rule": "#7F5517",
      "--theme-link": "#FFC65E", "--theme-focus": "#FFD27B", "--theme-selection": "#4A2E05", "--theme-selection-fg": "#FFB43B", "--theme-heat-hsl": "38 100% 62%",
      "--theme-velocity": "#FFF0A3", "--theme-controversy": "#FFF0A3", "--theme-domain-code": "#FFC65E", "--theme-domain-blog": "#FFB43B", "--theme-stale": "#FFF0A3",
      "--theme-overlay": "rgb(0 0 0 / .78)", "--theme-brand-bg": "#110A01", "--theme-brand-mark": "#FFD27B", "--theme-brand-wordmark": "#FFB43B", "--theme-artwork": "none",
    },
  },
  {
    id: "solarized-dark",
    tokens: {
      "--theme-bg": "#002B36", "--theme-surface": "#002B36", "--theme-fg": "#93A1A1", "--theme-muted": "#839496", "--theme-rule": "#56757A",
      "--theme-link": "#2AA198", "--theme-focus": "#268BD2", "--theme-selection": "#073E49", "--theme-selection-fg": "#FDF6E3", "--theme-heat-hsl": "205 69% 49%",
      "--theme-velocity": "#B58900", "--theme-controversy": "#F25F5C", "--theme-domain-code": "#3B9DDD", "--theme-domain-blog": "#2AA198", "--theme-stale": "#B58900",
      "--theme-overlay": "rgb(0 24 30 / .76)", "--theme-brand-bg": "#002B36", "--theme-brand-mark": "#268BD2", "--theme-brand-wordmark": "#93A1A1", "--theme-artwork": "none",
    },
  },
  {
    id: "classic",
    tokens: {
      "--theme-bg": "#F6F6EF", "--theme-surface": "#F6F6EF", "--theme-fg": "#000000", "--theme-muted": "#707070", "--theme-rule": "#8E8E85",
      "--theme-link": "#000000", "--theme-focus": "#24160D", "--theme-selection": "#FF6600", "--theme-selection-fg": "#000000", "--theme-heat-hsl": "24 100% 50%",
      "--theme-velocity": "#984000", "--theme-controversy": "#9D001B", "--theme-domain-code": "#000000", "--theme-domain-blog": "#386B2F", "--theme-stale": "#984000",
      "--theme-overlay": "rgb(0 0 0 / .42)", "--theme-brand-bg": "#FF6600", "--theme-brand-mark": "#FFFFFF", "--theme-brand-wordmark": "#24160D", "--theme-artwork": "none",
    },
  },
] as const;

// Browsers serialize custom properties differently from source CSS
// (url quotes dropped, trailing zeros in alpha stripped). Compare normalized forms.
function normalizeToken(value: string): string {
  return value
    .trim()
    .replace(/url\(\s*['"]([^'"\)]+)['"]\s*\)/gi, "url($1)")
    .replace(/\/\s*(0?\.\d+)/g, (_match, frac: string) => {
      const normalized = String(parseFloat(frac.startsWith(".") ? `0${frac}` : frac)).replace(/^0/, "");
      return `/ ${normalized}`;
    });
}

test("every theme selector exposes the exact 20-token semantic contract", async ({ page }) => {
  await page.goto("/");
  const contractNames = Object.keys(THEME_CONTRACT[0].tokens);
  const authored = await page.locator("html").evaluate((root, payload) => {
    const { ids, names } = payload;
    const rules = Array.from(document.styleSheets).flatMap((sheet) => {
      try {
        return Array.from(sheet.cssRules);
      } catch {
        return [];
      }
    });
    return Object.fromEntries(ids.map((id) => {
      const selector = `:root[data-theme="${id}"]`;
      const rule = rules.find((candidate) => candidate instanceof CSSStyleRule && candidate.selectorText.split(",").some((value) => value.trim() === selector)) as CSSStyleRule | undefined;
      return [id, { found: !!rule, declared: rule ? names.filter((name) => rule.style.getPropertyValue(name).trim() !== "") : [] }];
    }));
  }, { ids: THEME_CONTRACT.map((theme) => theme.id), names: contractNames });
  for (const theme of THEME_CONTRACT) {
    expect(authored[theme.id].found, `${theme.id} authored selector`).toBe(true);
    expect(authored[theme.id].declared, `${theme.id} authored token declarations`).toEqual(contractNames);
  }
  for (const theme of THEME_CONTRACT) {
    await page.evaluate((id) => { document.documentElement.dataset.theme = id; }, theme.id);
    const actual = await page.locator("html").evaluate((root, names) => {
      const style = getComputedStyle(root);
      return Object.fromEntries(names.map((name) => [name, style.getPropertyValue(name).trim()]));
    }, Object.keys(theme.tokens));
    expect(Object.keys(actual), `${theme.id} token count`).toHaveLength(20);
    for (const [name, expected] of Object.entries(theme.tokens)) {
      expect(normalizeToken(actual[name]), `${theme.id} ${name}`).toBe(normalizeToken(expected));
    }
  }
});

function colorChannels(color: string) {
  if (color.startsWith("#")) {
    const hex = color.slice(1);
    const full = hex.length === 3 ? [...hex].map((value) => value + value).join("") : hex;
    return [0, 2, 4].map((index) => Number.parseInt(full.slice(index, index + 2), 16));
  }
  const channels = color.match(/[\d.]+/g)!.slice(0, 3).map(Number);
  return color.startsWith("color(srgb") ? channels.map((value) => value <= 1 ? value * 255 : value) : channels;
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

test("opaque heat meters meet the non-text contrast contract for every theme", async ({ page }) => {
  await page.goto("/");
  for (const theme of THEME_CONTRACT) {
    await page.evaluate((id) => { document.documentElement.dataset.theme = id; }, theme.id);
    const colors = await page.locator(".row:not(.selected)").first().evaluate((row) => {
      const style = getComputedStyle(row);
      return { background: style.backgroundColor, meter: getComputedStyle(row, "::before").backgroundColor };
    });
    expect(contrast(colors.meter, colors.background), `${theme.id} heat meter`).toBeGreaterThanOrEqual(3);
  }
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
