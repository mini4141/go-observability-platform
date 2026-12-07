// Usage: node capture.mjs <outdir> <name>=<url> ...   Takes full-page screenshots with the system Edge/Chrome.
import { chromium } from "playwright-core";
import { existsSync, mkdirSync } from "node:fs";

const [outdir, ...shots] = process.argv.slice(2);
const candidates = [
  "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
  "C:/Program Files/Google/Chrome/Application/chrome.exe",
  "/usr/bin/google-chrome",
  "/usr/bin/chromium",
];
const executablePath = candidates.find(existsSync);
if (!executablePath) throw new Error("no Edge or Chrome found");
mkdirSync(outdir, { recursive: true });
const browser = await chromium.launch({ executablePath, headless: true });
const page = await browser.newPage({ bypassCSP: true, viewport: { width: 1500, height: 1000 } });
for (const s of shots) {
  const i = s.indexOf("=");
  const name = s.slice(0, i), url = s.slice(i + 1);
  await page.goto(url, { waitUntil: "networkidle", timeout: 60000 });
  await page.waitForTimeout(Number(process.env.SETTLE_MS ?? 6000));
  await page.screenshot({ path: `${outdir}/${name}.png`, fullPage: true });
  console.log(`saved ${outdir}/${name}.png`);
}
await browser.close();
