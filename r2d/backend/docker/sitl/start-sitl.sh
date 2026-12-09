#!/bin/bash
set -euo pipefail

/ardupilot/arducopter -S -I0 --home -35.363261,149.165230,584,353 --model + --speedup 1 --defaults /ardupilot/copter.parm &
SITL_PID=$!
MAVPROXY_PID=''
cleanup() {
  trap - TERM INT EXIT
  if [ -n "$MAVPROXY_PID" ]; then kill "$MAVPROXY_PID" 2>/dev/null || true; fi
  kill "$SITL_PID" 2>/dev/null || true
  wait "$MAVPROXY_PID" 2>/dev/null || true
  wait "$SITL_PID" 2>/dev/null || true
}
trap cleanup TERM INT EXIT

ready=0
for _ in $(seq 1 60); do
  if ! kill -0 "$SITL_PID" 2>/dev/null; then
    wait "$SITL_PID"
  fi
  if (exec 3<>/dev/tcp/127.0.0.1/5760) 2>/dev/null; then
    ready=1
    break
  fi
  sleep 1
done
if [ "$ready" -ne 1 ]; then
  exit 1
fi

mavproxy.py --master tcp:127.0.0.1:5760 --out "udp:${MAV_OUT}:14550" --non-interactive &
MAVPROXY_PID=$!
wait -n "$SITL_PID" "$MAVPROXY_PID"
