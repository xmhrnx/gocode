// Drives only the isolated Chromium instance and extension used by this
// integration test. CDP uses inherited pipes, not a listening debug port.
import { spawn } from "node:child_process";
import { once } from "node:events";
import { setTimeout as delay } from "node:timers/promises";

const [chromium, profile, dist, bridgePort] = process.argv.slice(2);
const args = [
  "--headless=new", "--no-first-run", "--disable-background-networking", "--disable-dev-shm-usage",
  "--remote-debugging-pipe", "--enable-unsafe-extension-debugging", "--user-data-dir=" + profile, "about:blank",
];
if (process.env.GOCODE_TEST_CHROMIUM_NO_SANDBOX === "1") args.unshift("--no-sandbox");
const browser = spawn(chromium, args, {
  stdio: ["ignore", "ignore", "inherit", "pipe", "pipe"],
  env: { ...process.env, XDG_CONFIG_HOME: profile, XDG_CACHE_HOME: profile },
});

const exited = once(browser, "exit");
let id = 0;
let buffer = "";
const pending = new Map();
browser.stdio[4].setEncoding("utf8");
browser.stdio[4].on("data", (chunk) => {
  buffer += chunk;
  for (let end; (end = buffer.indexOf("\0")) >= 0;) {
    const obj = JSON.parse(buffer.slice(0, end));
    buffer = buffer.slice(end + 1);
    const ready = pending.get(obj.id);
    if (!ready) continue;
    pending.delete(obj.id);
    obj.error ? ready.reject(new Error(obj.error.message)) : ready.resolve(obj.result);
  }
});
function fail(error) {
  for (const ready of pending.values()) ready.reject(error);
  pending.clear();
}
browser.on("error", fail);
browser.on("exit", (code) => fail(new Error("Chromium exited: " + code)));
browser.stdio[3].on("error", fail);
function call(method, params = {}, sessionId) {
  const n = ++id;
  return new Promise((resolve, reject) => {
    pending.set(n, { resolve, reject });
    browser.stdio[3].write(JSON.stringify({ id: n, method, params, sessionId }) + "\0");
  });
}

async function until(probe, reason) {
  for (let i = 0; i < 50; i++) {
    const value = await probe();
    if (value) return value;
    await delay(100);
  }
  throw new Error(reason);
}

try {
  const { id: extensionId } = await call("Extensions.loadUnpacked", { path: dist });
  const { targetId } = await call("Target.createTarget", { url: `chrome-extension://${extensionId}/popup.html` });
  const { sessionId } = await call("Target.attachToTarget", { targetId, flatten: true });
  await until(async () => {
    const r = await call("Runtime.evaluate", { expression: "Boolean(globalThis.chrome?.runtime?.sendMessage)" }, sessionId);
    return r.result.value === true;
  }, "Extension popup not ready");
  for (const message of [{ type: "setPort", port: Number(bridgePort) }, { type: "open" }]) {
    const r = await call("Runtime.evaluate", {
      expression: "chrome.runtime.sendMessage(" + JSON.stringify(message) + ")",
      awaitPromise: true, returnByValue: true,
    }, sessionId);
    if (r.exceptionDetails || r.result.value?.failed) {
      throw new Error(JSON.stringify(r.exceptionDetails ?? r.result.value));
    }
  }
  console.log("READY");
  process.stdin.resume();
  await new Promise((resolve) => {
    process.stdin.once("end", resolve);
    browser.once("exit", resolve);
  });
} finally {
  browser.kill("SIGTERM");
  await exited;
}
