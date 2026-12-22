#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
tmp=$(mktemp -d)
pid=
cleanup() {
 if [[ -n $pid ]]; then kill -INT "$pid" 2>/dev/null || true; wait "$pid" || true; fi
 rm -f "$tmp"/{lab,trace.pcap,status}
 rmdir "$tmp"
}
trap cleanup EXIT
go build -o "$tmp/lab" ./cmd/lab
LC_ALL=C tcpdump -U -ni lo -w "$tmp/trace.pcap" 'host 127.0.0.1 and (tcp port 49021 or udp port 49021)' 2>"$tmp/status" &
pid=$!
for i in {1..50}; do
 grep -q 'listening on' "$tmp/status" && break
 sleep .1
done
grep -q 'listening on' "$tmp/status" || { cat "$tmp/status"; exit 1; }
"$tmp/lab"
sleep 1.5
kill -INT "$pid"
wait "$pid"
pid=
cat "$tmp/status"
tcpdump -nn -tttt -r "$tmp/trace.pcap"
