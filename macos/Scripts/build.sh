#!/bin/bash
# Builds Lemmary.app: the menu bar app, the server from ../backend, the web app
# and docs from ../frontend, and the libraries the server links.
#
#   Scripts/build.sh [--release] [--install] [--run]
#
# --release   optimized, into .build/release-app (otherwise a debug build of the
#             menu bar app, into .build/debug-app; the server is the same)
# --install   copies it to /Applications, quitting a running copy first
# --run       opens it
#
# Layout:
#   Contents/MacOS/Lemmary          the menu bar app, which runs and watches
#   Contents/MacOS/lemmary-server   the server, `lemmary serve`; not `lemmary`,
#                                   which on a case-insensitive disk is `Lemmary`
#   Contents/Frameworks/            what the server links (FAISS, OpenMP,
#                                   PDFium) and Sparkle.framework
#   Contents/Resources/public/      the web app and docs, served by the server
#
# IDENTITY selects the signature. Unset, it is this Mac's Apple Development
# identity when there is one: a signature that stays the same from build to
# build, so the Keychain and macOS's privacy settings keep trusting each new
# one. Without, it is ad hoc, which they take for a new app every build. A
# "Developer ID Application" identity signs for distribution, with the hardened
# runtime and secure timestamp that notarization requires. VERSION, BUILD and
# BUNDLE_ID override Resources/Info.plist's. FAISS_PREFIX and PDFIUM_PREFIX
# (default ~/.local/faiss and ~/.local/pdfium) are where ../scripts/faiss-build.sh
# and ../scripts/pdfium-fetch.sh install, which they skip when already current.
# PNPM is the pnpm to run.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$(cd .. && pwd)"

CONFIG=debug INSTALL=0 RUN=0
for arg in "$@"; do
  case "$arg" in
    --release) CONFIG=release ;;
    --install) INSTALL=1 ;;
    --run) RUN=1 ;;
    -h|--help) sed -n '2,29p' "$0"; exit 0 ;;
    *) echo "build.sh: unknown option $arg" >&2; exit 2 ;;
  esac
done

IDENTITY="${IDENTITY:-$(security find-identity -v -p codesigning | awk '/"Apple Development: / {print $2; exit}')}"
IDENTITY="${IDENTITY:--}"
FAISS="${FAISS_PREFIX:-$HOME/.local/faiss}"
PDFIUM="${PDFIUM_PREFIX:-$HOME/.local/pdfium}"
PNPM="${PNPM:-pnpm}"
OMP="$(brew --prefix libomp)/lib/libomp.dylib"
# What the server and FAISS are compiled for; Homebrew's libomp has its own,
# and the app's LSMinimumSystemVersion is the newest of them all (see below).
export MACOSX_DEPLOYMENT_TARGET=14.0

"$ROOT/scripts/faiss-build.sh" --prefix "$FAISS"
"$ROOT/scripts/pdfium-fetch.sh" --prefix "$PDFIUM"

OUT=".build/server"
mkdir -p "$OUT"
(
  cd "$ROOT/backend"
  CGO_ENABLED=1 CGO_CFLAGS="-I$FAISS/include" CGO_LDFLAGS="-L$FAISS/lib" \
    PKG_CONFIG_PATH="$PDFIUM/lib/pkgconfig" \
    go build -tags vectors -trimpath -ldflags="-s -w" -o "$OLDPWD/$OUT/lemmary" .
)
(cd "$ROOT/frontend" && $PNPM install --frozen-lockfile && $PNPM run build)

swift build -c "$CONFIG" --product Lemmary
BIN="$(swift build -c "$CONFIG" --show-bin-path)"
APP=".build/$CONFIG-app/Lemmary.app"

rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Frameworks" "$APP/Contents/Resources/licenses"
cp Resources/Info.plist "$APP/Contents/Info.plist"
cp -R Resources/*.lproj "$APP/Contents/Resources/"
cp "$BIN/Lemmary" "$APP/Contents/MacOS/Lemmary"
cp "$OUT/lemmary" "$APP/Contents/MacOS/lemmary-server"
ditto "$ROOT/public" "$APP/Contents/Resources/public"
ditto "$BIN/Sparkle.framework" "$APP/Contents/Frameworks/Sparkle.framework"
FW="$APP/Contents/Frameworks"
cp -L "$FAISS/lib/libfaiss.dylib" "$FAISS/lib/libfaiss_c.dylib" "$PDFIUM/lib/libpdfium.dylib" "$OMP" "$FW/"
chmod u+w "$FW"/*.dylib

# Every library is found through @rpath, which both executables point at
# Frameworks. FAISS names Homebrew's libomp by its absolute path.
install_name_tool -id @rpath/libomp.dylib "$FW/libomp.dylib" 2>/dev/null
for lib in "$FW"/libfaiss*.dylib; do
  for dep in $(otool -L "$lib" | awk '/libomp\.dylib/ && !/@rpath/ {print $1}'); do
    install_name_tool -change "$dep" @rpath/libomp.dylib "$lib" 2>/dev/null
  done
done
for exe in "$APP/Contents/MacOS/Lemmary" "$APP/Contents/MacOS/lemmary-server"; do
  otool -l "$exe" | grep -q 'path @executable_path/../Frameworks ' ||
    install_name_tool -add_rpath @executable_path/../Frameworks "$exe" 2>/dev/null
done

# Licences of what the server links, as their terms require.
curl -fsSL -o "$APP/Contents/Resources/licenses/FAISS-LICENSE" \
  "https://raw.githubusercontent.com/blevesearch/faiss/$(cat "$FAISS/lib/faiss.ref")/LICENSE"
cp "$PDFIUM/share/doc/pdfium/LICENSE" "$APP/Contents/Resources/licenses/PDFIUM-LICENSE"
cp "$(brew --prefix libomp)/LICENSE.TXT" "$APP/Contents/Resources/licenses/LIBOMP-LICENSE"
cp "$ROOT/LICENSE" "$APP/Contents/Resources/licenses/LEMMARY-LICENSE"

ICONSET="$(mktemp -d)/Lemmary.iconset"
mkdir -p "$ICONSET"
for size in 16 32 128 256 512; do
  sips -z $size $size "$ROOT/public/icon-512.png" --out "$ICONSET/icon_${size}x${size}.png" >/dev/null
  if [ $size -lt 512 ]; then
    sips -z $((size * 2)) $((size * 2)) "$ROOT/public/icon-512.png" --out "$ICONSET/icon_${size}x${size}@2x.png" >/dev/null
  fi
done
iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/Lemmary.icns"

PLIST="$APP/Contents/Info.plist"
if [ -n "${VERSION:-}" ]; then plutil -replace CFBundleShortVersionString -string "$VERSION" "$PLIST"; fi
if [ -n "${BUNDLE_ID:-}" ]; then plutil -replace CFBundleIdentifier -string "$BUNDLE_ID" "$PLIST"; fi
REV="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
[ -z "$(git status --porcelain -- "$ROOT" 2>/dev/null)" ] || REV="$REV-dirty"
plutil -replace LemmaryRevision -string "$REV" "$PLIST"
plutil -replace CFBundleVersion -string "${BUILD:-$REV}" "$PLIST"
# ponytail: Homebrew's libomp is built for the macOS it was bottled on, so the
# build machine's macOS is the floor. Build libomp from LLVM's source with
# MACOSX_DEPLOYMENT_TARGET to reach older Macs.
MINOS="$(for f in "$APP"/Contents/MacOS/* "$FW"/*.dylib; do
  otool -l "$f" | awk '/LC_BUILD_VERSION/ {b = 1} b && /minos/ {print $2; exit}'
done | sort -V | tail -1)"
plutil -replace LSMinimumSystemVersion -string "$MINOS" "$PLIST"

# Only a build for distribution gets what notarization asks for. Any other goes
# without the hardened runtime, whose library validation would stop it loading
# Sparkle.framework, signed by Sparkle's team.
case "$IDENTITY" in
"Developer ID"*) SIGN_FLAGS=(--options runtime --timestamp) ;;
*) SIGN_FLAGS=(--timestamp=none) ;;
esac
sign() {
  local out
  out="$(codesign --force --sign "$IDENTITY" "${SIGN_FLAGS[@]}" "$@" 2>&1)" || { echo "$out" >&2; exit 1; }
}
# Inside out: nested code first, the bundle last.
for lib in "$FW"/*.dylib; do sign "$lib"; done
sign "$APP/Contents/MacOS/lemmary-server"
case "$IDENTITY" in
"Developer ID"*) Scripts/sign-sparkle.sh "$APP" "$IDENTITY" ;;
esac
sign "$APP"
codesign --verify --strict "$APP"
echo "Built $APP (macOS $MINOS or later)"

if [ "$INSTALL" = 1 ]; then
  DEST="/Applications/Lemmary.app"
  osascript -e 'quit app id "eu.buldezir.lemmary"' 2>/dev/null || true
  rm -rf "$DEST"
  ditto "$APP" "$DEST"
  APP="$DEST"
  echo "Installed $DEST"
fi
if [ "$RUN" = 1 ]; then
  open "$APP"
fi
