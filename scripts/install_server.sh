#!/usr/bin/env bash
set -euo pipefail

# BB MCG One-Click Linux Server Installer
# Asset fallback priority: Google Drive -> MediaFire -> GitHub Releases

TARGET_DIR="${1:-.}"
GITHUB_REPO_URL="${GITHUB_REPO_URL:-}"
SERVER_PUBLIC_HOST="${SERVER_PUBLIC_HOST:-127.0.0.1}"
WEB_HTTP_PORT="${WEB_HTTP_PORT:-8888}"
RTMP_PORT="${RTMP_PORT:-1935}"
DASHBOARD_PORT="${DASHBOARD_PORT:-3000}"
ASSETS_GDRIVE_URL="${ASSETS_GDRIVE_URL:-}"
ASSETS_MEDIAFIRE_URL="${ASSETS_MEDIAFIRE_URL:-}"
ASSETS_GITHUB_RELEASE_URL="${ASSETS_GITHUB_RELEASE_URL:-}"
GITHUB_PAT="${GITHUB_PAT:-}"

for cmd in git docker curl unzip; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "[ERROR] Missing required command: $cmd" >&2
    exit 1
  fi
done

mkdir -p "$TARGET_DIR"
TARGET_DIR="$(cd "$TARGET_DIR" && pwd)"

if [ ! -d "$TARGET_DIR/.git" ] && [ -n "$GITHUB_REPO_URL" ]; then
  echo "[1/5] Cloning repository..."
  CLONE_URL="$GITHUB_REPO_URL"
  if [ -n "$GITHUB_PAT" ] && [[ "$GITHUB_REPO_URL" == https://* ]]; then
    CLONE_URL="${GITHUB_REPO_URL/https:\/\//https:\/\/x-access-token:${GITHUB_PAT}@}"
  fi
  git clone "$CLONE_URL" "$TARGET_DIR"
fi

ENV_FILE="$TARGET_DIR/docker/.env"
EXAMPLE_FILE="$TARGET_DIR/docker/.env.example"
if [ ! -f "$ENV_FILE" ]; then
  echo "[2/5] Creating docker/.env from docker/.env.example..."
  cp "$EXAMPLE_FILE" "$ENV_FILE"
fi

upsert_env() {
  local key="$1"
  local val="$2"
  if grep -q "^${key}=" "$ENV_FILE"; then
    sed -i.bak "s|^${key}=.*|${key}=${val}|" "$ENV_FILE" && rm -f "${ENV_FILE}.bak"
  else
    printf '%s=%s\n' "$key" "$val" >> "$ENV_FILE"
  fi
}

upsert_env "SERVER_NAME" "BB MCG"
upsert_env "SERVER_PUBLIC_HOST" "$SERVER_PUBLIC_HOST"
upsert_env "WEB_HTTP_PORT" "$WEB_HTTP_PORT"
upsert_env "RTMP_PORT" "$RTMP_PORT"
upsert_env "DASHBOARD_PORT" "$DASHBOARD_PORT"
upsert_env "ADMIN_DASHBOARD_PORT" "$DASHBOARD_PORT"
upsert_env "SUPABASE_PUBLIC_URL" "http://${SERVER_PUBLIC_HOST}:8000"
upsert_env "API_EXTERNAL_URL" "http://${SERVER_PUBLIC_HOST}:8000/auth/v1"
[ -n "$GITHUB_REPO_URL" ] && upsert_env "GITHUB_REPO_URL" "$GITHUB_REPO_URL"
[ -n "$ASSETS_GDRIVE_URL" ] && upsert_env "ASSETS_GDRIVE_URL" "$ASSETS_GDRIVE_URL"
[ -n "$ASSETS_MEDIAFIRE_URL" ] && upsert_env "ASSETS_MEDIAFIRE_URL" "$ASSETS_MEDIAFIRE_URL"
[ -n "$ASSETS_GITHUB_RELEASE_URL" ] && upsert_env "ASSETS_GITHUB_RELEASE_URL" "$ASSETS_GITHUB_RELEASE_URL"

# Reload env values for fallback URLs
# shellcheck disable=SC1090
set -a && source "$ENV_FILE" && set +a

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
  local file_id url tmp_html confirm uuid
  file_id="$(printf '%s' "$raw" | sed -nE 's|.*/file/d/([a-zA-Z0-9_-]+).*|\1|p; s|.*[?&]id=([a-zA-Z0-9_-]+).*|\1|p' | head -n1)"
  if [ -n "$file_id" ]; then
    url="https://drive.usercontent.google.com/download?id=${file_id}&export=download&confirm=t"
  else
    url="$raw"
  fi
  local cookie_jar
  cookie_jar="$(mktemp)"
  curl -fsSL -L -c "$cookie_jar" -A "BB-MCG-Installer/1.0" -o "$dest" "$url" || { rm -f "$cookie_jar"; return 1; }
  if is_valid_zip "$dest"; then
    rm -f "$cookie_jar"
    return 0
  fi
  tmp_html="$(cat "$dest" 2>/dev/null || true)"
  confirm="$(printf '%s' "$tmp_html" | sed -nE 's/.*name="confirm"[[:space:]]+value="([^"]+)".*/\1/p' | head -n1)"
  uuid="$(printf '%s' "$tmp_html" | sed -nE 's/.*name="uuid"[[:space:]]+value="([^"]+)".*/\1/p' | head -n1)"
  [ -n "$confirm" ] || confirm="t"
  [ -n "$uuid" ] && url="${url}&uuid=${uuid}"
  curl -fsSL -L -b "$cookie_jar" -A "BB-MCG-Installer/1.0" -o "$dest" "${url}&confirm=${confirm}" || { rm -f "$cookie_jar"; return 1; }
  rm -f "$cookie_jar"
  is_valid_zip "$dest"
}

download_mediafire() {
  local raw="$1" dest="$2"
  local page direct
  page="$(curl -fsSL -L -A "BB-MCG-Installer/1.0" "$raw")" || return 1
  direct="$(printf '%s' "$page" | grep -Eo 'https://download[0-9]*\.mediafire\.com/[^"'\'' ]+' | head -n1 || true)"
  [ -n "$direct" ] || return 1
  curl -fsSL -L -A "BB-MCG-Installer/1.0" -o "$dest" "$direct" || return 1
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

download_assets_fallback() {
  local zip_path="$TARGET_DIR/temp/bb-mcg-assets.zip"
  mkdir -p "$TARGET_DIR/temp"
  rm -f "$zip_path"

  if [ -n "${ASSETS_GDRIVE_URL:-}" ]; then
    echo "[3/5] Trying Google Drive assets download..."
    if download_gdrive "$ASSETS_GDRIVE_URL" "$zip_path"; then
      echo "[OK] Downloaded assets from Google Drive."
      return 0
    fi
    echo "[WARN] Google Drive download failed; falling back..."
  fi

  if [ -n "${ASSETS_MEDIAFIRE_URL:-}" ]; then
    echo "[3/5] Trying MediaFire assets download..."
    rm -f "$zip_path"
    if download_mediafire "$ASSETS_MEDIAFIRE_URL" "$zip_path"; then
      echo "[OK] Downloaded assets from MediaFire."
      return 0
    fi
    echo "[WARN] MediaFire download failed; falling back..."
  fi

  if [ -n "${ASSETS_GITHUB_RELEASE_URL:-}" ]; then
    echo "[3/5] Trying GitHub Releases assets download..."
    rm -f "$zip_path"
    if download_github "$ASSETS_GITHUB_RELEASE_URL" "$zip_path"; then
      echo "[OK] Downloaded assets from GitHub Releases."
      return 0
    fi
  fi

  rm -f "$zip_path"
  echo "[ERROR] Failed to download bb-mcg-assets.zip from all sources (GDrive -> MediaFire -> GitHub)." >&2
  return 1
}

if [ ! -d "$TARGET_DIR/frontend/s/res" ] || [ -z "$(ls -A "$TARGET_DIR/frontend/s/res" 2>/dev/null || true)" ]; then
  download_assets_fallback
  echo "[4/5] Extracting bb-mcg-assets.zip into frontend/..."
  mkdir -p "$TARGET_DIR/frontend"
  unzip -oq "$TARGET_DIR/temp/bb-mcg-assets.zip" -d "$TARGET_DIR/frontend"
  rm -f "$TARGET_DIR/temp/bb-mcg-assets.zip"
else
  echo "[3-4/5] frontend/s/res already present; skipping assets download."
fi

echo "[5/5] Starting Docker Compose stack..."
docker compose -f "$TARGET_DIR/docker/docker-compose.yml" up -d --build
echo "[DONE] BB MCG installed! Web: http://${SERVER_PUBLIC_HOST}:${WEB_HTTP_PORT} | H5: http://${SERVER_PUBLIC_HOST}:${WEB_HTTP_PORT}/h5/ | Admin: http://${SERVER_PUBLIC_HOST}:${DASHBOARD_PORT}"
