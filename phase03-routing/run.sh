#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
project="route03-$$"
dc(){ docker.exe compose -p "$project" "$@"; }
r(){ dc exec -T router "$@"; }
client(){ dc exec -T client "$@"; }
trap 'dc down' EXIT
export WSLENV=LAB_FORWARD:${WSLENV:-}
export LAB_FORWARD=0
dc up -d --no-build --pull never
date -Iseconds
r uname -r
r nft --version
r ip -br a
client ip route del default
dc exec -T server ip route del default
r ip route del default
client ip route add 10.203.42.0/24 via 10.203.41.2
dc exec -T server ip route add 10.203.41.0/24 via 10.203.42.2
client ip route get 10.203.42.3
dc exec -T server ip route get 10.203.41.3
probe(){
 echo "=== $1 ==="
 r sh -es <<'SH' &
for net in 41 42; do
 dev=$(ip route get 10.203.$net.3 | awk '{print $3;exit}')
 echo "$net $dev"
 tcpdump --immediate-mode -l -nn -i "$dev" icmp >/tmp/$net.out 2>/tmp/$net.err </dev/null &
 echo $! >/tmp/$net.pid
done
sleep .5
for net in 41 42; do grep -q listening /tmp/$net.err || { cat /tmp/$net.err; exit 1; }; done
wait
SH
 cap=$!
 sleep 2
 status=0
 client ping -c 1 -W 1 10.203.42.3 || status=$?
 client ip neigh
 sleep 1
 r sh -es <<'SH'
for net in 41 42; do
 kill -INT "$(cat /tmp/$net.pid)"
 sleep .2
 cat /tmp/$net.err
 echo "side $net"
 cat /tmp/$net.out
done
SH
 wait "$cap"
 [[ $status == "$2" ]]
}
r sysctl net.ipv4.ip_forward
probe off 1
export LAB_FORWARD=1
dc up -d --no-build --pull never --force-recreate router
r ip route del default
r sysctl net.ipv4.ip_forward
r nft -f - <<'NFT'
table ip lab {
 chain forward {
  type filter hook forward priority 0; policy drop;
  ip protocol icmp counter accept
 }
}
NFT
probe allow 0
r nft list table ip lab
r nft insert rule ip lab forward icmp type echo-request counter drop
probe deny 1
r nft list table ip lab
echo PASS
