#!/usr/bin/env bash
# Deploy the app to an Oracle Cloud Always Free ARM VM in one command.
#
# Run this on your own machine (Git Bash on Windows, macOS or Linux), inside the repo:
#
#   ./scripts/deploy-oracle.sh --host 152.70.12.34 --key ~/.ssh/oracle.key \
#     --atlas 'mongodb+srv://user:pass@cluster0.xxxxx.mongodb.net/'
#
# What it does:
#   1. builds the Flutter web app with the real API address
#   2. installs Docker and git on the VM (first run only)
#   3. clones or updates the repo on the VM
#   4. uploads frontend/build/web and writes .env (first run only)
#   5. runs docker compose -f docker-compose.arm.yml up -d --build
#   6. runs the seed binary once
#   7. checks /api/v1/health and the web page
#
# Read docs/DEPLOY.md section 4.1 before the first run.
set -euo pipefail

HOST="${DEPLOY_HOST:-}"
REMOTE_USER="${DEPLOY_USER:-ubuntu}"
KEY_FILE=""
ATLAS_URI="${MONGODB_URI:-}"
DB_NAME="vehicle_assist"
API_PORT=8080
WEB_PORT=8088
API_BASE_URL=""
REMOTE_DIR="vehicle-assist"
BRANCH="main"
REPO_URL=""
DO_BUILD=1
DO_SEED=1
REWRITE_ENV=0

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

die() {
  echo "ERROR: $*" >&2
  exit 1
}

usage() {
  cat <<'USAGE'
Usage: scripts/deploy-oracle.sh --host <IP> --atlas <mongodb-uri> [options]

Required:
  --host IP            Public IP address of the VM
  --atlas URI          MongoDB Atlas connection string

Options:
  --user NAME          SSH user on the VM (default: ubuntu)
  --key PATH           SSH private key file (default: use your SSH agent)
  --db NAME            Database name (default: vehicle_assist)
  --api-port N         API port on the VM (default: 8080)
  --web-port N         Web port on the VM (default: 8088)
  --api-base-url URL   Address the browser calls (default: http://<host>:<api-port>/api/v1)
  --dir PATH           Repo folder on the VM (default: vehicle-assist in the home folder)
  --repo URL           Git URL to clone (default: the origin of this repo)
  --branch NAME        Branch to deploy (default: main)
  --rewrite-env        Replace the remote .env (the default keeps an existing one)
  --skip-build         Reuse frontend/build/web and do not build again
  --skip-seed          Do not run the seed binary
  -h, --help           Show this help

You can also set DEPLOY_HOST, DEPLOY_USER and MONGODB_URI in the environment.
USAGE
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --host) HOST="$2"; shift 2 ;;
    --user) REMOTE_USER="$2"; shift 2 ;;
    --key) KEY_FILE="$2"; shift 2 ;;
    --atlas) ATLAS_URI="$2"; shift 2 ;;
    --db) DB_NAME="$2"; shift 2 ;;
    --api-port) API_PORT="$2"; shift 2 ;;
    --web-port) WEB_PORT="$2"; shift 2 ;;
    --api-base-url) API_BASE_URL="$2"; shift 2 ;;
    --dir) REMOTE_DIR="$2"; shift 2 ;;
    --repo) REPO_URL="$2"; shift 2 ;;
    --branch) BRANCH="$2"; shift 2 ;;
    --rewrite-env) REWRITE_ENV=1; shift ;;
    --skip-build) DO_BUILD=0; shift ;;
    --skip-seed) DO_SEED=0; shift ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown option: $1 (try --help)" ;;
  esac
done

step() {
  echo
  echo "==> $*"
}

# ---------- checks ----------
[[ -n "$HOST" ]] || die "missing --host (public IP of the VM); see --help"
[[ -n "$ATLAS_URI" ]] || die "missing --atlas (MongoDB Atlas connection string); see --help"
[[ "$ATLAS_URI" == mongodb* ]] || die "--atlas must start with mongodb:// or mongodb+srv://"
[[ -f "$REPO_DIR/docker-compose.arm.yml" ]] || die "run this script from the repository (docker-compose.arm.yml not found)"

[[ -n "$API_BASE_URL" ]] || API_BASE_URL="http://${HOST}:${API_PORT}/api/v1"

if [[ -z "$REPO_URL" ]]; then
  REPO_URL="$(git -C "$REPO_DIR" config --get remote.origin.url || true)"
  [[ -n "$REPO_URL" ]] || die "cannot read the git origin; pass --repo <url>"
fi

SSH_OPTS=(-o StrictHostKeyChecking=accept-new -o ServerAliveInterval=30 -o ConnectTimeout=20)
if [[ -n "$KEY_FILE" ]]; then
  [[ -f "$KEY_FILE" ]] || die "key file not found: $KEY_FILE"
  SSH_OPTS+=(-i "$KEY_FILE" -o IdentitiesOnly=yes)
fi

TARGET="${REMOTE_USER}@${HOST}"
run_ssh() { ssh "${SSH_OPTS[@]}" "$TARGET" "$@"; }

# ---------- local build ----------
if [[ "$DO_BUILD" -eq 1 ]]; then
  step "Build the web app (API: $API_BASE_URL)"
  if [[ -n "${FLUTTER_BIN:-}" ]]; then
    FLUTTER="$FLUTTER_BIN"
  elif command -v flutter >/dev/null 2>&1; then
    FLUTTER="$(command -v flutter)"
  elif [[ -x "${HOME}/sdk/flutter/bin/flutter" ]]; then
    FLUTTER="${HOME}/sdk/flutter/bin/flutter"
  else
    die "flutter not found; set FLUTTER_BIN to the flutter executable"
  fi
  echo "flutter: $FLUTTER"
  ( cd "$REPO_DIR/frontend" && "$FLUTTER" build web --release "--dart-define=API_BASE_URL=$API_BASE_URL" )
fi
[[ -f "$REPO_DIR/frontend/build/web/index.html" ]] || die "frontend/build/web/index.html not found; run without --skip-build"

# ---------- remote: base tools ----------
step "Connect to $TARGET and install Docker if needed"
run_ssh BRANCH="$BRANCH" REMOTE_DIR="$REMOTE_DIR" REPO_URL="$REPO_URL" 'bash -s' <<'REMOTE'
set -euo pipefail
if ! command -v docker >/dev/null 2>&1 || ! command -v git >/dev/null 2>&1; then
  echo "installing docker and git (sudo)"
  sudo apt-get update -qq
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -qq docker.io docker-compose-v2 git
fi
if ! docker info >/dev/null 2>&1; then
  sudo usermod -aG docker "$USER" || true
  echo "note: added $USER to the docker group; this run uses sudo"
fi
if [ ! -d "$HOME/$REMOTE_DIR/.git" ]; then
  echo "cloning $REPO_URL ($BRANCH) into ~/$REMOTE_DIR"
  git clone -q -b "$BRANCH" "$REPO_URL" "$HOME/$REMOTE_DIR"
else
  echo "updating ~/$REMOTE_DIR"
  git -C "$HOME/$REMOTE_DIR" fetch -q origin "$BRANCH"
  git -C "$HOME/$REMOTE_DIR" reset -q --hard "origin/$BRANCH"
fi
docker --version
REMOTE

# ---------- upload web build ----------
step "Upload frontend/build/web"
tar -czf - -C "$REPO_DIR/frontend/build" web \
  | run_ssh "mkdir -p \"\$HOME/$REMOTE_DIR/frontend/build\" && tar -xzf - -C \"\$HOME/$REMOTE_DIR/frontend/build\" && echo uploaded"

# ---------- remote .env ----------
step "Write .env on the server (first run only)"
if command -v openssl >/dev/null 2>&1; then
  JWT_SECRET="$(openssl rand -hex 32)"
else
  JWT_SECRET="$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')"
fi

ENV_FILE="$(mktemp)"
trap 'rm -f "$ENV_FILE"' EXIT
{
  printf 'APP_ENV=production\n'
  printf 'MONGODB_URI=%s\n' "$ATLAS_URI"
  printf 'MONGODB_DB=%s\n' "$DB_NAME"
  printf 'JWT_SECRET=%s\n' "$JWT_SECRET"
  printf 'CORS_ORIGINS=http://%s:%s\n' "$HOST" "$WEB_PORT"
  printf 'API_BASE_URL=%s\n' "$API_BASE_URL"
  printf 'API_PORT=%s\n' "$API_PORT"
  printf 'WEB_PORT=%s\n' "$WEB_PORT"
  printf 'BCRYPT_COST=12\n'
} > "$ENV_FILE"

ENV_B64="$(base64 < "$ENV_FILE" | tr -d '\n')"
run_ssh REWRITE_ENV="$REWRITE_ENV" ENV_B64="$ENV_B64" REMOTE_DIR="$REMOTE_DIR" 'bash -s' <<'REMOTE'
set -euo pipefail
ENV_PATH="$HOME/$REMOTE_DIR/.env"
if [ -f "$ENV_PATH" ] && [ "$REWRITE_ENV" != "1" ]; then
  echo "keeping the existing .env (use --rewrite-env to replace it)"
else
  printf '%s' "$ENV_B64" | base64 -d > "$ENV_PATH"
  chmod 600 "$ENV_PATH"
  echo "wrote $ENV_PATH"
fi
REMOTE

# ---------- compose up ----------
step "Start the containers"
run_ssh REMOTE_DIR="$REMOTE_DIR" 'bash -s' <<'REMOTE'
set -euo pipefail
cd "$HOME/$REMOTE_DIR"
DOCKER="docker"
if ! docker info >/dev/null 2>&1; then DOCKER="sudo -n docker"; fi
$DOCKER compose -f docker-compose.arm.yml up -d --build
$DOCKER compose -f docker-compose.arm.yml ps
REMOTE

# ---------- wait for health ----------
step "Wait for the API"
run_ssh REMOTE_DIR="$REMOTE_DIR" API_PORT="$API_PORT" 'bash -s' <<'REMOTE'
set -uo pipefail
DOCKER="docker"
if ! docker info >/dev/null 2>&1; then DOCKER="sudo -n docker"; fi
for _ in $(seq 1 60); do
  if curl -fsS "http://127.0.0.1:${API_PORT}/api/v1/health" >/dev/null 2>&1; then
    curl -fsS "http://127.0.0.1:${API_PORT}/api/v1/health"
    echo
    exit 0
  fi
  sleep 2
done
echo "API did not answer within 2 minutes. Last container logs:" >&2
(cd "$HOME/$REMOTE_DIR" 2>/dev/null && $DOCKER compose -f docker-compose.arm.yml logs --tail 40 api) >&2 || true
exit 1
REMOTE

# ---------- seed ----------
if [[ "$DO_SEED" -eq 1 ]]; then
  step "Run the seed (safe to run again)"
  run_ssh REMOTE_DIR="$REMOTE_DIR" 'bash -s' <<'REMOTE'
set -euo pipefail
cd "$HOME/$REMOTE_DIR"
DOCKER="docker"
if ! docker info >/dev/null 2>&1; then DOCKER="sudo -n docker"; fi
$DOCKER compose -f docker-compose.arm.yml exec -T api /app/seed
REMOTE
fi

# ---------- checks from this machine ----------
step "Check from this machine"
API_CODE="$(curl -s -o /dev/null -w '%{http_code}' --max-time 20 "http://${HOST}:${API_PORT}/api/v1/health" || true)"
WEB_CODE="$(curl -s -o /dev/null -w '%{http_code}' --max-time 20 "http://${HOST}:${WEB_PORT}/" || true)"

echo "API  http://${HOST}:${API_PORT}/api/v1/health -> ${API_CODE:-no answer}"
echo "Web  http://${HOST}:${WEB_PORT}/ -> ${WEB_CODE:-no answer}"

STATUS=0
[[ "$API_CODE" == "200" ]] || { echo "WARNING: API is not 200 from outside. Open TCP ${API_PORT} in the VM firewall." >&2; STATUS=1; }
[[ "$WEB_CODE" == "200" ]] || { echo "WARNING: Web is not 200 from outside. Open TCP ${WEB_PORT} in the VM firewall." >&2; STATUS=1; }

step "Done"
cat <<SUMMARY
Web:      http://${HOST}:${WEB_PORT}
API:      http://${HOST}:${API_PORT}/api/v1/health
Test login: customer@vehicleassist.local / Customer@1234
Server folder: ~/${REMOTE_DIR}   (logs: cd ~/${REMOTE_DIR} && sudo docker compose -f docker-compose.arm.yml logs -f api)
SUMMARY
exit "$STATUS"
