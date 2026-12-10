// Capture only the requested, currently active shared HTTP(S) tab.
// captureVisibleTab itself targets a window, not an individual tab.
import { sharedTabIds } from "./state.js";

const MAX_SIZE = 512 * 1024;
const MAX_SIDE = 1280;

export async function captureSharedViewport(tab: chrome.tabs.Tab): Promise<string> {
  if (tab.id === undefined || !tab.url || !/^https?:\/\//.test(tab.url)) {
    throw new Error("Screenshots require a shared HTTP or HTTPS tab.");
  }
  const id = tab.id;
  const windowId = tab.windowId;
  const url = tab.url;
  let changed = false;
  const activated = (info: chrome.tabs.TabActiveInfo) => {
    if (info.windowId === windowId && info.tabId !== id) changed = true;
  };
  const updated = (tabId: number, info: chrome.tabs.TabChangeInfo) => {
    if (tabId === id && (info.url !== undefined || info.status === "loading")) changed = true;
  };
  const removed = (tabId: number) => {
    if (tabId === id) changed = true;
  };
  const verify = async () => {
    const [current, shared] = await Promise.all([chrome.tabs.get(id), sharedTabIds()]);
    if (changed || !current.active || current.windowId !== windowId || current.url !== url || !shared.includes(id)) {
      throw new Error("The requested shared tab must stay active during capture. Switch to it and try again.");
    }
  };
  chrome.tabs.onActivated.addListener(activated);
  chrome.tabs.onUpdated.addListener(updated);
  chrome.tabs.onRemoved.addListener(removed);
  try {
    await verify();
    const screenshot = await chrome.tabs.captureVisibleTab(windowId, { format: "jpeg", quality: 78 });
    const source = await (await fetch(screenshot)).blob();
    const bitmap = await createImageBitmap(source);
    try {
      const scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height));
      const canvas = new OffscreenCanvas(Math.max(1, Math.floor(bitmap.width * scale)), Math.max(1, Math.floor(bitmap.height * scale)));
      const ctx = canvas.getContext("2d");
      if (!ctx) throw new Error("Could not resize the screenshot.");
      ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
      const blob = await canvas.convertToBlob({ type: "image/jpeg", quality: 0.72 });
      if (blob.size > MAX_SIZE) throw new Error("The screenshot exceeds the image limit.");
      const bytes = new Uint8Array(await blob.arrayBuffer());
      let binary = "";
      for (let offset = 0; offset < bytes.length; offset += 8192) {
        binary += String.fromCharCode(...bytes.subarray(offset, offset + 8192));
      }
      await verify();
      return "data:image/jpeg;base64," + btoa(binary);
    } finally {
      bitmap.close();
    }
  } finally {
    chrome.tabs.onActivated.removeListener(activated);
    chrome.tabs.onUpdated.removeListener(updated);
    chrome.tabs.onRemoved.removeListener(removed);
  }
}
