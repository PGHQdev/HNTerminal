(() => {
  const fallback = "akihabara";
  const valid = new Set([
    "akihabara", "kanagawa-wave", "sakura", "matcha", "ronin",
    "ibm-blue", "monokai", "vt100", "amber-crt", "solarized-dark",
    "classic",
  ]);
  let theme = fallback;
  try {
    const stored = localStorage.getItem("hnterminal:theme");
    theme = stored && valid.has(stored) ? stored : fallback;
  } catch {}
  document.documentElement.dataset.theme = theme;

  // Font, same deal: applied before first paint so a mono/custom preference
  // doesn't flash sans. Stacks mirror src/font/fonts.ts.
  const monoStack = 'ui-monospace, "Cascadia Code", "SF Mono", Menlo, Consolas, monospace';
  const stacks = {
    sans: '-apple-system, "Segoe UI", system-ui, sans-serif',
    mono: monoStack,
  };
  try {
    const font = localStorage.getItem("hnterminal:font");
    if (font && font !== "sans") {
      const root = document.documentElement;
      if (stacks[font]) {
        root.dataset.font = font;
        root.style.setProperty("--app-font", stacks[font]);
      } else {
        root.dataset.font = "custom";
        root.style.setProperty("--app-font", '"' + font.replace(/["';:{}()<>\\/]/g, "") + '", ' + monoStack);
      }
    }
  } catch {}
})();
