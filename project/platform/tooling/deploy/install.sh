#!/bin/sh
# Ops Platform offline installer/upgrader.
# Installs a self-contained bundle under --prefix and registers a systemd unit.
set -eu

SERVICE_NAME=ops-platform
SERVICE_FILE=ops-platform.service
DEFAULT_PREFIX=/opt/ops-platform
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
BUNDLE=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)
PREFIX=$DEFAULT_PREFIX
SYSTEMD_DIR=/etc/systemd/system
RUN_USER=ops-platform
RUN_GROUP=ops-platform
ADDR=:8080
AUTH=proxy
DO_SYSTEMD=1
DO_START=1
SKIP_USER=0
BACKUP=

usage() {
  cat <<'EOF'
Usage: install.sh [options]

Install or upgrade Ops Platform from an unpacked offline bundle.

Options:
  --prefix DIR       install root (default: /opt/ops-platform)
  --bundle DIR       bundle root (default: parent of deploy/)
  --systemd-dir DIR  unit directory (default: /etc/systemd/system)
  --user NAME        service user (default: ops-platform)
  --group NAME       service group (default: ops-platform)
  --addr ADDR        listen address for first install (default: :8080)
  --auth MODE        proxy or off for first install (default: proxy)
  --no-systemd       install files only; do not write/start a unit
  --no-start         write/enable the unit but do not start it
  --skip-user        do not create/chown the service user
  -h, --help         show this help
EOF
}

die() { printf 'error: %s\n' "$*" >&2; exit 1; }
log() { printf '[deploy] %s\n' "$*"; }

while [ "$#" -gt 0 ]; do
  case "$1" in
    --prefix)
      [ "$#" -ge 2 ] || die "--prefix requires a value"
      PREFIX=$2
      shift 2
      ;;
    --bundle)
      [ "$#" -ge 2 ] || die "--bundle requires a value"
      BUNDLE=$2
      shift 2
      ;;
    --systemd-dir)
      [ "$#" -ge 2 ] || die "--systemd-dir requires a value"
      SYSTEMD_DIR=$2
      shift 2
      ;;
    --user)
      [ "$#" -ge 2 ] || die "--user requires a value"
      RUN_USER=$2
      shift 2
      ;;
    --group)
      [ "$#" -ge 2 ] || die "--group requires a value"
      RUN_GROUP=$2
      shift 2
      ;;
    --addr)
      [ "$#" -ge 2 ] || die "--addr requires a value"
      ADDR=$2
      shift 2
      ;;
    --auth)
      [ "$#" -ge 2 ] || die "--auth requires a value"
      AUTH=$2
      shift 2
      ;;
    --no-systemd)
      DO_SYSTEMD=0
      shift
      ;;
    --no-start)
      DO_START=0
      shift
      ;;
    --skip-user)
      SKIP_USER=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      die "unknown argument: $1"
      ;;
  esac
done

[ -n "$PREFIX" ] && [ "$PREFIX" != "/" ] || die "refusing unsafe prefix: $PREFIX"
case "$PREFIX" in
  /*) ;;
  *) die "--prefix must be an absolute path: $PREFIX" ;;
esac
[ -d "$BUNDLE" ] || die "bundle not found: $BUNDLE"
[ -f "$BUNDLE/bin/ops-platform" ] || die "bundle missing bin/ops-platform: $BUNDLE"
[ -d "$BUNDLE/platform" ] || die "bundle missing platform/: $BUNDLE"
[ -f "$BUNDLE/platform/00_manifest.json" ] || die "bundle platform missing 00_manifest.json: $BUNDLE"
[ -f "$BUNDLE/platform/core/store/schema/001_init.sql" ] || die "bundle platform missing schema: $BUNDLE"
[ -d "$BUNDLE/web" ] || die "bundle missing web/: $BUNDLE"

UNIT_SRC=$BUNDLE/deploy/$SERVICE_FILE
if [ ! -f "$UNIT_SRC" ]; then
  UNIT_SRC=$SCRIPT_DIR/$SERVICE_FILE
fi
[ -f "$UNIT_SRC" ] || die "service unit not found: $SERVICE_FILE"

rollback() {
  if [ -z "$BACKUP" ]; then
    log "no previous payload to roll back"
    return 0
  fi
  log "rolling back from $BACKUP"
  for dir in bin platform web; do
    if [ -d "$BACKUP/$dir" ]; then
      rm -rf "$PREFIX/$dir"
      cp -a "$BACKUP/$dir" "$PREFIX/$dir"
    fi
  done
  if command -v systemctl >/dev/null 2>&1; then
    systemctl restart "$SERVICE_NAME" >/dev/null 2>&1 || true
  fi
}

mkdir -p "$PREFIX/bin" "$PREFIX/platform" "$PREFIX/web" "$PREFIX/conf" "$PREFIX/data" "$PREFIX/deploy"

ENV_FILE=$PREFIX/conf/ops-platform.env
if [ ! -f "$ENV_FILE" ]; then
  cat > "$ENV_FILE" <<EOF
# Ops Platform runtime environment. Edit and restart the service.
OPS_ADDR=$ADDR
OPS_AUTH=$AUTH
EOF
  chmod 0640 "$ENV_FILE" 2>/dev/null || true
  log "wrote $ENV_FILE"
else
  log "preserve $ENV_FILE"
fi

if [ -f "$BUNDLE/conf/config.example.yaml" ] && [ ! -f "$PREFIX/conf/config.example.yaml" ]; then
  cp "$BUNDLE/conf/config.example.yaml" "$PREFIX/conf/config.example.yaml"
fi

if [ -f "$PREFIX/bin/ops-platform" ]; then
  BACKUP=$PREFIX/.backup/$(date +%Y%m%d%H%M%S)
  mkdir -p "$BACKUP"
  for dir in bin platform web; do
    if [ -d "$PREFIX/$dir" ]; then
      cp -a "$PREFIX/$dir" "$BACKUP/$dir"
    fi
  done
  log "backup: $BACKUP"
fi

rm -rf "$PREFIX/bin" "$PREFIX/platform" "$PREFIX/web"
mkdir -p "$PREFIX/bin" "$PREFIX/platform" "$PREFIX/web"
cp -a "$BUNDLE/bin/ops-platform" "$PREFIX/bin/ops-platform"
chmod 0755 "$PREFIX/bin/ops-platform"
cp -a "$BUNDLE/platform/." "$PREFIX/platform/"
cp -a "$BUNDLE/web/." "$PREFIX/web/"
cp "$UNIT_SRC" "$PREFIX/deploy/$SERVICE_FILE"
if [ -f "$BUNDLE/deploy/README.md" ]; then
  cp "$BUNDLE/deploy/README.md" "$PREFIX/deploy/README.md"
fi

if [ "$DO_SYSTEMD" = 1 ] && [ "$SKIP_USER" = 0 ]; then
  if [ "$(id -u)" = 0 ]; then
    if ! id -u "$RUN_USER" >/dev/null 2>&1; then
      if command -v useradd >/dev/null 2>&1; then
        if ! useradd --system --home "$PREFIX" --shell /usr/sbin/nologin "$RUN_USER"; then
          log "useradd failed; create $RUN_USER manually"
        fi
      else
        log "useradd not found; create $RUN_USER manually"
      fi
    fi
    if id -u "$RUN_USER" >/dev/null 2>&1; then
      chown -R "$RUN_USER:$RUN_GROUP" "$PREFIX/data" 2>/dev/null || true
    fi
  else
    log "not root; skip user creation (ensure $RUN_USER exists)"
  fi
fi

if [ "$DO_SYSTEMD" = 1 ]; then
  mkdir -p "$SYSTEMD_DIR"
  UNIT=$SYSTEMD_DIR/$SERVICE_FILE
  sed -e "s|@PREFIX@|$PREFIX|g" -e "s|@USER@|$RUN_USER|g" -e "s|@GROUP@|$RUN_GROUP|g" "$UNIT_SRC" > "$UNIT"
  chmod 0644 "$UNIT" 2>/dev/null || true
  if command -v systemctl >/dev/null 2>&1; then
    systemctl daemon-reload
    systemctl enable "$SERVICE_NAME" >/dev/null 2>&1 || log "enable failed (non-fatal)"
    if [ "$DO_START" = 1 ]; then
      if ! systemctl restart "$SERVICE_NAME"; then
        log "restart failed; rolling back"
        rollback
        exit 1
      fi
      attempt=0
      while [ "$attempt" -lt 20 ]; do
        if systemctl is-active --quiet "$SERVICE_NAME"; then
          break
        fi
        attempt=$((attempt + 1))
        sleep 1
      done
      if ! systemctl is-active --quiet "$SERVICE_NAME"; then
        log "service did not become active; rolling back"
        rollback
        exit 1
      fi
    fi
  else
    log "systemctl not found; unit written to $UNIT but not started"
  fi
fi

PORT=${ADDR##*:}
log "installed to $PREFIX"
if [ "$DO_SYSTEMD" = 1 ]; then
  log "unit: $SYSTEMD_DIR/$SERVICE_FILE"
  log "status: systemctl status $SERVICE_NAME"
fi
log "smoke: curl -fsS http://127.0.0.1:$PORT/healthz"
