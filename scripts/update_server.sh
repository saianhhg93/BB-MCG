#!/usr/bin/env bash
set -euo pipefail

# BB MCG Delta Linux Server Updater (preserves DB volumes and docker/.env)
# Asset fallback priority: Google Drive -> MediaFire -> GitHub Releases

TARGET_DIR="."
UPDATE_ASSETS="${UPDATE_ASSETS:-false}"
SKIP_DOCKER="false"
SEED_MODE="apply"

for arg in "$@"; do
  case "$arg" in
    --update-assets|-UpdateAssets)
      UPDATE_ASSETS="true"
      ;;
    --skip-docker|-skip-docker)
      SKIP_DOCKER="true"
      ;;
    --dry-run-seeds|-dry-run-seeds)
      SEED_MODE="dry-run"
      ;;
    --skip-seeds|-skip-seeds)
      SEED_MODE="skip"
      ;;
    --baseline-seeds|-baseline-seeds)
      SEED_MODE="baseline"
      ;;
    -*)
      echo "[ERROR] Unknown flag: $arg" >&2
      exit 1
      ;;
    *)
      TARGET_DIR="$arg"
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

wait_for_db() {
  local container="supabase-db"
  local tries=0
  while [ "$tries" -lt 90 ]; do
    if docker exec "$container" pg_isready -U postgres -h localhost -d postgres >/dev/null 2>&1; then
      if [ "$(docker exec "$container" psql -U postgres -d postgres -v ON_ERROR_STOP=1 -tAc "SELECT 1" 2>/dev/null || true)" = "1" ]; then
        return 0
      fi
    fi
    tries=$((tries + 1))
    sleep 2
  done
  echo "[ERROR] Timed out waiting for $container to become ready." >&2
  return 1
}

run_auto_fix_seeds() {
  local mode="$1"
  if [ "$mode" = "skip" ]; then
    echo "[SEEDS] Skipped auto-apply fix seeds (--skip-seeds)."
    return 0
  fi

  local manifest="$TARGET_DIR/supabase/seeds/auto_apply_seeds.txt"
  local seeds_dir="$TARGET_DIR/supabase/seeds"
  local container="supabase-db"
  if [ ! -f "$manifest" ]; then
    echo "[ERROR] Manifest not found: $manifest" >&2
    return 1
  fi

  wait_for_db

  docker exec -i "$container" psql -U postgres -d postgres -v ON_ERROR_STOP=1 >/dev/null <<'SQL'
CREATE TABLE IF NOT EXISTS public.applied_fix_seeds (
    filename text PRIMARY KEY,
    sha256 text NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
);
SQL

  local applied_count=0
  local skipped_count=0
  local mismatch_count=0
  local manifest_skipped=0
  local idx=0

  while IFS= read -r raw_line || [ -n "$raw_line" ]; do
    local line="${raw_line%$'\r'}"
    line="${line#"${line%%[![:space:]]*}"}"
    [ -z "$line" ] && continue
    case "$line" in
      \#*) continue ;;
    esac

    line="${line%%#*}"
    local action filename
    read -r action filename _ <<< "$line"
    [ -z "$action" ] && continue
    action="$(printf '%s' "$action" | tr '[:upper:]' '[:lower:]')"

    if [ "$action" = "skip" ]; then
      manifest_skipped=$((manifest_skipped + 1))
      continue
    fi
    if [ "$action" != "apply" ]; then
      echo "[ERROR] Invalid manifest action '$action' for '$filename'" >&2
      return 1
    fi

    case "$filename" in
      *..*|*/*|*\\*)
        echo "[ERROR] Unsafe seed filename in manifest: $filename" >&2
        return 1
        ;;
      *.sql) ;;
      *)
        echo "[ERROR] Seed filename must end with .sql: $filename" >&2
        return 1
        ;;
    esac

    local sql_path="$seeds_dir/$filename"
    if [ ! -f "$sql_path" ]; then
      echo "[ERROR] Seed file missing: $sql_path" >&2
      return 1
    fi

    local local_tmp
    local_tmp="$(mktemp)"
    sed '1s/^\xef\xbb\xbf//' "$sql_path" > "$local_tmp"
    local sha
    sha="$(sha256sum "$local_tmp" | awk '{print $1}')"

    local stripped_sql
    stripped_sql="$(sed -E 's/--.*$//' "$local_tmp")"
    if printf '%s' "$stripped_sql" | grep -Eiq '(public[[:space:]]*\.[[:space:]]*gateway_config|gateway_config|player[[:space:]]*\.[[:space:]]*accounts|player[[:space:]]*\.[[:space:]]*characters|drop[[:space:]]+table|truncate|delete[[:space:]]+from[[:space:]]+"?player"?[[:space:]]*\.)'; then
      rm -f "$local_tmp"
      echo "[ERROR] Safety guard rejected seed $filename (contains forbidden pattern)." >&2
      return 1
    fi

    local escaped_name="${filename//\'/\'\'}"
    local db_sha
    db_sha="$(docker exec "$container" psql -U postgres -d postgres -v ON_ERROR_STOP=1 -tAc "SELECT sha256 FROM public.applied_fix_seeds WHERE filename = '${escaped_name}'" | tr -d '[:space:]')"

    if [ -n "$db_sha" ]; then
      rm -f "$local_tmp"
      if [ "$db_sha" = "$sha" ]; then
        echo "[SEEDS] [SKIP] $filename already applied (sha256 match)."
        skipped_count=$((skipped_count + 1))
      else
        echo "[SEEDS] [WARN] $filename already applied but sha256 differs (db=${db_sha:0:12}, disk=${sha:0:12}) -> skipped."
        mismatch_count=$((mismatch_count + 1))
      fi
      continue
    fi

    if [ "$mode" = "dry-run" ]; then
      rm -f "$local_tmp"
      echo "[SEEDS] [DRY-RUN] Would apply: $filename (sha256=${sha:0:12})"
      applied_count=$((applied_count + 1))
      continue
    fi

    if [ "$mode" = "baseline" ]; then
      rm -f "$local_tmp"
      docker exec "$container" psql -U postgres -d postgres -v ON_ERROR_STOP=1 -c "INSERT INTO public.applied_fix_seeds (filename, sha256) VALUES ('${escaped_name}', '${sha}') ON CONFLICT (filename) DO NOTHING;" >/dev/null
      echo "[SEEDS] [BASELINE] Marked $filename without executing."
      applied_count=$((applied_count + 1))
      continue
    fi

    idx=$((idx + 1))
    local remote_tmp="/tmp/bb_seed_$$_${idx}.sql"
    echo "[SEEDS] [APPLY] Applying $filename..."
    docker cp "$local_tmp" "${container}:${remote_tmp}"
    rm -f "$local_tmp"

    local tx_flag=""
    if ! printf '%s' "$stripped_sql" | grep -Eiq '\b(begin|commit|concurrently)\b'; then
      tx_flag="-1"
    fi

    if ! docker exec "$container" psql -U postgres -d postgres -v ON_ERROR_STOP=1 ${tx_flag} -f "$remote_tmp"; then
      docker exec "$container" rm -f "$remote_tmp" >/dev/null 2>&1 || true
      echo "[ERROR] Failed applying seed $filename; stopping immediately." >&2
      return 1
    fi
    docker exec "$container" rm -f "$remote_tmp" >/dev/null 2>&1 || true

    docker exec "$container" psql -U postgres -d postgres -v ON_ERROR_STOP=1 -c "INSERT INTO public.applied_fix_seeds (filename, sha256) VALUES ('${escaped_name}', '${sha}') ON CONFLICT (filename) DO NOTHING;" >/dev/null
    applied_count=$((applied_count + 1))
    echo "[SEEDS] [OK] Applied and recorded $filename."
  done < "$manifest"

  echo "[OK] Seeds (${mode}): applied=${applied_count} skipped=${skipped_count} mismatch=${mismatch_count} manifest_skipped=${manifest_skipped}"
}

if [ "$SEED_MODE" = "dry-run" ] || [ "$SEED_MODE" = "baseline" ]; then
  run_auto_fix_seeds "$SEED_MODE"
  exit 0
fi

if [ ! -d "$TARGET_DIR/.git" ]; then
  echo "[ERROR] $TARGET_DIR is not a Git repo. Run install_server.sh first." >&2
  exit 1
fi

echo "[1/5] Pulling latest code and migrations..."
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
  confirm="$(printf '%s' "$tmp_html" | sed -nE 's/.*name="confirm"[[:space:]]+value="([^"]+)".*/\1|p' | head -n1)"
  uuid="$(printf '%s' "$tmp_html" | sed -nE 's/.*name="uuid"[[:space:]]+value="([^"]+)".*/\1|p' | head -n1)"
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
  echo "[2/5] Updating heavy assets (Google Drive -> MediaFire -> GitHub Releases)..."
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
  echo "[2/5] Existing assets preserved; pass --update-assets to re-download."
fi

echo "[3/5] Checking and applying safe zzz_fix*.sql seeds..."
if [ "$SKIP_DOCKER" != "true" ] && [ "$SEED_MODE" = "apply" ]; then
  docker compose -f "$TARGET_DIR/docker/docker-compose.yml" up -d db >/dev/null
fi
run_auto_fix_seeds "$SEED_MODE"

if [ "$SKIP_DOCKER" = "true" ]; then
  echo "[4/5] Skipped Docker rebuild (--skip-docker)."
  exit 0
fi

echo "[4/5] Rebuilding game server, dashboard, and nginx edge (DB volume untouched)..."
docker compose -f "$TARGET_DIR/docker/docker-compose.yml" up -d --build mcgame-server dashboard rtmp-edge
echo "[5/5] BB MCG update complete!"
