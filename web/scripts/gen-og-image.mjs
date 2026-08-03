import { chromium } from "@playwright/test";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const out = resolve(root, "public/og-image.png");

const html = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8" />
<style>
  html, body { margin: 0; padding: 0; }
  body {
    width: 1200px;
    height: 630px;
    box-sizing: border-box;
    padding: 36px 56px 30px;
    background: #030712;
    color: #FFFDF5;
    font-family: -apple-system, "Segoe UI", system-ui, sans-serif;
    display: flex;
    flex-direction: column;
  }
  .top { display: flex; align-items: center; gap: 14px; }
  .mark {
    width: 36px; height: 36px;
    display: grid; place-items: center;
    color: #FF3B1F;
    border: 2px solid #FF3B1F;
    font-weight: 700; font-size: 22px;
  }
  .brand { font-weight: 700; font-size: 30px; letter-spacing: 0.5px; }
  .url { margin-left: auto; color: #7891AD; font-size: 20px; }
  .rule { height: 1px; background: #2A6E9D; margin: 22px 0 4px; }
  .row {
    height: 60px;
    display: flex; align-items: center; gap: 18px;
    border-bottom: 1px solid #14283c;
    font-size: 23px;
    white-space: nowrap;
  }
  .rank { color: #7891AD; width: 44px; }
  .title { color: #FFFDF5; }
  .dom { color: #36E7FF; font-size: 19px; margin-left: 4px; }
  .meta { margin-left: auto; color: #7891AD; font-size: 19px; }
  .meta b { color: #FFFDF5; font-weight: 600; }
  .status {
    margin-top: auto;
    display: flex; align-items: center; gap: 28px;
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 18px;
    color: #7891AD;
  }
  .vel { color: #FFE66A; }
  .con { color: #FF55BD; }
</style>
</head>
<body>
  <div class="top">
    <span class="mark">▸</span>
    <span class="brand">HNTerminal</span>
    <span class="url">hnterminal.com</span>
  </div>
  <div class="rule"></div>
  <div class="row"><span class="rank">01</span><span class="title">Boring tech is more profitable than AI</span><span class="dom">stripe.com</span><span class="meta"><b>342</b> pts &middot; 187 c</span></div>
  <div class="row"><span class="rank">02</span><span class="title">Rust in the Linux kernel: the 2026 report</span><span class="dom">kernel.org</span><span class="meta"><b>518</b> pts &middot; 204 c</span></div>
  <div class="row"><span class="rank">03</span><span class="title">The case for a four-day work week</span><span class="dom">medium.com</span><span class="meta"><b>96</b> pts &middot; 31 c</span></div>
  <div class="row"><span class="rank">04</span><span class="title">How Postgres index bloat kills latency</span><span class="dom">scalingdb.dev</span><span class="meta"><b>277</b> pts &middot; 58 c</span></div>
  <div class="row"><span class="rank">05</span><span class="title">Show HN: A terminal reader for Hacker News</span><span class="dom">hnterminal.com</span><span class="meta"><b>412</b> pts &middot; 122 c</span></div>
  <div class="row"><span class="rank">06</span><span class="title">Ask HN: What books changed how you build?</span><span class="dom">news.ycombinator.com</span><span class="meta"><b>88</b> pts &middot; 64 c</span></div>
  <div class="row"><span class="rank">07</span><span class="title">WebAssembly on the edge, for real this time</span><span class="dom">edgeconf.io</span><span class="meta"><b>305</b> pts &middot; 141 c</span></div>
  <div class="status">
    <span>▸ /top &middot; 214 stories</span>
    <span class="vel">velocity ███▓▒░</span>
    <span class="con">controversy ▓▓░░░</span>
  </div>
</body>
</html>`;

const browser = await chromium.launch();
try {
  const page = await browser.newPage({ viewport: { width: 1200, height: 630 }, deviceScaleFactor: 1 });
  await page.setContent(html);
  await page.screenshot({ path: out, type: "png" });
} finally {
  await browser.close();
}
console.log(`wrote ${out}`);
