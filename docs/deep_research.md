---
description: "Ask your document archive a question and get an answer that cites every document it used. How Deep Research works, how to ask well, and what a broad question costs."
---

# Deep Research

Deep Research answers questions about the archive rather than listing documents
for you to read. Ask it something a folder cannot answer — *how much did I spend
on the car in 2024*, *what did the insurer write about the leak*, *how many
invoices are still unpaid* — and it searches, reads what it finds, and writes an
answer citing every document it used. The searches, reads and surveys appear as
they happen, so a long run is watchable rather than a spinner.

It sits in the header, at `/rag/research`. Its sibling, **AI assisted search**
on the document list, is the short version: it searches, looks once more if the
first search missed, and shows the documents as cards, and it is the better tool when you know what you are looking for
and only want it found.

Asking well is mostly saying what you want back. Name the period, the
correspondent or the tag if you have one; say whether you want a figure, a date,
a list or an explanation; and ask a follow-up in the same chat rather than
starting over, because a chat keeps what earlier turns read and builds on it.
Chats are saved and each has its own URL.

## The two pages

One tool-calling agent over the Bleve full-text index serves two pages, one per path under `/rag`, on the same model binding.

- **AI assisted search** (`/rag/search`) sits in the document list header — one round of `search_documents`, and a second only when the first missed something, answered from titles, summaries and short OCR snippets. Results are shown as document cards.
- **Deep Research** (`/rag/research`) is the header entry — the agent searches, reads the documents it finds (`read_documents`), surveys many at once when the question spans a topic (`survey_documents`), counts when asked how many (`count_documents`), and writes a markdown answer citing each document it used, with the documents it drew on listed under the answer. Progress streams over `POST /api/app/search/stream` (server-sent events), so each search, read, survey and count appears as it happens.

Deep Research has no round or document limit. It keeps searching and reading until it can answer, the model stops making progress, or a completion is rejected because the conversation exceeded the model's context window. Without a language-model provider, both pages return a configuration error — see [AI providers and models](/ai_providers).

## How it finds documents

Both pages reach the archive through the same `search_documents` tool, and it
runs up to two searches for every query.

- **Keywords (BM25)** over the documents index, [relaxed in two
  rungs](/setup#full-text-search) rather than the strict AND the Documents page keeps:
  there the query is a filter you typed, here it is a guess the model made from
  a question.
- **Meaning (kNN)** over `bleve/chunks`, a second index holding one entry per
  embedded passage with its vector, searched by cosine similarity to the
  embedded question. This half exists only when `AI_EMBEDDING_MODEL` is set and
  documents have actually been embedded. The model can be a hosted one or [one
  that runs on the server itself](/local_ai).

The two lists are fused by reciprocal rank fusion: a document scores the sum of
`1/(60 + rank)` over the lists it appears in. Only positions are read, never
scores — BM25 and cosine are not on the same scale, and normalising one against
the other would be guesswork. A document found by either signal survives; one
found by both rises.

The passages the model is shown come from the same chunk index: a keyword search
over the passages of exactly the documents being returned, narrowed to the
sentence around the match. Without a chunk index they are cut from the OCR text
around the query's terms instead, and failing that from the index's own
highlight — the model always gets verbatim text, whatever the retrieval was. A
read of a long document is always an excerpt: its head plus the passages ranked
the same way against the read's `focus`, or against the user's question when the
model named none. The whole text of a long document is never handed to the
research model.

With an embedding model set, the prompt tells the model that one search already
crosses languages and not to repeat a search translated into another one; the
`DEEP_SEARCH_LANGUAGES` list is then only a hint for spelling exact terms.
Without one, the model is asked to search once per configured language, since
translation is the only thing carrying an English question to a German invoice.

Filters — a tag, a type, a correspondent, a date range — are properties of a
document, and the chunk index deliberately carries none of them, so that
renaming a tag never rewrites a vector. They are resolved against the documents
index instead and applied to the passage search as a list of document ids.

Filters also work without a query: "everything from the insurer in 2025" lists
the documents they match, newest first, with the total when there are more than
fit. A name that matches no tag, type or correspondent is answered with the
closest existing ones, so the model can correct itself. A date range leaves out
documents that have no date; the result says how many that were, and the model
can ask for exactly those (`undated`).

What it costs: one embedding request per distinct query string per turn (the
result is reused for the rest of that turn, including a focused read with the
same words), and one or two extra index searches. Everything on the dense path
degrades rather than fails: no model bound, an embedding call that errored, an
index still rebuilding — the search is the keyword search it has always been.
Each call logs one line, `deep search retrieval lexical=… dense=… fused=…
embedded=…`, which is where to look when an answer seems to have missed a
document.

## Attaching documents

When you already know where the answer starts, say so: type `@` in the question
box and a list of documents opens — the newest first, then those matching what
you type after the `@`. Arrow keys and Enter (or a click) pick one, and it sits
above the question as a pill; its × removes it, and so does Backspace at the
very start of the question. Research is told to start from those documents:
to read them before it searches, and to search only for what they do not
answer.

The question keeps its pills in the chat, each a link to its document, and
later questions in the same chat can read them again. An attached document is
reachable even when the **Scope** filters below would leave it out, or match
nothing at all.

## Limiting the documents

Under the question box, **Scope** folds open the filters from Bulk actions:
search, tags, status, dates, owner, type and correspondent. Folded, it only says
how many documents they keep. With any filter set, the question is sent with the
ids of exactly those documents, and every tool keeps to them: searches by keyword
and by meaning, reads, surveys and counts. The model is told the question is
limited, so a search that finds nothing is not reported as missing from the
archive. Documents an earlier turn cited outside the scope cannot be read
again, though what that turn already read stays in the conversation.

Each question takes the filters as they stand when it is sent, and the chat
keeps the last question's filters: opening it again, after a reload or from
the list of chats, puts them back. A new chat starts with none. A scope that matches nothing is refused, and so is one over 10,000
documents; narrow the filters, or clear them to research the whole library.

## How Research covers a topic

Reading documents one call at a time is right for a needle question and wrong
for a topic: two hundred documents read into one conversation is two hundred
documents re-sent on every later round. Three things keep a broad question
affordable.

- **Distilled reads.** When a `read_documents` call would put more than about
  32 KB of text, or more than five documents, into the conversation, the
  documents are read by the **General AI** model instead. The research
  model gets, per document, notes on what it says about the focus, verbatim
  quotes to cite, and any requested values — never the text. Smaller reads pass
  through as excerpts, because on a needle question the exact wording is the
  point. The reader is shown each document whole, up to 400 KB, and several
  short documents share one call.
- **`survey_documents`.** For "everything about X" or "the total of Y over the
  year": the same retrieval as a search, or every document the filters match when
  they alone say what is meant, kept to 300 documents by default and 1000 at
  most, every document read by the helper for one question, one compact
  row back per document. Number fields (`fields: [{name, type: "number"}]`) are
  summed, averaged and bounded on the server, per currency, and the model is
  told to report those figures rather than add rows itself. Progress streams as
  "Surveyed 120 of 300 documents".
- **`count_documents`.** For "how many" and "how are they distributed": filters
  alone are answered by the database (`COUNT(*)`, optionally `GROUP BY` type,
  correspondent, year, month or tag); with query text the index reports the
  exact strict-match total, and a grouped breakdown takes the index's ids to the
  database (marked approximate past 5000 matches). A filter naming a type,
  correspondent or tag that does not exist counts zero and says which name did
  not resolve and which existing ones are closest, rather than matching
  everything.

Searches, surveys and counts leave out a document marked as a possible duplicate
when its original matches too, so one invoice is not found and counted twice.
When the original does not match the query or the filters, is outside the scope,
or is not shared with you, the copy is found like any other document, and it can always be read or surveyed by id.

The reasoning loop itself runs on the **Advanced model** (`AI_RESEARCH_MODEL`,
or **Advanced model** in Admin) while the bulk reads above stay on **General
AI**, because that work is many cheap calls where the loop is a few expensive
ones; with no Advanced model bound, the whole of research runs on General AI at
its price. A General AI model that rejects JSON mode is retried in plain text
and parsed leniently. Every completion logs its token usage
(`ai completion usage prompt_tokens=… cached_tokens=… completion_tokens=…`) and a
research run logs its total, which is where to look when checking what a question
cost.

Models that emit tool calls in their content rather than natively (the DSML
path) are told to answer after one round of tool results, so they cannot chain a
count into a survey into a read; they get one tool round and the answer.

## Charts and PDF reports

Research can show figures as a chart and write a report to download as a PDF.

- **`create_chart`.** A bar, line or pie chart of figures the run gathered,
  such as a `count_documents` breakdown by year or survey totals by month. It is
  drawn in the answer, with its figures under **Show the data**. Up to 100
  labels and 8 series; a pie takes one series of at most 8 slices.
- **`create_pdf`.** Asked for a report, a document or a PDF, the model writes
  the report in markdown with its charts embedded, and the answer links to it.
  The link downloads an A4 PDF. Cited documents print as their titles; web links
  stay clickable.

Neither is stored as a file. A chart or a report is named by a hash of the tool
call that made it, and the PDF is laid out from the conversation on every
download, so it is deleted with the chat and copied with a fork. A model on the
DSML path gets one tool round, so its reports cannot embed a chart.

## Paths, chats and settings

Each page is its own path — `/rag/search` and `/rag/research` — so which one a chat belongs to is carried by the URL and survives a reload, the back button, a bookmark and a shared link. `/rag` on its own redirects to AI assisted search.

A chat stays on the page it started on. A transcript is a sequence: its answers were produced by one of the two, and the next turn replays them to the model as its own prior work, so switching underneath would answer a later question in a way the earlier ones do not support. There is no control that moves a chat across; opening `/rag/search/<research-chat>` redirects to the path that matches, and a turn sent to the page a chat does not belong to is a 409. A saved chat reopens on the path it ran on.

Configure **General AI**, the **Advanced model** and **Deep search languages** in [Admin](/ai_providers#binding-models-in-settings).

How a chat is stored, resumed and cancelled is in [Chat sessions](/setup#chat-sessions).
