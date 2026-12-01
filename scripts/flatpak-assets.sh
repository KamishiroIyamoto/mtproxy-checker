#!/bin/sh

set -eu

APP_ID="io.github.KamishiroIyamoto.mtproxy-checker"
PREFIX="${1:?usage: $0 <prefix>}"

: "${VERSION:?VERSION is not set}"
: "${DATE:?DATE is not set}"
: "${RELEASE_URL:?RELEASE_URL is not set}"
export VERSION DATE RELEASE_URL

mkdir -p "$PREFIX/share/metainfo" "$PREFIX/share/icons/hicolor/256x256/apps"

envsubst '${VERSION} ${DATE} ${RELEASE_URL}' \
  < assets/metainfo.xml.tmpl \
  > "$PREFIX/share/metainfo/$APP_ID.metainfo.xml"

install -m 644 assets/icon-256.png \
  "$PREFIX/share/icons/hicolor/256x256/apps/$APP_ID.png"