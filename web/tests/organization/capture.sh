set -euo pipefail

mkdir -p bin
bun install --frozen-lockfile --ignore-scripts
bun run --cwd web build
rsync -a --delete web/dist/ backend/internal/webapp/bundle/dist/
CGO_ENABLED=0 go build -trimpath -o bin/parcel-server ./backend/cmd/parcel-server

compose() {
  docker compose -f deploy/compose/docker-compose.test.yml "$@"
}

capture() (
  export COMPOSE_PROJECT_NAME="parcel-invitations-$$"
  export PARCEL_TEST_TWO_STEP="$1" PARCEL_RECOVERY_CASE=manage
  export PARCEL_SCREENSHOTS="$PWD/docs/design/reviews/screens/phase2-invitations-recheck/$1"
  if [[ $1 == instance-invitations ]]; then
    export PARCEL_OIDC_PRIVATE_ORIGINS=http://127.0.0.1:55556
    export PARCEL_SCREENSHOTS="$PWD/docs/design/reviews/screens/phase2-instance-invitations"
  fi
  if [[ $1 == audit || $1 == audit-retention ]]; then
    export PARCEL_SCREENSHOTS="$PWD/docs/design/reviews/screens/phase2-$1"
  fi
  export CHROMIUM_PATH="${CHROMIUM_PATH:-$(command -v chromium || command -v google-chrome)}" PARCEL_TEST_URL=http://localhost:8080
  export PARCEL_DATABASE_URL='postgres://parcel:parcel@127.0.0.1:55432/parcel?sslmode=disable'
  export PARCEL_REGISTRATION=open PARCEL_ORGANIZATION_QUOTA_BYTES=1073741824 PARCEL_ORGANIZATION_QUOTA_OBJECTS=5000
  PARCEL_SECRET_KEY=$(openssl rand -hex 32)
  PARCEL_SETUP_TOKEN=$(openssl rand -hex 24)
  PARCEL_STORAGE_PATH=$(mktemp -d "$PWD/bin/data.XXXXXXXX")
  export PARCEL_SECRET_KEY PARCEL_SETUP_TOKEN PARCEL_TEST_SETUP="$PARCEL_SETUP_TOKEN" PARCEL_STORAGE_PATH
  mkdir -p "$PARCEL_SCREENSHOTS"
  cleanup() {
    if [[ -n ${server:-} ]]; then
      kill "$server" 2>/dev/null || true
      wait "$server" || true
    fi
    rm -rf -- "$PARCEL_STORAGE_PATH"
    compose down
  }
  trap cleanup EXIT
  compose up -d --wait postgres
  bin/parcel-server >bin/review-server.log 2>&1 &
  server=$!
  for i in {1..100}; do
    bin/parcel-server healthcheck >/dev/null 2>&1 && break
    sleep .1
  done
  kill -0 "$server"
  bin/parcel-server healthcheck
  local runner=()
  if command -v xvfb-run >/dev/null; then
    runner=(xvfb-run -a -s '-screen 0 1600x1200x24')
  fi
  "${runner[@]}" node web/tests/auth/run.mjs 2>&1 | tee "$PARCEL_SCREENSHOTS/run.log"
)

for suite in "${@:-invitations}"; do
  case "$suite" in
    invitations|instance-invitations|recovery|audit|audit-retention) capture "$suite" ;;
    *) exit 2 ;;
  esac
done
