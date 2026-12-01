#!/bin/sh

set -eu

APP_ID="io.github.KamishiroIyamoto.mtproxy-checker"
PREFIX="${1:?usage: $0 <prefix> [version] [date] [release-url]}"

VERSION="${2:-${VERSION:-}}"
DATE="${3:-${DATE:-}}"
RELEASE_URL="${4:-${RELEASE_URL:-}}"

TAG=""
if [ -z "$VERSION" ]; then
  TAG="$(git describe --tags --abbrev=0)"
  VERSION="${TAG#v}"
fi

if [ -z "$DATE" ]; then
  DATE="$(date -u +%F)"
fi

if [ -z "$RELEASE_URL" ]; then
  [ -n "$TAG" ] || TAG="v${VERSION}"
  REPO="${GITHUB_REPOSITORY:-KamishiroIyamoto/mtproxy-checker}"
  RELEASE_URL="https://github.com/${REPO}/releases/tag/${TAG}"
fi

export VERSION DATE RELEASE_URL

mkdir -p "$PREFIX/share/metainfo" "$PREFIX/share/icons/hicolor/256x256/apps"

envsubst '${VERSION} ${DATE} ${RELEASE_URL}' \
  < assets/metainfo.xml.tmpl \
  > "$PREFIX/share/metainfo/$APP_ID.metainfo.xml"

install -m 644 assets/icon-256.png \
  "$PREFIX/share/icons/hicolor/256x256/apps/$APP_ID.png"