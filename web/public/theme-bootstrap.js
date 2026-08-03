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
})();
