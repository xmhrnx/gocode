# GoCode rendezvous

A Cloudflare Worker that introduces a phone or laptop to a computer running
GoCode when they aren't on the same network. Each tells the Worker the
addresses it may be reached at (found with STUN); the Worker passes them to
the other, and the two connect **directly**, over QUIC with GoCode's
end-to-end encryption on top. No chat data goes through the Worker: only those
small address lists. It needs no accounts.

On the same network, devices find each other without it.

A computer joins its room only while one of its chats is working (and for two
minutes after), so that's when a device away from home can reach it.

**Limits.** Direct connections fail on networks that give every destination a
different port (symmetric NAT), common on mobile carriers' CGNAT and some
office networks. Then GoCode says it couldn't connect directly from that
network; there's no fallback that sends data through the Worker.

## Deploy

You need Node.js and a free Cloudflare account. In this folder:

```sh
npx wrangler@latest login
npx wrangler@latest deploy
```

`deploy` prints the address, such as `https://gocode-rendezvous.<you>.workers.dev`.
Put it in GoCode under Settings → Remote access → Rendezvous address, then pair
devices (again): the address travels in the pairing code.

## Protocol

| Path | Who | What |
| --- | --- | --- |
| `GET /v1/desktop/<room>` | computer | Receives `{"type":"offer","id","candidates"}` for each device, answers `{"type":"answer","id","candidates"}`. |
| `GET /v1/phone/<room>` | device | 404 when no computer is in the room. Sends `{"type":"offer","candidates"}`, receives the answer. |

All are WebSockets with small JSON text messages. A room is 32 hex characters,
made by the computer and given to the device in the pairing code.
