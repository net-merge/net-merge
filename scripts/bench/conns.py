"""Connection load for the tunnel benchmark.

  conns.py server PORT          accept forever; echo one line per connection, keep it open
  conns.py hold HOST PORT N SEC open N connections, keep them SEC seconds, then close them
  conns.py churn HOST PORT N W  N short connections (send, read the echo, close) over W threads
"""
import socket
import sys
import threading
import time


def server(port):
    ls = socket.socket()
    ls.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    ls.bind(("0.0.0.0", port))
    ls.listen(4096)

    def handle(c):
        try:
            data = c.recv(64)
            if data:
                c.sendall(data)
            while c.recv(4096):  # hold until the client closes
                pass
        except OSError:
            pass
        c.close()

    while True:
        c, _ = ls.accept()
        threading.Thread(target=handle, args=(c,), daemon=True).start()


def hold(host, port, n, sec):
    socks, failed = [], 0
    t0 = time.time()
    for _ in range(n):
        try:
            s = socket.create_connection((host, port), timeout=10)
            s.sendall(b"x\n")
            s.recv(8)
            socks.append(s)
        except OSError:
            failed += 1
    print(f"open={len(socks)} failed={failed} open_s={time.time() - t0:.1f}", flush=True)
    time.sleep(sec)
    for s in socks:
        s.close()


def churn(host, port, n, workers):
    left = [n]
    lock = threading.Lock()
    failed = [0]

    def work():
        while True:
            with lock:
                if left[0] == 0:
                    return
                left[0] -= 1
            try:
                s = socket.create_connection((host, port), timeout=10)
                s.sendall(b"x\n")
                s.recv(8)
                s.close()
            except OSError:
                with lock:
                    failed[0] += 1

    t0 = time.time()
    ts = [threading.Thread(target=work) for _ in range(workers)]
    for t in ts:
        t.start()
    for t in ts:
        t.join()
    dt = time.time() - t0
    print(f"conns={n} failed={failed[0]} secs={dt:.1f} per_sec={n / dt:.0f}", flush=True)


if __name__ == "__main__":
    cmd, a = sys.argv[1], sys.argv[2:]
    if cmd == "server":
        server(int(a[0]))
    elif cmd == "hold":
        hold(a[0], int(a[1]), int(a[2]), float(a[3]))
    elif cmd == "churn":
        churn(a[0], int(a[1]), int(a[2]), int(a[3]))
