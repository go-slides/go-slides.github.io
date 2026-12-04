// canvas.cjs <url> <shots-dir>: the design mode in headless Chrome. An image of the
// deck is selected in the preview by a click, its east handle is dragged with the
// mouse, and on release the Markdown must have gained a size option, the preview
// must show the image at that size after its re-render, and one Undo must give the
// text back. During the drag the worker is not asked for anything: the source and
// the digest stay as they were until the release. A locked image (a template's)
// is not tested here: the Go tests cover it. Screenshot: <shots-dir>/canvas.png.
const path = require("node:path");
const puppeteer = require("puppeteer-core");

const [url, shots] = process.argv.slice(2);
const chrome = process.env.CHROME || "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const fail = (m) => { console.log("FAIL " + m); process.exit(1); };

const SVG = '<svg xmlns="http://www.w3.org/2000/svg" width="240" height="120"><rect width="240" height="120" fill="#c33"/></svg>';
const IMG = "data:image/svg+xml;base64," + Buffer.from(SVG).toString("base64");
const DECK = `---\nslides: true\ntheme: default\n---\n\n# Design\n\n![dog](${IMG})\n`;

(async () => {
  const b = await puppeteer.launch({ executablePath: chrome, headless: "new", args: ["--no-sandbox"] });
  const ctx = await b.createBrowserContext();
  const page = await ctx.newPage();
  page.on("pageerror", (e) => fail("pageerror: " + e.message));
  await page.setViewport({ width: 1920, height: 1080, deviceScaleFactor: 1 });
  await page.goto(url, { waitUntil: "networkidle0" });
  await page.waitForFunction("window.goSlidesReady===true", { timeout: 60000 });
  const dbg = () => page.evaluate(() => goSlidesDebug());
  const settle = () => page.waitForFunction(() => !goSlidesDebug().busy, { timeout: 30000 });
  await page.evaluate((s) => goSlidesSetSource(s), DECK);
  await page.waitForFunction(() => !goSlidesDebug().busy && goSlidesDebug().source.includes("![dog]"), { timeout: 30000 });
  await page.evaluate(() => goSlidesSetDesign(true, 0));
  await page.waitForFunction(() => { const d = goSlidesDebug().design; return d && d.on && d.images && d.images.length === 1; }, { timeout: 30000 });
  await sleep(500);

  const frameEl = await page.$("#slides-preview");
  const frame = await frameEl.contentFrame();
  const origin = async () => { const r = await frameEl.boundingBox(); return [r.x, r.y]; };
  const imgBox = () => frame.evaluate(() => { const r = document.querySelector("#go-slides-preview img").getBoundingClientRect(); return [r.left, r.top, r.width, r.height]; });

  // select the image by a click
  const [ox, oy] = await origin();
  let [ix, iy, iw, ih] = await imgBox();
  if (!(iw > 10)) fail(`the image has no size in the preview: ${iw}x${ih}`);
  await page.mouse.click(ox + ix + iw / 2, oy + iy + ih / 2);
  // the overlay's id carries a per-document token, so it is found by its prefix
  await frame.waitForSelector('[id^="gs-"] [data-handle=e]', { timeout: 10000 });
  if (!(await frame.$('[id^="gs-"] [data-selection]'))) fail("no selection outline");

  // drag the east handle 80 px to the right (a slide pixel is a preview pixel / k)
  const before = await dbg();
  const hr = await frame.evaluate(() => { const r = document.querySelector('[id^="gs-"] [data-handle=e]').getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; });
  await page.mouse.move(ox + hr[0], oy + hr[1]);
  await page.mouse.down();
  await page.mouse.move(ox + hr[0] + 40, oy + hr[1], { steps: 4 });
  await page.mouse.move(ox + hr[0] + 80, oy + hr[1], { steps: 4 });
  // mid-drag: the image follows at once, the text and the digest do not move
  const mid = await dbg();
  const [, , mw] = await imgBox();
  if (!(mw > iw + 20)) fail(`the ghost did not follow the pointer: ${iw} -> ${mw}`);
  if (mid.source !== before.source || mid.design.digest !== before.design.digest) fail("the text or the digest moved during the drag");
  await page.screenshot({ path: path.join(shots, "canvas-drag.png") });
  await page.mouse.up();

  // release: one plan, the text gains a size, the preview re-renders at it
  await page.waitForFunction((s) => goSlidesDebug().source !== s, { timeout: 15000 }, before.source);
  await settle();
  const after = await dbg();
  const m = /!\[dog (?:w:(\d+)|h:(\d+))[^\]]*\]\(/.exec(after.source);
  if (!m) fail(`the source did not gain a size: ${JSON.stringify(after.source)}`);
  if (after.design.digest === before.design.digest) fail("the digest did not change with the text");
  await sleep(600);
  const [, , fw] = await imgBox();
  if (!(fw > iw + 20)) fail(`the preview did not follow the text: ${iw} -> ${fw}`);
  // the preview is drawn at a scale k of the slide (the text says slide pixels):
  // the image ends where the pointer let go, and the text says the same width at k
  if (Math.abs(fw - (iw + 80)) > 3) fail(`the preview shows ${fw}px, the pointer let go at ${iw + 80}px`);
  if (m[1] && !(fw / +m[1] > 0.2 && fw / +m[1] < 1.5)) fail(`the preview shows ${fw}px, the text says w:${m[1]}`);
  await page.screenshot({ path: path.join(shots, "canvas.png") });

  // one Undo gives the text back
  const [cx, cy] = await page.evaluate(() => goSlidesCaretPixel(6, 2));
  await page.mouse.click(cx, cy);
  await page.keyboard.down("Control");
  await page.keyboard.press("KeyZ");
  await page.keyboard.up("Control");
  await sleep(300);
  await settle();
  if ((await dbg()).source !== before.source) fail(`one Undo did not restore the text: ${JSON.stringify((await dbg()).source)}`);

  await b.close();
  console.log(`CANVAS_OK\nresize by drag: ${iw.toFixed(0)}px -> ${fw.toFixed(0)}px, text "${m[0]}", one Undo restores it`);
})();
