# Tunnel benchmark

Memory and speed of system-wide mode on a fake network, so a change to the tunnel can be measured
before and after. Linux only (network namespaces); run it in a VM.

```
nb-pc  wan1 192.168.11.2 -- nb-isp1 (NAT) --\
       wan2 192.168.12.2 -- nb-isp2 (NAT) ---- nb-net: 1.1.1.1 and 8.8.8.8 (probe answers on :443),
                                                       203.0.113.10 (iperf3, conns.py on :9000)
```

The topology comes from MultiPath's `scripts/linux-lab.sh` (MIT), without its 10 Mbit/s caps, so the
app under test is the limit (the network alone carries about 270 Gbit/s).

## Run

Needs `iperf3`, `jq`, `python3`, root.

```sh
sudo scripts/bench/bench.sh up
sudo scripts/bench/bench.sh run direct          # the network without any app
sudo scripts/bench/bench.sh run net-merge ./net-merge run -include wan1,wan2 \
    -state-dir /tmp/nb/nm-state -log /tmp/nb/nm.log -stats 0
sudo scripts/bench/bench.sh down
```

`run LABEL COMMAND...` starts the app inside `nb-pc`, waits 12 s, then measures: idle memory,
iperf3 download and upload with 8 flows and download with 1 flow (with the app's CPU, 100% = one
core), memory with 1000 open connections and 15 s after closing them, and 3000 short connections
over 50 threads. Run each app twice and ignore a run that overlapped other load (a compile halved
the numbers once).

## Results, 2026-12-10

Lima VM, Ubuntu 24.04 aarch64, 4 vCPU, 6 GB. net-merge 0.4.4 (MTU 9000, gVisor) against MultiPath
1.2.0, commit f51a6b2 (Rust, `ipstack`, MTU 1500, `--headless`). Steady runs:

| | net-merge 0.4.4 | MultiPath 1.2.0 |
|---|---|---|
| Download, 8 flows | 25 Gbit/s, 2.7 cores | 5.2 Gbit/s, 1.9 cores |
| Upload, 8 flows | 26.5 Gbit/s, 2.9 cores | 2.0 Gbit/s, 2.0 cores |
| Download, 1 flow | 11.5 Gbit/s | 4.9 Gbit/s |
| Memory idle | 16 MB | 38 MB |
| Memory, 1000 open connections | 70 MB | 79 to 107 MB |
| 15 s after closing them | 72 MB | 80 to 107 MB |
| Peak during the transfers | 156 MB | 79 to 117 MB |
| Short connections per second | about 9,200 | about 7,500 to 9,200 |

The direct path did 273 Gbit/s and 11,400 connections per second. Not measured: Windows (Wintun).
