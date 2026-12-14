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
notarizes, and adds `Lemmary-macOS-arm64.zip` and the Sparkle feed
`Lemmary-macOS-appcast.xml` to the tag's release, creating it if it doesn't
exist. A tag fails without these secrets:

- `MACOS_CERTIFICATE_P12_BASE64`, `MACOS_CERTIFICATE_PASSWORD`: the Developer
  ID Application certificate.
- `NOTARY_API_KEY_BASE64`, `NOTARY_API_KEY_ID`, `NOTARY_API_ISSUER_ID`: an App
  Store Connect API key for notarization.
- `SPARKLE_PRIVATE_KEY`: the private half of `SUPublicEDKey` in
  `Resources/Info.plist`, the same key pair as Lemmary Local AI's (keychain
  account `lemmary-local-ai`):

  ```bash
  cd macos && swift build    # fetches Sparkle's tools into .build/artifacts
  .build/artifacts/sparkle/Sparkle/bin/generate_keys --account lemmary-local-ai -x private-key
  gh secret set SPARKLE_PRIVATE_KEY < private-key && rm private-key
  ```

The minimum macOS is the newest one any bundled binary needs, which today is
Homebrew's libomp: the macOS of the build machine.
