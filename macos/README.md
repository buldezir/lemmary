# Lemmary for Mac

A menu bar app for Apple silicon that runs Lemmary's server and opens it in the
browser. User docs: [docs/macos.md](../docs/macos.md).

- `Sources/Lemmary/`: the app. `Server` runs `Contents/MacOS/lemmary-server
  serve` and restarts it after a crash; `LemmaryApp` holds the panel.
- `Sources/LemmaryKit/`: the server's command line and environment, restart
  pacing, the log file. Tested: `swift test`.
- `Scripts/build.sh` builds everything into a signed `.app`: the server (cgo,
  with FAISS from `../scripts/faiss-build.sh`, PDFium from
  `../scripts/pdfium-fetch.sh` and Homebrew's libomp), the web app and docs, and
  the menu bar app. `appcast.sh` and `sign-sparkle.sh` are the same files as in
  the other Sparkle apps (lemmary-local-ai); keep them in step.

## Building

```bash
brew install go cmake ninja libomp pnpm
macos/Scripts/build.sh --run              # debug, .build/debug-app/Lemmary.app
macos/Scripts/build.sh --release --install
```

The first build compiles FAISS into `~/.local/faiss`, which takes a while; later
ones reuse it. A local build is version 0.1 and doesn't update. It is signed
with your Apple Development identity when the login keychain has one (Xcode →
Settings → Accounts makes one), so the Keychain item holding the admin's
password, file access and Local Network permission carry over from build to
build. Without one it is signed ad hoc, which macOS takes for a new app each
time: every build asks for them again.
Lemmary Engine's macOS downloads are in `backend/internal/localai/manifest.go`;
`lit` for macOS is built by `.github/workflows/runtime-lit.yml` beside the Linux
builds.

## Releases

`.github/workflows/macos.yml` builds pull requests that touch the app ad hoc
signed and starts the bundled server as a check. A `v*` tag sets the version
(`2026.12.14`, build `2026121499` for Sparkle), signs with Developer ID,
notarizes, and adds `Lemmary-macOS-arm64.zip` to the tag's release, creating
it if it doesn't exist. Then it replaces the Sparkle feed,
`Lemmary-macOS-appcast.xml` in the `macos-appcast` release, where every
installed app looks: the feed changes only once the zip is up, and stays as it
was when the build fails. A pre-release tag such as `v2026.12.14-rc.1` gets a
pre-release and leaves the feed alone. A manual run signs as a tag does; with a
`bundle_id` it builds a copy that keeps apart from the installed app, with its
own folder in Application Support and Logs, Keychain item, import folder and
port, all named after the bundle ID.

A push to `main` builds too, as it builds the `latest` image: version
`main-<commit>`, numbered for Sparkle by how many commits `main` has, in the
`macos-main` pre-release, whose zip and feed each push replaces. The app tells
the two lines apart by its version (`Channel` in LemmaryKit) and reads the feed
of its own, so a release moves only to a newer release and a build of `main`
only to a newer build of `main`.

A tag or a push to `main` fails without these secrets:

- `MACOS_CERTIFICATE_P12_BASE64`, `MACOS_CERTIFICATE_PASSWORD`: the Developer
  ID Application certificate.
- `NOTARY_API_KEY_BASE64`, `NOTARY_API_KEY_ID`, `NOTARY_API_ISSUER_ID`: an App
  Store Connect API key for notarization.
- `SPARKLE_PRIVATE_KEY`: the private half of `SUPublicEDKey` in
  `Resources/Info.plist`. The pair is Lemmary's own, not Lemmary Local AI's,
  and lives in the login keychain of the Mac it was made on (account
  `lemmary`). Keep a backup: an installed app takes only updates signed with
  it, so without it none could ever update again. To set the secret anew:

  ```bash
  cd macos && swift build    # fetches Sparkle's tools into .build/artifacts
  .build/artifacts/sparkle/Sparkle/bin/generate_keys --account lemmary -x private-key
  gh secret set SPARKLE_PRIVATE_KEY < private-key && rm private-key
  ```

The minimum macOS is the newest one any bundled binary needs, which today is
Homebrew's libomp: the macOS of the build machine.
