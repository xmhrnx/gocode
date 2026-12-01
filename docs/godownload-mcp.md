# What GoCode needs from GoDownload

GoCode hands its downloads to GoDownload when GoDownload is installed and
offers the two MCP tools below. Without them, GoCode downloads by itself, so
nothing breaks before they exist.

## How GoCode reaches GoDownload

GoCode starts GoDownload with Giode's MCP server switched on, on a free
local port:

```
GIODE_MCP=1 GIODE_MCP_ADDR=127.0.0.1:<port> GoDownload
```

and connects to `http://127.0.0.1:<port>/mcp`. GoDownload only has to
register the tools with `app.MCPTool(mcp.Func(...))`; Giode serves them.

If GoDownload is already open (started normally, without MCP), its
single-instance lock hands the second start to the open window and that
start exits. GoCode then downloads by itself. A way to turn MCP on in a
running GoDownload would let GoCode use it then too; it isn't required.

## Tools

### `add_download`

Starts downloading a URL to a given file.

| Argument | Type | |
| --- | --- | --- |
| `url` | string | http or https |
| `folder` | string | absolute folder to save into; created if missing |
| `file_name` | string | the file's name in that folder, used as is |

Returns JSON: `{"id": "<download id>"}`.

- Save to exactly `folder/file_name`, replacing a file already there, rather
  than picking the category folder or renaming it.
- Start it at once, ahead of the queue if possible. The agent is waiting.

### `get_download`

Reports one download.

| Argument | Type |
| --- | --- |
| `id` | string |

Returns JSON:

```json
{
  "status": "queued | downloading | paused | completed | failed",
  "bytes_done": 123456,
  "bytes_total": 987654,
  "path": "/absolute/path/of/the/file",
  "error": "why it failed, when status is failed"
}
```

- `bytes_total` is 0 when the size isn't known yet.
- `path` is where the finished file is, when `status` is `completed`.

GoCode asks every half second while a download runs, and shows a progress
bar in the chat from `bytes_done` and `bytes_total`.
