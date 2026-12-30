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
  echo "[1/7] Cloning repository..."
  CLONE_URL="$GITHUB_REPO_URL"
  if [ -n "$GITHUB_PAT" ] && [[ "$GITHUB_REPO_URL" == https://* ]]; then
    CLONE_URL="${GITHUB_REPO_URL/https:\/\//https:\/\/x-access-token:${GITHUB_PAT}@}"
  fi
  git clone "$CLONE_URL" "$TARGET_DIR"
fi

ENV_FILE="$TARGET_DIR/docker/.env"
EXAMPLE_FILE="$TARGET_DIR/docker/.env.example"
if [ ! -f "$ENV_FILE" ]; then
  echo "[2/7] Creating docker/.env from docker/.env.example..."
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

# The example secrets are public, so every server gets its own before anything reads the file.
mkdir -p "$TARGET_DIR/bin"
docker run --rm -u "$(id -u):$(id -g)" -v "$TARGET_DIR:/src" -w /src \
  -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOMODCACHE=/tmp/gomod -e GOFLAGS=-buildvcs=false -e CGO_ENABLED=0 \
  golang:1.26-alpine go build -o bin/bb-admin-linux ./cmd/bbadmin
"$TARGET_DIR/bin/bb-admin-linux" -dir "$TARGET_DIR" -harden-only

# Reload env values for fallback URLs
# shellcheck disable=SC1090
set -a && source "$ENV_FILE" && set +a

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
    echo "[3/7] Trying Google Drive assets download..."
    if download_gdrive "$ASSETS_GDRIVE_URL" "$zip_path"; then
      echo "[OK] Downloaded assets from Google Drive."
      return 0
    fi
    echo "[WARN] Google Drive download failed; falling back..."
  fi

  if [ -n "${ASSETS_MEDIAFIRE_URL:-}" ]; then
    echo "[3/7] Trying MediaFire assets download..."
    rm -f "$zip_path"
    if download_mediafire "$ASSETS_MEDIAFIRE_URL" "$zip_path"; then
      echo "[OK] Downloaded assets from MediaFire."
      return 0
    fi
    echo "[WARN] MediaFire download failed; falling back..."
  fi

  if [ -n "${ASSETS_GITHUB_RELEASE_URL:-}" ]; then
    echo "[3/7] Trying GitHub Releases assets download..."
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
  echo "[4/7] Extracting bb-mcg-assets.zip into frontend/..."
  mkdir -p "$TARGET_DIR/frontend"
  unzip -oq "$TARGET_DIR/temp/bb-mcg-assets.zip" -d "$TARGET_DIR/frontend"
  rm -f "$TARGET_DIR/temp/bb-mcg-assets.zip"
else
  echo "[3-4/7] frontend/s/res already present; skipping assets download."
fi

COMPOSE_FILE="$TARGET_DIR/docker/docker-compose.yml"
DB_CONTAINER="supabase-db"
DB_USER="postgres"
DB_NAME="${POSTGRES_DB:-postgres}"

psql_query() {
  docker exec "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 -tAc "$1"
}

sql_escape() {
  printf '%s' "$1" | sed "s/'/''/g"
}

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    cksum "$1" | awk '{print $1 "-" $2}'
  fi
}

wait_for_db() {
  local max_attempts=90
  local attempt=1
  echo "[5/7] Waiting for $DB_CONTAINER to become ready (pg_isready)..."
  while [ "$attempt" -le "$max_attempts" ]; do
    if docker exec "$DB_CONTAINER" pg_isready -U "$DB_USER" -h localhost -d "$DB_NAME" >/dev/null 2>&1; then
      if [ "$(psql_query "SELECT 1" 2>/dev/null | tr -d '[:space:]')" = "1" ]; then
        echo "[OK] $DB_CONTAINER is ready."
        return 0
      fi
    fi
    attempt=$((attempt + 1))
    sleep 2
  done
  echo "[ERROR] Timed out waiting for $DB_CONTAINER readiness." >&2
  return 1
}

bootstrap_database() {
  echo "[6/7] Running migrations, seeds, and verifying public.list_gateway_config()..."
  docker exec -i "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 <<'SQL'
CREATE SCHEMA IF NOT EXISTS supabase_migrations;
CREATE TABLE IF NOT EXISTS supabase_migrations.schema_migrations (
    version text NOT NULL PRIMARY KEY,
    statements text[],
    name text
);
CREATE TABLE IF NOT EXISTS supabase_migrations.seed_files (
    path text NOT NULL PRIMARY KEY,
    hash text NOT NULL
);
SQL

  local applied_migrations migration_files skip_migrations mig_total mig_applied mig_skipped
  applied_migrations="$(psql_query "SELECT version FROM supabase_migrations.schema_migrations" | tr -d '\r')"
  migration_files="$(find "$TARGET_DIR/supabase/migrations" -maxdepth 1 -type f -name '*.sql' | LC_ALL=C sort)"
  if [ -z "$migration_files" ]; then
    echo "[ERROR] No migration files found in $TARGET_DIR/supabase/migrations." >&2
    return 1
  fi

  skip_migrations="false"
  mig_total=0
  mig_applied=0
  mig_skipped=0

  if [ -z "$applied_migrations" ]; then
    local has_tables gw_status
    has_tables="$(psql_query "SELECT CASE WHEN to_regclass('data.data_tbl_achievement') IS NOT NULL THEN 'yes' ELSE 'no' END" | tr -d '[:space:]')"
    if [ "$has_tables" = "yes" ]; then
      gw_status="$(psql_query "SELECT CASE WHEN to_regprocedure('public.list_gateway_config()') IS NOT NULL THEN 'ok' ELSE 'missing' END" | tr -d '[:space:]')"
      if [ "$gw_status" = "ok" ]; then
        echo "[DB] Existing migrated schema detected without history; skipping migrations."
        skip_migrations="true"
      else
        echo "[ERROR] Database has existing tables without migration history and public.list_gateway_config() is missing." >&2
        return 1
      fi
    fi
  fi

  while IFS= read -r mig_path; do
    [ -n "$mig_path" ] || continue
    mig_total=$((mig_total + 1))
    if [ "$skip_migrations" = "true" ]; then
      mig_skipped=$((mig_skipped + 1))
      continue
    fi
    local base stem version name esc_ver esc_name
    base="$(basename "$mig_path")"
    stem="${base%.sql}"
    if [[ "$stem" == *_* ]]; then
      version="${stem%%_*}"
      name="${stem#*_}"
    else
      version="$stem"
      name="$stem"
    fi
    if printf '%s\n' "$applied_migrations" | grep -qxF "$version"; then
      mig_skipped=$((mig_skipped + 1))
      continue
    fi
    echo "[DB] Applying migration $base..."
    docker exec -i "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 --single-transaction < "$mig_path"
    esc_ver="$(sql_escape "$version")"
    esc_name="$(sql_escape "$name")"
    psql_query "INSERT INTO supabase_migrations.schema_migrations (version, name) VALUES ('${esc_ver}', '${esc_name}') ON CONFLICT (version) DO NOTHING;" >/dev/null
    mig_applied=$((mig_applied + 1))
  done <<< "$migration_files"

  local seed_total seed_applied seed_skipped
  seed_total=0
  seed_applied=0
  seed_skipped=0

  if [ -d "$TARGET_DIR/supabase/seeds" ]; then
    local seed_files applied_seeds skip_seeds
    seed_files="$(find "$TARGET_DIR/supabase/seeds" -maxdepth 1 -type f -name '*.sql' | LC_ALL=C sort)"
    if [ -n "$seed_files" ]; then
      applied_seeds="$(psql_query "SELECT path FROM supabase_migrations.seed_files" | tr -d '\r')"
      skip_seeds="false"
      if [ -z "$applied_seeds" ]; then
        local has_seed_data
        has_seed_data="$(psql_query "SELECT CASE WHEN EXISTS (SELECT 1 FROM data.data_tbl_achievement LIMIT 1) THEN 'yes' ELSE 'no' END" | tr -d '[:space:]')"
        if [ "$has_seed_data" = "yes" ]; then
          echo "[DB] Existing seed data detected without history; skipping seeds."
          skip_seeds="true"
        fi
      fi

      while IFS= read -r seed_path; do
        [ -n "$seed_path" ] || continue
        seed_total=$((seed_total + 1))
        if [ "$skip_seeds" = "true" ]; then
          seed_skipped=$((seed_skipped + 1))
          continue
        fi
        local base rel_key seed_hash esc_key esc_hash
        base="$(basename "$seed_path")"
        rel_key="supabase/seeds/${base}"
        if printf '%s\n' "$applied_seeds" | grep -qxF "$rel_key" || printf '%s\n' "$applied_seeds" | grep -qxF "$base"; then
          seed_skipped=$((seed_skipped + 1))
          continue
        fi
        echo "[DB] Applying seed $base..."
        docker exec -i "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 < "$seed_path"
        seed_hash="$(sha256_file "$seed_path")"
        esc_key="$(sql_escape "$rel_key")"
        esc_hash="$(sql_escape "$seed_hash")"
        psql_query "INSERT INTO supabase_migrations.seed_files (path, hash) VALUES ('${esc_key}', '${esc_hash}') ON CONFLICT (path) DO UPDATE SET hash = EXCLUDED.hash;" >/dev/null
        seed_applied=$((seed_applied + 1))
      done <<< "$seed_files"
    fi
  fi

  local gw_check
  gw_check="$(psql_query "SELECT CASE WHEN to_regprocedure('public.list_gateway_config()') IS NOT NULL THEN 'ok' ELSE 'missing' END" | tr -d '[:space:]')"
  if [ "$gw_check" != "ok" ]; then
    echo "[ERROR] Required function public.list_gateway_config() is missing in database." >&2
    return 1
  fi
  echo "[OK] Database ready (migrations: +${mig_applied}/${mig_total}, seeds: +${seed_applied}/${seed_total}, public.list_gateway_config() OK)."
}

echo "[4/7] Fetching the H5 pictures this server lacks (about 1.8 GB the first time)..."
mkdir -p "$TARGET_DIR/bin"
if docker run --rm -u "$(id -u):$(id -g)" -v "$TARGET_DIR:/src" -w /src \
  -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOMODCACHE=/tmp/gomod -e GOFLAGS=-buildvcs=false -e CGO_ENABLED=0 \
  golang:1.26-alpine go build -o bin/bb-assets-linux ./cmd/bbassets \
  && "$TARGET_DIR/bin/bb-assets-linux" -Root "$TARGET_DIR" -download; then
  echo "[OK] H5 pictures are complete."
else
  echo "[WARN] Some H5 pictures are missing; Flash is not affected. Run bin/bb-assets-linux -download to continue." >&2
fi

echo "[5/7] Starting supabase-db container..."
docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" up -d db
wait_for_db
bootstrap_database

echo "[7/7] Starting full Docker Compose stack (including mcgame-server)..."
docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" up -d --build
echo "[DONE] BB MCG installed! Web: http://${SERVER_PUBLIC_HOST}:${WEB_HTTP_PORT} | H5: http://${SERVER_PUBLIC_HOST}:${WEB_HTTP_PORT}/h5/ | Admin: http://${SERVER_PUBLIC_HOST}:${DASHBOARD_PORT}"
echo "Create a dashboard admin: $TARGET_DIR/bin/bb-admin-linux -dir $TARGET_DIR"
