#!/usr/bin/env bash
# Tunnel benchmark: memory and speed of net-merge and MultiPath on the same fake network.
# Topology from MultiPath's scripts/linux-lab.sh (MIT), without its 10 Mbit/s caps:
#
#   nb-pc  wan1 192.168.11.2 -- 192.168.11.1 nb-isp1 100.64.1.2 -- 100.64.1.1 \
#          wan2 192.168.12.2 -- 192.168.12.1 nb-isp2 100.64.2.2 -- 100.64.2.1 / nb-net
#   nb-net holds 1.1.1.1 and 8.8.8.8 (probe answers on :443) and 203.0.113.10 (iperf3, conns.py :9000)
#
# usage (root): bench.sh up | down | run LABEL [command to start the app inside nb-pc...]; see README.md
set -uo pipefail
ulimit -n 65536
D=$(dirname "$(realpath "$0")")
S=/tmp/nb
SRV=203.0.113.10
pc() { ip netns exec nb-pc "$@"; }

up() {
    down 2>/dev/null
    mkdir -p $S
    for ns in nb-pc nb-isp1 nb-isp2 nb-net; do ip netns add $ns; ip -n $ns link set lo up; done
    pc sysctl -qw net.ipv4.conf.all.rp_filter=2 net.ipv4.conf.default.rp_filter=2
    for n in 1 2; do
        ip link add wan$n netns nb-pc type veth peer name lan netns nb-isp$n
        ip link add uplink netns nb-isp$n type veth peer name isp$n netns nb-net
        ip -n nb-pc addr add 192.168.1$n.2/24 dev wan$n; ip -n nb-pc link set wan$n up
        ip -n nb-isp$n addr add 192.168.1$n.1/24 dev lan; ip -n nb-isp$n link set lan up
        ip -n nb-isp$n addr add 100.64.$n.2/30 dev uplink; ip -n nb-isp$n link set uplink up
        ip -n nb-net addr add 100.64.$n.1/30 dev isp$n; ip -n nb-net link set isp$n up
        ip -n nb-isp$n route add default via 100.64.$n.1
        ip netns exec nb-isp$n sysctl -qw net.ipv4.ip_forward=1
        ip netns exec nb-isp$n iptables -t nat -A POSTROUTING -o uplink -j MASQUERADE
    done
    pc ip route add default via 192.168.11.1 dev wan1 metric 100
    pc ip route add default via 192.168.12.1 dev wan2 metric 200
    for ip in 1.1.1.1 8.8.8.8 $SRV; do ip -n nb-net addr add $ip/32 dev lo; done
    ip netns exec nb-net setsid python3 -m http.server 443 --bind 0.0.0.0 --directory $S >$S/probe.log 2>&1 &
    ip netns exec nb-net setsid iperf3 -s >$S/iperf.log 2>&1 &
    ip netns exec nb-net setsid python3 "$D/conns.py" server 9000 >$S/conns.log 2>&1 &
    sleep 1
}

down() {
    pkill -f "conns.py server" ; pkill -f "iperf3 -s"; pkill -f "http.server 443"
    for ns in nb-pc nb-isp1 nb-isp2 nb-net; do ip netns del $ns 2>/dev/null; done
    true
}

rss() { [ -n "$PID" ] && awk '/VmRSS/{print $2}' /proc/$PID/status 2>/dev/null || echo -; }
hwm() { [ -n "$PID" ] && awk '/VmHWM/{print $2}' /proc/$PID/status 2>/dev/null || echo -; }
mb() { [ "$1" = - ] && echo - || awk -v k="$1" 'BEGIN{printf "%.0f", k/1024}'; }
ticks() { [ -n "$PID" ] && awk '{print $14+$15}' /proc/$PID/stat 2>/dev/null || echo 0; }
iperf() { # iperf ARGS -> Gbit/s and the app's CPU % (100 = one core)
    local t0 c0 out
    t0=$(date +%s.%N); c0=$(ticks)
    out=$(pc iperf3 -c $SRV -t 10 -J "$@" 2>/dev/null | jq -r '.end.sum_received.bits_per_second // 0')
    local c1 t1; c1=$(ticks); t1=$(date +%s.%N)
    awk -v b="$out" -v dc=$((c1 - c0)) -v dt="$(awk -v a="$t1" -v b="$t0" 'BEGIN{print a-b}')" -v hz="$(getconf CLK_TCK)" \
        'BEGIN{printf "%.2f Gbit/s, app CPU %.0f%%", b/1e9, dc/hz/dt*100}'
}

run() {
    local label=$1; shift
    PID=
    if [ $# -gt 0 ]; then
        ip netns exec nb-pc setsid "$@" >$S/$label.log 2>&1 &
        PID=$!
        sleep 12 # adapter up, links probed
        echo "routes: $(pc ip route | grep -cE '^(0|128)\.0\.0\.0/1') capture routes"
    fi
    echo "== $label"
    echo "idle RSS: $(mb "$(rss)") MB"
    echo "download 8 flows: $(iperf -P 8 -R)"
    echo "upload 8 flows:   $(iperf -P 8)"
    echo "download 1 flow:  $(iperf -P 1 -R)"
    echo "RSS after transfers: $(mb "$(rss)") MB (peak $(mb "$(hwm)") MB)"
    pc python3 "$D/conns.py" hold $SRV 9000 1000 20 >$S/hold.out &
    local h=$!
    sleep 15
    echo "1000 open connections: $(cat $S/hold.out), RSS $(mb "$(rss)") MB"
    wait $h
    sleep 15
    echo "15 s after closing them: RSS $(mb "$(rss)") MB"
    echo "churn: $(pc python3 "$D/conns.py" churn $SRV 9000 3000 50)"
    echo "final RSS $(mb "$(rss)") MB, peak $(mb "$(hwm)") MB"
    if [ -n "$PID" ]; then kill -INT $PID; sleep 3; kill -9 $PID 2>/dev/null; fi
    true
}

case ${1:-} in
up) up ;;
down) down ;;
run) shift; run "$@" ;;
*) echo "usage: bench.sh up | down | run LABEL [command...]"; exit 2 ;;
esac
