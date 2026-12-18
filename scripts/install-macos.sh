#!/bin/sh
# Install the already-built redcat.app into /Applications (or ~/Applications).
# Usage: ./scripts/install-macos.sh [path/to/redcat.app] [--open]
set -eu

cd "$(dirname "$0")/.."

APP_SRC=""
OPEN_AFTER=0
for arg in "$@"; do
  case "$arg" in
    --open) OPEN_AFTER=1 ;;
    -*) echo "unknown option: $arg" >&2; exit 2 ;;
    *) APP_SRC="$arg" ;;
  esac
done

if [ -z "$APP_SRC" ]; then
  if [ -d "build/darwin-universal/redcat.app" ]; then
    APP_SRC="build/darwin-universal/redcat.app"
  elif [ -d "/Volumes/redcat-0.1.0/redcat.app" ]; then
    APP_SRC="/Volumes/redcat-0.1.0/redcat.app"
  else
    echo "Build first: pnpm exec mygo build -platform darwin/universal" >&2
    exit 1
  fi
fi

if [ ! -d "$APP_SRC" ]; then
  echo "redcat.app not found at $APP_SRC" >&2
  exit 1
fi

DEST_DIR="${REDCAT_INSTALL_DIR:-/Applications}"
if [ ! -w "$DEST_DIR" ]; then
  DEST_DIR="$HOME/Applications"
  mkdir -p "$DEST_DIR"
fi
DEST="$DEST_DIR/redcat.app"

# Replace an existing installed copy safely; make sure the old executable is
# not still running from the path we are about to replace.
if [ -x "$DEST/Contents/MacOS/redcat" ]; then
  if pgrep -f "$DEST/Contents/MacOS/redcat" >/dev/null 2>&1; then
    echo "Closing running redcat from $DEST ..."
    pkill -f "$DEST/Contents/MacOS/redcat" 2>/dev/null || true
    sleep 1
  fi
fi

STAGE="${DEST}.installing.$$"
rm -rf "$STAGE"
ditto "$APP_SRC" "$STAGE"
# Local DMG copies may carry a quarantine flag; this is our own built app.
xattr -dr com.apple.quarantine "$STAGE" 2>/dev/null || true

rm -rf "$DEST"
mv "$STAGE" "$DEST"

# Register the installed bundle with LaunchServices so Spotlight/Finder reuse
# the real /Applications path rather than a mounted-DMG or build-dir copy.
LSREGISTER="/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"
if [ -x "$LSREGISTER" ]; then
  "$LSREGISTER" -f "$DEST" >/dev/null 2>&1 || true
fi

if command -v codesign >/dev/null 2>&1; then
  codesign --verify --deep --strict "$DEST" >/dev/null 2>&1 || {
    echo "warning: installed bundle signature check failed (local ad-hoc build)" >&2
  }
fi

# The build-directory app is only a staging copy. Remove it after a successful
# install so Spotlight / Finder show a single, newest redcat in /Applications.
case "$APP_SRC" in
  build/*|*/build/*)
    if [ -d "$APP_SRC" ]; then
      rm -rf "$APP_SRC" 2>/dev/null || true
    fi
    ;;
esac

echo "Installed redcat to $DEST"
if [ "$OPEN_AFTER" = "1" ]; then
  open "$DEST"
fi
