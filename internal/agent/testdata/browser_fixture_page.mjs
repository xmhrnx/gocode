// Runs the production extension command handlers with a small Chrome API
// test double backed by a real local Chromium page. No extension is installed.
import { spawn } from "node:child_process";
import { createInterface } from "node:readline";
import { pathToFileURL } from "node:url";
import { once } from "node:events";
import { setTimeout as delay } from "node:timers/promises";

const [chromium, profile, dist, origin] = process.argv.slice(2);
const args = [
  "--headless=new", "--no-first-run", "--disable-background-networking", "--disable-dev-shm-usage",
  "--remote-debugging-pipe", "--user-data-dir=" + profile, "about:blank",
];
if (process.env.GOCODE_TEST_CHROMIUM_NO_SANDBOX === "1") args.unshift("--no-sandbox");
const child = spawn(chromium, args, {
  stdio: ["ignore", "ignore", "inherit", "pipe", "pipe"],
  env: { ...process.env, XDG_CONFIG_HOME: profile, XDG_CACHE_HOME: profile },
});
const exited = once(child, "exit");
let n = 0;
let buffer = "";
const pending = new Map();
child.stdio[4].setEncoding("utf8");
child.stdio[4].on("data", (data) => {
  buffer += data;
  for (let end; (end = buffer.indexOf("\0")) >= 0;) {
    const message = JSON.parse(buffer.slice(0, end));
    buffer = buffer.slice(end + 1);
    const reply = pending.get(message.id);
    if (!reply) continue;
    pending.delete(message.id);
    if (message.error) reply.reject(new Error(message.error.message));
    else reply.resolve(message.result);
  }
});
function fail(error) {
  for (const reply of pending.values()) reply.reject(error);
  pending.clear();
}
child.on("error", fail);
child.on("exit", (code) => fail(new Error("Chromium exited: " + code)));
child.stdio[3].on("error", fail);
function call(method, params = {}, sessionId) {
  const id = ++n;
  return new Promise((resolve, reject) => {
    pending.set(id, { resolve, reject });
    child.stdio[3].write(JSON.stringify({ method, params, sessionId, id }) + "\0");
  });
}
const viewport = { width: 900, height: 650 };
const tab = { id: 1, active: true, windowId: 1, url: "about:blank", status: "complete" };
const store = {};
function event() {
  const listeners = new Set();
  return {
    addListener: (f) => listeners.add(f),
    removeListener: (f) => listeners.delete(f),
    emit: (...args) => listeners.forEach((f) => f(...args)),
  };
}
try {
  const { targetId } = await call("Target.createTarget", { url: "about:blank" });
  const { sessionId } = await call("Target.attachToTarget", { targetId, flatten: true });
  const cdp = (method, params) => call(method, params, sessionId);
  await cdp("Page.enable");
  await cdp("Emulation.setDeviceMetricsOverride", { ...viewport, deviceScaleFactor: 1, mobile: false });
  const onUpdated = event();
  globalThis.chrome = {
    storage: { session: {
      get: async (key) => ({ [key]: store[key] }),
      set: async (values) => Object.assign(store, values),
    }},
    action: { setBadgeText: async () => {}, setBadgeBackgroundColor: async () => {} },
    tabs: {
      get: async (id) => {
        if (id !== tab.id) throw new Error("Unknown fixture tab");
        return { ...tab };
      },
      create: async () => ({ ...tab }),
      update: async (id, change) => {
        if (new URL(change.url).origin !== origin) throw new Error("Only the local fixture is reachable");
        Object.assign(tab, { url: change.url, status: "loading" });
        onUpdated.emit(id, { status: "loading", url: change.url });
        await cdp("Page.navigate", { url: change.url });
        for (let i = 0; i < 50; i++) {
          try {
            const { result } = await cdp("Runtime.evaluate", {
              expression: "({ready: document.readyState, origin: location.origin, title: document.title})",
              returnByValue: true,
            });
            if (result.value?.origin === origin && result.value?.ready === "complete") {
              tab.title = result.value.title;
              break;
            }
          } catch {}
          await delay(30);
        }
        tab.status = "complete";
        onUpdated.emit(id, { status: "complete" });
      },
      onActivated: event(), onRemoved: event(), onUpdated,
      captureVisibleTab: async (_, options) => {
        const { data } = await cdp("Page.captureScreenshot", { format: "jpeg", quality: options.quality });
        return "data:image/jpeg;base64," + data;
      },
    },
    scripting: { executeScript: async ({ func, args }) => {
      const { result, exceptionDetails } = await cdp("Runtime.evaluate", {
        expression: `(${func.toString()})(...${JSON.stringify(args)})`, awaitPromise: true, returnByValue: true,
      });
      if (exceptionDetails) throw new Error(exceptionDetails.exception?.description ?? exceptionDetails.text);
      return [{ result: result.value }];
    }},
  };
  // The fixture viewport is already below the resize cap. Use the exact
  // Chromium JPEG, and assert the handler does not ask us to resize it.
  globalThis.createImageBitmap = async (blob) => ({ ...viewport, blob, close() {} });
  globalThis.OffscreenCanvas = class {
    constructor(width, height) {
      if (width !== viewport.width || height !== viewport.height) throw new Error("Unexpected fixture resize");
    }
    getContext() { return { drawImage: (image) => { this.blob = image.blob; } }; }
    async convertToBlob() { return this.blob; }
  };
  const { runCommand } = await import(pathToFileURL(dist + "/commands.js"));
  console.log("READY");
  for await (const line of createInterface({ input: process.stdin })) {
    const { id, method, params } = JSON.parse(line);
    try {
      const result = await runCommand({ ...params, action: method });
      console.log(JSON.stringify({ id, result }));
    } catch (error) {
      console.log(JSON.stringify({ id, error: String(error?.message ?? error) }));
    }
  }
} finally {
  child.kill("SIGTERM");
  await exited;
}
