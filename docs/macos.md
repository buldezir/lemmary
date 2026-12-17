---
description: "Run Lemmary on a Mac as a menu bar app: no Docker, the archive in your user folder, local OCR and search on Apple silicon, updates through the app."
---

# Lemmary for Mac

**Lemmary for Mac** is the whole of Lemmary in one app for a Mac with Apple
silicon: the server, the web app and these docs. It lives in the menu bar,
starts the server, and opens Lemmary in your browser. Nothing else to install,
no Docker.

**[Download the latest release](https://github.com/buldezir/lemmary/releases/latest)**
(`Lemmary-macOS-arm64.zip`)

To follow `main` instead, as the `latest` image does, download the
[build of main](https://github.com/buldezir/lemmary/releases/tag/macos-main).
It updates itself to each newer build of main, and a release only to newer
releases; to move from one to the other, download it and replace the app.

## Installing {#installing}

1. Unzip it and drag **Lemmary.app** into **Applications**, then open it. An
   app opened where it was downloaded runs from a temporary copy, which cannot
   update itself.
2. The first launch creates your admin account and opens Lemmary in your
   browser, signed in, on the [setup wizard](/setup#first-launch-setup-wizard).
   Choose **On this server** for OCR and search on the Mac itself, with
   [Lemmary Engine](/local_ai).
3. In the menu bar panel, turn on **Open at login** to keep it running.

macOS may ask whether Lemmary may find devices on your local network: that is
how it finds [network scanners](/scanning).

## The menu bar panel {#the-menu-bar-panel}

- **Open Lemmary** opens it in your browser, at `http://localhost:8095`,
  signed in.
- **Allow other devices on this network** lets phones and other computers open
  it, at the address the panel shows. Off, it answers on this Mac alone.
  Passkeys need HTTPS on any address but `localhost`, so another device signs
  in with a password, or through a reverse proxy with a certificate.
- **Data** shows the archive in Finder, **Logs** the server's log.
- **Check for Updates…** installs a new version. The server stops for the few
  seconds that takes.

## Your account {#your-account}

The account is named after your Mac account, such as `sasha@lemmary.local`,
with a random password kept in your login Keychain: open **Keychain Access**
and search for **Lemmary**. You need it only to sign in from another device, or
to change it in your profile. Once you change it, **Open Lemmary** no longer
signs you in, and you sign in yourself.

The app signs you in by handing your session to the browser in the link, which
the server accepts because the app sets `AUTH_HANDOFF_ENABLED`
(see [Configuration](/setup#environment-variables)), and only while yours is
the only account: someone else with an account could send you a link like that,
which would sign you into theirs. Once there is a second account, however
people reach it, **Open Lemmary** opens the sign-in page.

With **Allow other devices on this network** on, the app does not set it, and
**Open Lemmary** opens the sign-in page as well. To decide yourself, put
`AUTH_HANDOFF_ENABLED=1` or `=0` in the `.env` [below](#configuration); `=1`
still signs you in only while yours is the only account.

## Importing {#importing}

Two ways in besides uploading, both on from the start:

- **The import folder**, `~/Lemmary Import` until you choose another with
  **Change…** in the panel, such as the folder your scanner already saves to.
  A file put there becomes a document within five minutes, and the folders it
  sits in become its tags. Files already in it are imported too: choosing a
  folder of years of scans imports all of them, at what processing them costs.
  Each file is imported once and stays where it is, unless **Admin → Ingest**
  deletes it once imported. See [Ingest folder](/setup#ingest-folder).

  For a folder in Documents, Desktop, Downloads, iCloud Drive or on another
  disk, macOS asks once whether Lemmary may read it. If you said no, allow it
  under **System Settings → Privacy & Security → Files and Folders**.
- **A mailbox.** Give an IMAP server, username and password in **Admin →
  Ingest**, and the attachments of new mail become documents. See
  [Ingest from IMAP](/setup#ingest-from-imap). The password is stored
  unencrypted, as it is on any installation without
  [encryption at rest](/encryption).

## Where your data is {#where-your-data-is}

| What | Where |
| --- | --- |
| Database, documents, search index | `~/Library/Application Support/Lemmary/pb_data` |
| Lemmary Engine's downloads | `~/Library/Application Support/Lemmary/local_ai` |
| Server log | `~/Library/Logs/Lemmary/lemmary.log` |

To back up, quit Lemmary and copy `pb_data`, or use Time Machine. To move to
Docker, copy `pb_data` into the container's volume (see
[Self-hosting](/self_hosting)).

## Configuration {#configuration}

Settings live in **Admin**, as in any installation. The first launch writes a
`.env` in `~/Library/Application Support/Lemmary` that turns on the mailbox, [related documents](/setup#related-documents) and
[near-duplicate detection](/setup#duplicate-detection). Edit it, or add any
other [environment variable](/setup#environment-variables), then choose
**Restart** in the panel. The app sets a few itself, which a `.env` cannot
change: `INGEST_DIR`, the import folder; `LOCAL_AI_DIR`;
`LOCAL_AI_IDLE_MINUTES=5`, so that
[Lemmary Engine's](/local_ai) embedder gives its memory back when it is not in
use; and `UPDATE_CHECK_ENABLED=0`, since the app updates itself. The exception
is `AUTH_HANDOFF_ENABLED`, which the app sets as [Your account](#your-account)
describes unless the `.env` does.

The port is 8095. To change it:

```bash
defaults write eu.buldezir.lemmary Port -int 8100
```

[Encryption at rest](/encryption) is not available: it needs a memory-backed
working directory, which only Linux can confirm.
