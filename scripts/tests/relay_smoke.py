"""Controlled IPv4 loopback smoke test for the native FreeTurn executables."""
import argparse
import contextlib
import pathlib
import signal
import socket
import socketserver
import subprocess
import tempfile
import threading
import time


class UdpEcho(socketserver.BaseRequestHandler):
    def handle(self):
        payload, sock = self.request
        sock.sendto(payload, self.client_address)


class TcpEcho(socketserver.StreamRequestHandler):
    def handle(self):
        while payload := self.rfile.readline():
            self.wfile.write(payload)


def free_port(kind):
    with socket.socket(type=kind) as sock:
        sock.bind(("127.0.0.1", 0))
        return f"127.0.0.1:{sock.getsockname()[1]}"


@contextlib.contextmanager
def process(args, log_file):
    with open(log_file, "w+", encoding="utf-8") as log:
        proc = subprocess.Popen(args, stdout=log, stderr=subprocess.STDOUT)
        try:
            yield proc
        finally:
            if proc.poll() is None:
                proc.send_signal(signal.SIGINT)
                try:
                    proc.wait(8)
                except subprocess.TimeoutExpired:
                    proc.kill()
                    proc.wait()
                    raise RuntimeError(f"process did not shut down: {args[0]}") from None


def roundtrip(mode, address, payload):
    if mode == "tcp":
        with socket.create_connection(address, timeout=1) as conn:
            conn.sendall(payload)
            return conn.makefile("rb").readline() == payload
    with socket.socket(type=socket.SOCK_DGRAM) as sock:
        sock.settimeout(1)
        sock.sendto(payload, address)
        return sock.recv(65536) == payload


def wait_for_traffic(mode, address, payload, proc):
    end = time.monotonic() + 8
    while time.monotonic() < end and proc.poll() is None:
        try:
            if roundtrip(mode, address, payload):
                return
        except OSError:
            time.sleep(0.1)
    raise RuntimeError(f"{mode}: no matching reply from the client listener")


def check(args, mode, root):
    kind = socket.SOCK_STREAM if mode == "tcp" else socket.SOCK_DGRAM
    echo_cls = socketserver.ThreadingTCPServer if mode == "tcp" else socketserver.ThreadingUDPServer
    handler = TcpEcho if mode == "tcp" else UdpEcho
    with echo_cls(("127.0.0.1", 0), handler) as echo:
        threading.Thread(target=echo.serve_forever, daemon=True).start()
        peer = free_port(socket.SOCK_DGRAM)
        echo_addr = f"127.0.0.1:{echo.server_address[1]}"
        common = ["-mode", mode, "-obf-profile", "rtpopus", "-obf-key", "01" * 32]
        server_args = [args.server, "-listen", peer, "-connect", echo_addr, *common]
        server_log = root / f"{mode}-server.log"
        try:
            with process(server_args, server_log):
                for cycle in range(args.cycles):
                    listen = free_port(kind)
                    client_args = [args.client, "-provider", "direct", "-n", "1",
                                   "-listen", listen, "-peer", peer, *common]
                    address = ("127.0.0.1", int(listen.rsplit(":", 1)[1]))
                    client_log = root / f"{mode}-client.log"
                    with process(client_args, client_log) as client:
                        wait_for_traffic(mode, address, f"cycle-{cycle}\n".encode(), client)
                        duration = args.seconds if cycle == args.cycles - 1 else 0
                        end = time.monotonic() + duration
                        index = 0
                        while time.monotonic() < end:
                            payload = f"packet-{index}\n".encode()
                            if not roundtrip(mode, address, payload):
                                raise RuntimeError(f"{mode}: payload changed")
                            index += 1
                            time.sleep(0.25)
                print(f"{mode} PASS ({args.cycles} cycles, {args.seconds} seconds)", flush=True)
        except RuntimeError as err:
            raise RuntimeError(f"{err}\n{server_log.read_text()}\n{client_log.read_text()}") from err
        finally:
            echo.shutdown()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--client", default="dist/client")
    parser.add_argument("--server", default="dist/server")
    parser.add_argument("--cycles", type=int, default=1)
    parser.add_argument("--seconds", type=int, default=0, help="continuous payload checks per mode")
    parser.add_argument("--mode", choices=("udp", "tcp", "both"), default="both")
    args = parser.parse_args()
    if args.cycles < 1 or args.seconds < 0:
        parser.error("--cycles must be positive and --seconds nonnegative")
    with tempfile.TemporaryDirectory(prefix="freeturn-smoke-") as directory:
        for mode in ("udp", "tcp") if args.mode == "both" else (args.mode,):
            check(args, mode, pathlib.Path(directory))


if __name__ == "__main__":
    main()
