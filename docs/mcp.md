---
description: "Connect Claude Code, Claude Desktop, Cursor, or your own agent to a Lemmary archive over the Model Context Protocol. Read-only unless an admin allows changes; a token sees only what its user sees."
---

# MCP for agents

Lemmary can serve its archive over the [Model Context Protocol](https://modelcontextprotocol.io), so an agent — Claude Code, Claude Desktop, Cursor, or one you wrote — searches and reads your documents directly instead of through the browser. The endpoint is read-only unless an admin allows changes, and uses the same retrieval as Deep Search: a token sees exactly what its user sees in the app, and nothing else.

## It is on by default

The endpoint answers only to a bearer token and costs nothing until an agent calls it, so it is on unless an operator turns it off:

```env
MCP_ENABLED=0
```

Off means there is no route at all. Restart after changing it; the flag is read once at startup.

## Get a token

The Account page has an **Agents** section: one click mints a token for the agent you picked and shows the ready-to-paste configuration for Claude Code, Codex CLI, Gemini CLI, Cursor, VS Code, Windsurf, OpenCode and Claude Desktop (as a command where the agent has one, else its config file).

The token opens `POST /api/mcp` and nothing else: the rest of Lemmary's API refuses it, the admin routes included, and so does the Paperless-ngx API. A Paperless-ngx app token does not open MCP either. From a script, sign in and create one:

```bash
SESSION=$(curl -s -X POST https://lemmary.example.com/api/collections/users/auth-with-password \
  -d identity=you@example.com -d password=… | jq -r .token)
TOKEN=$(curl -s -X POST https://lemmary.example.com/api/app/tokens -H "Authorization: $SESSION" \
  -H 'Content-Type: application/json' -d '{"scope":"mcp","name":"my script"}' | jq -r .token)
```

Every token is scoped to one account's documents. An admin's token maps to the admin's own `users` account (the one created alongside it at setup), not to every account on the instance, and carries none of the admin's rights.

A token does not expire, and creating another does not retire the earlier ones. The **Agents** section lists them, named after their agent and numbered (`Claude Code MCP #1`, `#2`), with when each was created and last used, and **Revoke** retires one. Changing your password does not: a token works until it is revoked or its account is deleted. Agent tokens created before tokens were scoped no longer work; create a new one.

## Connect

The server speaks Streamable HTTP at `POST /api/mcp` and expects `Authorization: Bearer <token>`. As the protocol requires, requests carry `Accept: application/json, text/event-stream`; MCP clients do this themselves, a hand-rolled `curl` has to.

Claude Code:

```bash
claude mcp add --transport http lemmary https://lemmary.example.com/api/mcp \
  --header "Authorization: Bearer $TOKEN"
```

Claude Desktop, Cursor and most other clients take the same thing as JSON:

```json
{
  "mcpServers": {
    "lemmary": {
      "type": "http",
      "url": "https://lemmary.example.com/api/mcp",
      "headers": { "Authorization": "Bearer …" }
    }
  }
}
```

## Tools

Two kinds: search over the index, and plain access to the rows. The intelligence lives in your agent, so nothing here calls a language model.

| Tool | What it does |
| --- | --- |
| `search_documents` | Hybrid search by meaning and keywords over the full-text and vector index, with optional date, type, correspondent and tag filters; `undated` finds the documents a date range leaves out because they have no date. Returns matching documents with one to three verbatim passages each, without a possible duplicate whose original matches too. |
| `read_documents` | The parts of up to ten documents that matter for a `focus`, ranked by the same index. Long documents come back as passages with gaps marked. |
| `list_documents` | Plain listing by metadata: date range or `undated`, document type, correspondent, tags, processing status (`unfinished` means everything but completed); sorted by date or by when it was added; paged with `limit` and `offset`. Returns metadata and the total, no text. |
| `get_document` | One document's metadata and its extracted text, unranked and unabridged. A call returns up to 200,000 characters; page through a longer one with `offset` and `max_chars`, and `truncated` says when more follows. `file_url` and `preview_url` open the original file and its first-page image; they carry a file token that expires after 15 minutes. |
| `count_documents` | Count documents matching filters, optionally grouped by `document_type`, `correspondent`, `year`, `month` or `tag`. Like `search_documents`, it leaves out a possible duplicate whose original matches too; `list_documents` includes it. With a date range, `undated_left_out` says how many documents were left out for having no date; for a name that does not exist, `hint` gives the closest ones. |
| `list_taxonomy` | The tag, document type and correspondent names in the archive, for the filters above, and the custom fields an admin defined (name, type, the choices of a choice field, and your own `values` of an open-list field; `update_document` reuses one of those when given its name and creates it otherwise). Each name list stops at 5,000 names and says so with `truncated`. The document tools return a document's custom field values by field name under `fields`. |

## Write tools

Changing the archive is off by default. An admin switches each kind of change on under **Admin → MCP**, for every user's token at once; a switched-off tool is not offered at all. Every write applies only to documents and tags the token's user owns: a document shared with them stays read-only.

| Switch | Tools | What it does |
| --- | --- | --- |
| Edit metadata | `update_document` | Sets a document's title, summary, date, document type, correspondent (both created by name if new), tags (existing names, the whole list) and custom fields (`fields`, by name; null or empty clears one, a choice field takes a choice's name), and moves it from review to completed. An edit counts as made by hand; marking it reviewed alone does not. |
| Edit OCR | `edit_document_text` | Corrects a document's OCR text: the whole `text`, or `edits` that each replace one passage occurring exactly once; all apply or none. A whole `text` replaces all of it, so it is refused for a document longer than one `get_document` page; a document still pending or processing is refused too. Search and duplicate detection follow the new text; the title and metadata are not extracted again. |
| Reprocess documents | `reprocess_documents` | Queues up to 50 documents for OCR and extraction again (`auto`, `full` or `extraction`). Costs AI usage, and extraction overwrites the metadata, hand edits included. |
| Upload documents | `upload_document` | Adds one file, base64-encoded, up to 32 MB; the same types, allowances and duplicate check as the upload page apply, and the file is processed like any other. |
| Delete documents | `delete_documents` | Deletes up to 50 documents with their files. Permanent: there is no trash. |
| Manage tags | `create_tag`, `rename_tag`, `delete_tag` | Creates, renames and deletes tags by name. Deleting a tag takes it off its documents and keeps the documents. |

A switch takes effect on the next call, without a restart. The [paperless-ngx API](/paperless_ngx) remains the way for existing clients to write.

## What it costs

Each `search_documents` call is one Deep Search retrieval: a full-text query plus, when embeddings are configured, one embedding request to your provider for the query text. A `read_documents` call with a `focus` embeds the focus the same way. Nothing here calls a language model, so no chat tokens are spent. An agent in a loop still pays per call, on your key. Reprocessing and uploads run the processing pipeline, on the same models and the same bill as any other document. Nothing is spent while the flag is unset.
