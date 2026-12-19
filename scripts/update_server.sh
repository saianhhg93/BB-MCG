#!/usr/bin/env bash
set -euo pipefail

# BB MCG Delta Linux Server Updater (preserves DB volumes and docker/.env)
# Asset fallback priority: Google Drive -> MediaFire -> GitHub Releases

TARGET_DIR="${1:-.}"
UPDATE_ASSETS="${UPDATE_ASSETS:-false}"

for arg in "$@"; do
  case "$arg" in
    --update-assets|-UpdateAssets)
      UPDATE_ASSETS="true"
      ;;
  esac
done

for cmd in git docker curl unzip; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "[ERROR] Missing required command: $cmd" >&2
    exit 1
  fi
done

TARGET_DIR="$(cd "$TARGET_DIR" && pwd)"
if [ ! -d "$TARGET_DIR/.git" ]; then
  echo "[ERROR] $TARGET_DIR is not a Git repo. Run install_server.sh first." >&2
  exit 1
fi

echo "[1/4] Pulling latest code and migrations..."
if git -C "$TARGET_DIR" ls-files --error-unmatch frontend/s/sv/profile/config.xml >/dev/null 2>&1; then
  git -C "$TARGET_DIR" checkout -- frontend/s/sv/profile/config.xml || true
fi
git -C "$TARGET_DIR" pull --ff-only

ENV_FILE="$TARGET_DIR/docker/.env"
if [ -f "$ENV_FILE" ]; then
  # shellcheck disable=SC1090
  set -a && source "$ENV_FILE" && set +a
fi

render_config_xml() {
  local tmpl="$TARGET_DIR/frontend/s/sv/profile/config.xml.template"
  local out="$TARGET_DIR/frontend/s/sv/profile/config.xml"
  if [ -f "$tmpl" ]; then
    local name="${SERVER_NAME:-BB MCG}"
    local host="${SERVER_PUBLIC_HOST:-localhost}"
    local http_port="${WEB_HTTP_PORT:-8888}"
    local rtmp_port="${RTMP_PORT:-1935}"
    sed -e "s|\${SERVER_NAME}|${name}|g" \
        -e "s|\${SERVER_PUBLIC_HOST}|${host}|g" \
        -e "s|\${WEB_HTTP_PORT}|${http_port}|g" \
        -e "s|\${RTMP_PORT}|${rtmp_port}|g" \
        "$tmpl" > "$out"
    echo "[OK] Rendered $out from config.xml.template"
  fi
}
render_config_xml

is_valid_zip() {
  local file="$1"
  [ -s "$file" ] || return 1
  local magic
  magic="$(dd if="$file" bs=1 count=4 2>/dev/null | od -An -tx1 | tr -d ' \n')"
  [ "$magic" = "504b0304" ] || return 1
  unzip -tq "$file" >/dev/null 2>&1
}

download_gdrive() {
  local raw="$1" dest="$2"
  local file_id url tmp_html confirm uuid cookie_jar
  file_id="$(printf '%s' "$raw" | sed -nE 's|.*/file/d/([a-zA-Z0-9_-]+).*|\1|p; s|.*[?&]id=([a-zA-Z0-9_-]+).*|\1|p' | head -n1)"
  url="${raw}"
  [ -n "$file_id" ] && url="https://drive.usercontent.google.com/download?id=${file_id}&export=download&confirm=t"
  cookie_jar="$(mktemp)"
  curl -fsSL -L -c "$cookie_jar" -A "BB-MCG-Updater/1.0" -o "$dest" "$url" || { rm -f "$cookie_jar"; return 1; }
  if is_valid_zip "$dest"; then rm -f "$cookie_jar"; return 0; fi
  tmp_html="$(cat "$dest" 2>/dev/null || true)"
  confirm="$(printf '%s' "$tmp_html" | sed -nE 's/.*name="confirm"[[:space:]]+value="([^"]+)".*/\1/p' | head -n1)"
  uuid="$(printf '%s' "$tmp_html" | sed -nE 's/.*name="uuid"[[:space:]]+value="([^"]+)".*/\1/p' | head -n1)"
  [ -n "$confirm" ] || confirm="t"
  [ -n "$uuid" ] && url="${url}&uuid=${uuid}"
  curl -fsSL -L -b "$cookie_jar" -A "BB-MCG-Updater/1.0" -o "$dest" "${url}&confirm=${confirm}" || { rm -f "$cookie_jar"; return 1; }
  rm -f "$cookie_jar"
  is_valid_zip "$dest"
}

download_mediafire() {
  local raw="$1" dest="$2"
  local page direct
  page="$(curl -fsSL -L -A "BB-MCG-Updater/1.0" "$raw")" || return 1
  direct="$(printf '%s' "$page" | grep -Eo 'https://download[0-9]*\.mediafire\.com/[^"'\'' ]+' | head -n1 || true)"
  [ -n "$direct" ] || return 1
  curl -fsSL -L -A "BB-MCG-Updater/1.0" -o "$dest" "$direct" || return 1
  is_valid_zip "$dest"
}

download_github() {
  local raw="$1" dest="$2"
  if [ -n "${GITHUB_PAT:-}" ]; then
    curl -fsSL -L -H "Authorization: Bearer ${GITHUB_PAT}" -H "Accept: application/octet-stream" -o "$dest" "$raw" || return 1
  else
    curl -fsSL -L -H "Accept: application/octet-stream" -o "$dest" "$raw" || return 1
  fi
  is_valid_zip "$dest"
}

if [ "$UPDATE_ASSETS" = "true" ] || [ ! -d "$TARGET_DIR/frontend/s/res" ] || [ -z "$(ls -A "$TARGET_DIR/frontend/s/res" 2>/dev/null || true)" ]; then
  echo "[2/4] Updating heavy assets (Google Drive -> MediaFire -> GitHub Releases)..."
  mkdir -p "$TARGET_DIR/temp"
  ZIP_TMP="$TARGET_DIR/temp/bb-mcg-assets.zip"
  rm -f "$ZIP_TMP"
  DOWNLOADED="false"

  if [ -n "${ASSETS_GDRIVE_URL:-}" ] && download_gdrive "$ASSETS_GDRIVE_URL" "$ZIP_TMP"; then
    DOWNLOADED="true"
  elif [ -n "${ASSETS_MEDIAFIRE_URL:-}" ] && { rm -f "$ZIP_TMP"; download_mediafire "$ASSETS_MEDIAFIRE_URL" "$ZIP_TMP"; }; then
    DOWNLOADED="true"
  elif [ -n "${ASSETS_GITHUB_RELEASE_URL:-}" ] && { rm -f "$ZIP_TMP"; download_github "$ASSETS_GITHUB_RELEASE_URL" "$ZIP_TMP"; }; then
    DOWNLOADED="true"
  fi

  if [ "$DOWNLOADED" != "true" ]; then
    rm -f "$ZIP_TMP"
    echo "[ERROR] Asset download failed from all configured sources." >&2
    exit 1
  fi

  unzip -oq "$ZIP_TMP" -d "$TARGET_DIR/frontend"
  rm -f "$ZIP_TMP"
  render_config_xml
  echo "[OK] Assets updated."
else
  echo "[2/4] Existing assets preserved; pass --update-assets to re-download."
fi

echo "[3/4] Rebuilding game server, dashboard, and nginx edge (DB volume untouched)..."
docker compose -f "$TARGET_DIR/docker/docker-compose.yml" up -d --build mcgame-server dashboard rtmp-edge
echo "[4/4] BB MCG update complete!"
