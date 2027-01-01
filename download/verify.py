"""Exercise the exact files in the Docker archive on an amd64 Linux host."""
import concurrent.futures
import hashlib
import http.client
import json
from pathlib import Path
import socket
import subprocess
import tarfile
import tempfile
import time

DIST = Path(__file__).resolve().parents[1] / "dist"
archive = DIST / "yggdrasil-downloads-linux-amd64.docker.tar.gz"


def extract(root):
    with tarfile.open(archive) as tar:
        entry = json.load(tar.extractfile("manifest.json"))[0]
        cfg = json.load(tar.extractfile(entry["Config"]))
        assert cfg["config"]["User"] == "65532:65532"
        assert cfg["config"]["ExposedPorts"] == {"54322/tcp": {}}
        assert cfg["config"]["Entrypoint"] == ["/client-http"]
        assert entry["Layers"][0].endswith(cfg["rootfs"]["diff_ids"][0].split(":")[1])
        with tarfile.open(fileobj=tar.extractfile(entry["Layers"][0]), mode="r|") as layer:
            for member in layer:
                assert member.name in ("client-http", "Go-LICENSE", "files", "files/SHA256SUMS") or (
                    member.name.startswith("files/") and (member.name.endswith(".zip") or member.name == "files/Reliquia-Android-Beta.apk"))
                layer.extract(member, root, filter="data")
    checks = (root / "files/SHA256SUMS").read_text().splitlines()
    assert len(checks) == 5
    for row in checks:
        digest, name = row.split("  ")
        with (root / "files" / name).open("rb") as data:
            assert hashlib.file_digest(data, "sha256").hexdigest() == digest
    return "/" + checks[0].split("  ")[1]


def verify(root, path):
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]

    def call(url, ip=1, part=None, status=200, method="GET"):
        c = http.client.HTTPConnection("127.0.0.1", port, timeout=10, source_address=("127.0.0." + str(ip), 0))
        try:
            headers = {"X-Forwarded-For": "203.0.113.1"}
            if part:
                headers["Range"] = part
            c.request(method, url, headers=headers)
            response = c.getresponse()
            assert response.status == status, (response.status, status)
            return response.read()
        finally:
            c.close()

    server = subprocess.Popen([root / "client-http", "-dir", root / "files", "-listen", f"127.0.0.1:{port}"], cwd=root)
    try:
        for _ in range(100):
            try:
                html = call("/").decode()
                assert html.count("download aria-label=") == 5
                break
            except OSError:
                time.sleep(.1)
        else:
            raise RuntimeError("did not start")
        assert call("/Reliquia-Android-Beta.apk", part="bytes=0-3", status=206) == b"PK\x03\x04"
        assert call("/SHA256SUMS") == (root / "files/SHA256SUMS").read_bytes()
        assert call(path, method="HEAD") == b""
        call("/yggdrasil-server-linux-amd64.docker.tar.gz", status=404)
        call("/%2e%2e/client-http", status=404)
        call(path, method="PUT", status=405)
        call(path, part="bytes=0-5,6-7", status=416)
        with (root / "files" / path[1:]).open("rb") as f:
            f.seek(32091)
            assert call(path, part="bytes=32091-33999", status=206) == f.read(1909)
        print("PASS index, checksums, allowlist, methods, ranges", flush=True)
        with concurrent.futures.ThreadPoolExecutor(max_workers=10) as pool:
            start = time.monotonic()
            pending = [pool.submit(call, path, i // 2 + 1, "bytes=0-1499999", 206) for i in range(10)]
            time.sleep(.4)
            call(path, ip=22, status=429)
            call(path, ip=1, status=429)
            data = [task.result() for task in pending]
            elapsed = time.monotonic() - start
            assert all(len(d) == 1_500_000 and d == data[0] for d in data)
            speed = sum(map(len, data)) / elapsed
            print("10 concurrent transfers, bytes/s:", round(speed), flush=True)
            assert speed <= 5_000_000
        holds = []
        for _ in range(2):
            c = http.client.HTTPConnection("127.0.0.1", port, timeout=5)
            c.request("GET", path)
            response = c.getresponse()
            assert response.status == 200
            holds.append((c, response))
        call(path, status=429)
        assert len(call(path, ip=2, part="bytes=10-79", status=206)) == 70
        for c, response in holds:
            response.close()
            c.close()
        time.sleep(.3)
        assert len(call(path, part="bytes=0-63", status=206)) == 64
        print("PASS per-IP limit, global limit, canceled requests return slots", flush=True)
    finally:
        server.terminate()
        server.wait(timeout=6)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as folder:
        base = Path(folder)
        verify(base, extract(base))
