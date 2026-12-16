#!/usr/bin/env bash
# mech 击杀播报器 启停脚本（Go 版）
#   ./run.sh start | stop | status | log
set -u
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN="$DIR/mech-notice-bot"
PIDF="$DIR/kill_notifier.pid"
OUT="$DIR/notifier.out"
CONFIG="${MECH_CONFIG:-$DIR/config.yaml}"

alive() { [ -f "$PIDF" ] && kill -0 "$(cat "$PIDF")" 2>/dev/null; }

build() {
  if [ ! -x "$BIN" ]; then
    echo "building $BIN ..."
    (cd "$DIR" && go build -o "$BIN" .) || exit 1
  fi
}

case "${1:-status}" in
  start)
    if alive; then echo "already running pid=$(cat "$PIDF")"; exit 0; fi
    build
    cd "$DIR" || exit 1
    setsid "$BIN" --config "$CONFIG" >>"$OUT" 2>&1 < /dev/null &
    echo $! > "$PIDF"
    echo "started pid=$(cat "$PIDF")"
    ;;
  stop)
    if alive; then kill "$(cat "$PIDF")" && echo "stopped pid=$(cat "$PIDF")"; else echo "not running"; fi
    rm -f "$PIDF"
    ;;
  status)
    if alive; then echo "running pid=$(cat "$PIDF")"; else echo "not running"; fi
    tail -n 3 "$OUT" 2>/dev/null
    ;;
  log) tail -f "$OUT" ;;
  *) echo "usage: $0 start|stop|status|log"; exit 2 ;;
esac
