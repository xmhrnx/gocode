// GoCode rendezvous: introduces a device to a computer running GoCode
// when they aren't on the same network. Each sends the addresses it may
// be reached at; the Worker passes them to the other, and the two connect
// directly. No chat data goes through it: only these small address lists.
// One Durable Object holds each room.
//
//   GET /v1/desktop/<room>  the computer, while one of its chats works:
//                           receives {"type":"offer","id","candidates"},
//                           sends {"type":"answer","id","candidates"}
//   GET /v1/phone/<room>    a device: 404 when no computer is in the room;
//                           sends {"type":"offer","candidates"}, receives
//                           the answer, then the connection closes

const ROOM = /^[0-9a-f]{32}$/;
// How long a device waits for the computer's answer.
const ANSWER_WAIT_MS = 15000;
// The largest message passed on: a list of addresses is far smaller.
const MAX_MESSAGE = 4096;

export default {
  async fetch(request, env) {
    const parts = new URL(request.url).pathname.split("/").filter(Boolean);
    if (parts[0] !== "v1" || !["desktop", "phone"].includes(parts[1]) || !ROOM.test(parts[2] || "")) {
      return new Response("GoCode rendezvous", { status: 404 });
    }
    if (request.headers.get("Upgrade") !== "websocket") {
      return new Response("expected a WebSocket", { status: 426 });
    }
    const room = env.ROOMS.get(env.ROOMS.idFromName(parts[2]));
    return room.fetch(request);
  },
};

export class Room {
  constructor(state) {
    this.state = state;
    this.desktop = null;
    // Devices waiting for the computer's answer, by offer id.
    this.waiting = new Map();
  }

  async fetch(request) {
    const kind = new URL(request.url).pathname.split("/").filter(Boolean)[1];
    return kind === "desktop" ? this.connectDesktop() : this.connectPhone();
  }

  connectDesktop() {
    const [client, server] = Object.values(new WebSocketPair());
    server.accept();
    if (this.desktop) {
      try { this.desktop.close(1000, "replaced"); } catch {}
    }
    this.desktop = server;
    server.addEventListener("message", (event) => this.answer(event.data));
    const gone = () => {
      if (this.desktop === server) this.desktop = null;
    };
    server.addEventListener("close", gone);
    server.addEventListener("error", gone);
    return new Response(null, { status: 101, webSocket: client });
  }

  connectPhone() {
    if (!this.desktop) {
      return new Response("the computer is offline", { status: 404 });
    }
    const [client, server] = Object.values(new WebSocketPair());
    server.accept();
    const id = randomID();
    const timer = setTimeout(() => this.drop(id), ANSWER_WAIT_MS);
    this.waiting.set(id, { socket: server, timer });
    server.addEventListener("message", (event) => {
      const offer = parse(event.data);
      if (!offer || offer.type !== "offer" || !this.desktop) {
        this.drop(id);
        return;
      }
      try {
        this.desktop.send(JSON.stringify({ type: "offer", id, candidates: offer.candidates }));
      } catch {
        this.drop(id);
      }
    });
    server.addEventListener("close", () => this.drop(id));
    return new Response(null, { status: 101, webSocket: client });
  }

  // answer passes the computer's addresses to the device that offered.
  answer(data) {
    const msg = parse(data);
    const entry = msg && msg.type === "answer" ? this.waiting.get(msg.id) : undefined;
    if (!entry) return;
    try {
      entry.socket.send(JSON.stringify({ type: "answer", candidates: msg.candidates }));
    } catch {}
    this.drop(msg.id);
  }

  drop(id) {
    const entry = this.waiting.get(id);
    if (!entry) return;
    this.waiting.delete(id);
    clearTimeout(entry.timer);
    try { entry.socket.close(1000, "done"); } catch {}
  }
}

// parse reads a small JSON message with a list of address strings.
function parse(data) {
  if (typeof data !== "string" || data.length > MAX_MESSAGE) return null;
  try {
    const msg = JSON.parse(data);
    const ok = Array.isArray(msg.candidates) && msg.candidates.length <= 16 &&
      msg.candidates.every((c) => typeof c === "string" && c.length <= 64);
    return ok ? msg : null;
  } catch {
    return null;
  }
}

function randomID() {
  const bytes = crypto.getRandomValues(new Uint8Array(8));
  return [...bytes].map((b) => b.toString(16).padStart(2, "0")).join("");
}
