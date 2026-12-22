# Lemmary Engine

**Lemmary Engine** is a provider built into Lemmary: it reads and indexes
documents on the server's own CPU, so they never leave it. It needs no address,
no API key and no second container. Nothing of it ships in the image either:
its engines and models are downloaded once you have chosen them and accepted
their licences, each file checked against a pinned SHA-256.

It does OCR and embeddings. Extraction, Ask AI and Deep Research still need a
language model, so add another provider for **General AI** beside it.

## What it runs

| Job | Model id | Engine | Download | Licence |
| --- | --- | --- | --- | --- |
| OCR | `tesseract` | [LiteParse](https://github.com/run-llama/liteparse) with Tesseract, English, German and Russian | about 23 MB | Apache 2.0 |
| OCR, optional | `ocria-nano` | LiteParse with OCRia-nano 1.5.0 on ONNX Runtime | about 72 MB more | [OCRia-nano-1 Model License](#licences) |
| Embeddings | `embeddinggemma-300m` | llama.cpp's `llama-server` with EmbeddingGemma-300M (Q8_0) | about 356 MB | [Gemma Terms of Use](#licences) |

LiteParse reads a PDF's own text layer where there is one, and runs OCR only on
the pages without. EmbeddingGemma is multilingual: a question in one language
finds a document written in another.

## Setting it up

1. In **Admin → AI → Providers**, choose **Add provider**, pick **Lemmary
   Engine** and save. The setup opens. There is one Lemmary Engine per
   instance: once it is in the list, change it with **Manage** on its row.
2. It lists what will be downloaded and how large it is. Nothing is downloaded
   yet.
3. **Licences.** Embeddings: accept the Gemma Terms of Use, or skip embeddings
   and search by keyword alone. OCR: accept the OCRia-nano licence for the
   better model, use Tesseract, or keep OCR on the provider it already runs on.
   Choosing Tesseract asks once more, with what it costs: it is faster but
   misses far more words on scans (see [Speed and resources](#speed-and-resources)).
   The open-source parts (LiteParse, Tesseract and its language data, llama.cpp,
   ONNX Runtime) need nothing accepted.
4. **Download.** Each file shows its progress. You can close the setup: the
   downloads continue, and the provider row shows them.
5. Once a model's files have all verified, its job is bound to it in
   **Admin → AI → Models**. Nothing is bound before then.

The row reads **setup required** while it serves nothing, and says what it
serves otherwise. **Manage** reopens the setup, to switch OCR engines or to
accept a licence you skipped.

On a fresh install, the setup wizard's **On this server** option runs the same
setup and then asks for the General AI provider.

### From `.env` {#from-env}

The provider can also be seeded from the environment, like the hosted ones, on
the first boot:

```bash
OCR_SDK=lemmary_local_ai
OCR_MODEL=ocria-nano                    # the default; or tesseract
AI_EMBEDDING_SDK=lemmary_local_ai          # EmbeddingGemma, its one model
LOCAL_AI_ACCEPT_LICENCES=gemma,ocria    # gemma, ocria, or both
```

`LOCAL_AI_ACCEPT_LICENCES` is your acceptance of [the licences](#licences),
recorded like an admin's, and a model whose licence it does not list refuses
the boot. The first boot binds OCR and embeddings, and the downloads start at
once. Until OCR's are in, processing waits rather than failing documents.
Language models are still the `AI_SDK` provider's.

## Licences

**EmbeddingGemma** is Google's model under the
[Gemma Terms of Use](https://ai.google.dev/gemma/terms). It may be used for any
purpose, commercial ones included, as long as the
[prohibited-use policy](https://ai.google.dev/gemma/prohibited_use_policy) is
followed and the terms are passed on with the model.

**OCRia-nano** is LlamaIndex's OCR model under the
[OCRia-nano-1 Model License](https://huggingface.co/llamaindex/OCRia-nano/raw/v1.5.0/LICENSE),
which the setup shows in full. It is free for personal use, for research, and
for organisations with under $2M of yearly revenue **and** under $2M of funding
raised. It may never be used to provide, or as part of, a service competing with
LlamaParse or LlamaCloud. Tesseract is the alternative when those terms do not
fit.

Each acceptance is stored with the instance's data, so it is in its backups:
which licence, which version, who accepted it and when. A new version of a
licence is asked for again.

## Speed and resources

Measured on four cores:

- **Embeddings:** about 0.7 s for an average document, and about 0.4 GB of
  memory while `llama-server` runs. It runs only while embeddings are bound to
  this provider, and with `LOCAL_AI_IDLE_MINUTES` only while it is asked for:
  the next search or document after an idle stretch waits for it to start
  again, well under a second on a warm disk and a few seconds cold. OCR holds
  memory only while it reads a document.
- **OCR:** about 0.6 s a page with Tesseract and 1.2 s with OCRia-nano. On 23
  German invoices scanned at 200 dpi, Tesseract kept 78% of the words and
  OCRia-nano 99.8%.
- OCR reads one document at a time, spread over the threads below.

| Variable | Default | |
| --- | --- | --- |
| `LOCAL_AI_THREADS` | the smaller of 4 and the number of cores | CPU threads for OCR and embeddings |
| `LOCAL_AI_IDLE_MINUTES` | unset: never stops | Stop `llama-server` after this many minutes without a request, giving its memory back |
| `LOCAL_AI_DIR` | `/app/local_ai` in the image, `local_ai` in the working directory elsewhere | Where the downloads go |
| `LOCAL_AI_MIRROR_URL` | unset | Fetch every download from this origin instead |

`OCR_TIMEOUT_SEC` (90 s) covers about 70 pages with OCRia-nano.

## Where the files go

Downloads go to `LOCAL_AI_DIR`, outside `pb_data`, so backups, exports and an
[encrypted vault](/encryption) never carry them. About 0.45 GB with everything
chosen.

Mount a volume there; `docker-compose.yml` does (`local_ai`). Without one, a
recreated container has lost the files, and downloads them again when it
starts: on every boot, a model a job is bound to is downloaded if its files are
missing and its licence was accepted. That also finishes a download a restart
cut short.

## Offline installs and mirrors

A file already in `LOCAL_AI_DIR/downloads/`, under its original file name and
with the right SHA-256, is used instead of being downloaded. To install without
internet access, copy the files there and run the setup as usual. They come from
GitHub (llama.cpp, LiteParse's `lit`, Tesseract's language data, ONNX Runtime)
and Hugging Face (EmbeddingGemma, OCRia-nano); `backend/internal/localai/manifest.go`
lists every URL and checksum.

`LOCAL_AI_MIRROR_URL` sends every download to a mirror instead, keeping the
original host as the first path segment:
`https://huggingface.co/a/b` is fetched from `<mirror>/huggingface.co/a/b`.
The checksums are the same.

## Switching to it

Binding embeddings to EmbeddingGemma re-embeds the whole archive once, in the
background; until a document is done, it is found by keyword. Changing the
model again later does the same. Until the archive is through, `llama-server`
keeps up to `LOCAL_AI_THREADS` cores busy with no document shown as processing;
**Admin → Maintenance → Embeddings** shows how many are left.

Lemmary Engine replaces Lemmary Local AI, the separate app for a Mac or a Linux
GPU server. A provider set up for that app is converted on upgrade, keeping its
row: its address goes, and so
do its bindings to models the built-in provider does not have (the text model,
`BAAI/bge-m3`, Apple Vision, LightOnOCR-2). Search falls back to keywords,
nothing stored is lost, and the row reads **setup required** until you run its
setup.

There is no local text model, no GPU support and no Apple Vision: those stayed
with that app.
