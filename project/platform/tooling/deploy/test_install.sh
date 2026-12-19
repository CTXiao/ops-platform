#!/bin/sh
# Offline installer regression test: install, upgrade preservation, rollback.
set -eu

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT HUP INT TERM

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_file() { [ -f "$1" ] || fail "missing file: $1"; }
assert_exec() { [ -x "$1" ] || fail "not executable: $1"; }
assert_contains() { grep -q -- "$2" "$1" || fail "$1 does not contain: $2"; }

BUNDLE=$TMP/bundle
mkdir -p "$BUNDLE/bin" "$BUNDLE/platform/core/store/schema" "$BUNDLE/web" "$BUNDLE/conf" "$BUNDLE/deploy"
cat > "$BUNDLE/bin/ops-platform" <<'EOF'
#!/bin/sh
echo v1
EOF
chmod 0755 "$BUNDLE/bin/ops-platform"
printf '%s\n' '{"schema_version":"2.0"}' > "$BUNDLE/platform/00_manifest.json"
: > "$BUNDLE/platform/core/store/schema/001_init.sql"
printf '<html>ok</html>\n' > "$BUNDLE/web/index.html"
printf 'server: {}\n' > "$BUNDLE/conf/config.example.yaml"
cp "$HERE/install.sh" "$HERE/ops-platform.service" "$HERE/README.md" "$BUNDLE/deploy/"

mkdir -p "$TMP/fakebin"
cat > "$TMP/fakebin/systemctl" <<'EOF'
#!/bin/sh
printf '%s\n' "$*" >> "${SYSTEMCTL_LOG:?}"
case "$1" in
  is-active) exit "${FAKE_ACTIVE_EXIT:-0}" ;;
  restart) exit "${FAKE_RESTART_EXIT:-0}" ;;
esac
exit 0
EOF
chmod 0755 "$TMP/fakebin/systemctl"

PREFIX=$TMP/opt
SYSTEMD_DIR=$TMP/systemd
run_install() {
  PATH="$TMP/fakebin:$PATH" SYSTEMCTL_LOG="$TMP/systemctl.log" FAKE_ACTIVE_EXIT="${FAKE_ACTIVE_EXIT:-0}" FAKE_RESTART_EXIT="${FAKE_RESTART_EXIT:-0}" sh "$BUNDLE/deploy/install.sh" --prefix "$PREFIX" --bundle "$BUNDLE" --systemd-dir "$SYSTEMD_DIR" --skip-user "$@"
}

run_install --no-start
assert_exec "$PREFIX/bin/ops-platform"
assert_file "$PREFIX/platform/00_manifest.json"
assert_file "$PREFIX/web/index.html"
assert_file "$PREFIX/deploy/ops-platform.service"
assert_contains "$TMP/systemd/ops-platform.service" "$PREFIX"
assert_contains "$TMP/systemctl.log" "daemon-reload"
assert_contains "$TMP/systemctl.log" "enable ops-platform"

printf 'keep\n' > "$PREFIX/data/keep.txt"
printf 'OPS_ADDR=:9090\nOPS_AUTH=proxy\n' > "$PREFIX/conf/ops-platform.env"
printf '#!/bin/sh\necho v2\n' > "$BUNDLE/bin/ops-platform"
chmod 0755 "$BUNDLE/bin/ops-platform"
run_install --no-start
assert_contains "$PREFIX/bin/ops-platform" "v2"
assert_contains "$PREFIX/data/keep.txt" "keep"
assert_contains "$PREFIX/conf/ops-platform.env" ":9090"
[ -d "$PREFIX/.backup" ] || fail "missing backup directory"

printf '#!/bin/sh\necho v3\n' > "$BUNDLE/bin/ops-platform"
chmod 0755 "$BUNDLE/bin/ops-platform"
set +e
FAKE_RESTART_EXIT=1 run_install
status=$?
set -e
[ "$status" -ne 0 ] || fail "a failed restart should fail the install"
assert_contains "$PREFIX/bin/ops-platform" "v2"

PREFIX=$TMP/opt2
SYSTEMD_DIR=$TMP/systemd2
run_install --no-systemd --no-start
assert_exec "$PREFIX/bin/ops-platform"
[ ! -f "$SYSTEMD_DIR/ops-platform.service" ] || fail "--no-systemd must not write a unit"

printf 'ok: install/upgrade/rollback\n'
