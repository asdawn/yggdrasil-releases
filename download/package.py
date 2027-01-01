"""Build a Linux/amd64 client mirror as a Docker load / OCI archive, offline."""
import gzip
import hashlib
import io
import json
import os
from pathlib import Path
import subprocess
import tarfile
import tempfile

SOURCE = Path(__file__).resolve().parent
ROOT = SOURCE.parent
DIST = ROOT / "dist"
NAME = "yggdrasil-downloads-linux-amd64.docker.tar.gz"
CLIENTS = (
    "Reliquia-PC-3D-Beta-Windows-x64.zip",
    "Reliquia-Android-Beta.apk",
    "yggdrasil-esp32-xiaomiao.zip",
    "yggdrasil-cui-windows-amd64.zip",
    "yggdrasil-cui-linux-amd64.zip",
)


def sha(data):
    if isinstance(data, bytes):
        return hashlib.sha256(data).hexdigest()
    with data.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def add(tar, name, data=None, mode=0o444):
    item = tarfile.TarInfo(name)
    item.mode = mode
    if data is None:
        item.type = tarfile.DIRTYPE
        tar.addfile(item)
    elif isinstance(data, bytes):
        item.size = len(data)
        tar.addfile(item, io.BytesIO(data))
    else:
        item.size = data.stat().st_size
        with data.open("rb") as f:
            tar.addfile(item, f)


def encode(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":")).encode()


def descriptor(kind, data):
    return {"mediaType": "application/vnd.oci.image." + kind,
            "digest": "sha256:" + sha(data),
            "size": len(data) if isinstance(data, bytes) else data.stat().st_size}


def blob(desc):
    return "blobs/sha256/" + desc["digest"].split(":")[1]


def build(temp):
    release = json.loads((ROOT / "release.json").read_text("utf-8"))
    version = release["version"]
    tag = "yggdrasil-downloads:" + version.removeprefix("v")
    expected = {a["name"]: a for a in release["artifacts"]}
    checksums = []
    for name in CLIENTS:
        path = DIST / name
        if path.is_symlink() or not path.is_file():
            raise ValueError(name)
        digest = sha(path)
        if expected[name]["sha256"] != digest or expected[name]["bytes"] != path.stat().st_size:
            raise ValueError("Incorrect client: " + name)
        checksums.append(digest + "  " + name + "\n")
    binary = temp / "client-http"
    subprocess.run(["go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false",
                    "-ldflags=-s -w -X main.version=" + version, "-o", binary, "."],
                   cwd=SOURCE, env=dict(os.environ, GOOS="linux", GOARCH="amd64", CGO_ENABLED="0"), check=True)
    goroot = Path(subprocess.check_output(["go", "env", "GOROOT"], text=True, cwd=SOURCE).strip())
    layer = temp / "layer.tar"
    with tarfile.open(layer, "w", format=tarfile.USTAR_FORMAT) as tar:
        add(tar, "client-http", binary, 0o555)
        add(tar, "Go-LICENSE", goroot / "LICENSE")
        add(tar, "files", mode=0o555)
        add(tar, "files/SHA256SUMS", "".join(checksums).encode("ascii"))
        for name in CLIENTS:
            add(tar, "files/" + name, DIST / name)
    layer_ref = descriptor("layer.v1.tar", layer)
    config = encode({
        "architecture": "amd64", "os": "linux",
        "config": {"User": "65532:65532", "Entrypoint": ["/client-http"],
                   "ExposedPorts": {"54322/tcp": {}},
                   "Labels": {"org.opencontainers.image.version": version,
                              "org.opencontainers.image.source": "https://github.com/asdawn/yggdrasil-releases"}},
        "rootfs": {"type": "layers", "diff_ids": [layer_ref["digest"]]},
        "history": [{"created_by": "COPY static HTTP server and verified clients"}]})
    cfg = descriptor("config.v1+json", config)
    manifest = encode({"schemaVersion": 2, "mediaType": "application/vnd.oci.image.manifest.v1+json",
                       "config": cfg, "layers": [layer_ref]})
    ref = descriptor("manifest.v1+json", manifest)
    ref["annotations"] = {"io.containerd.image.name": "docker.io/library/" + tag,
                          "org.opencontainers.image.ref.name": tag.split(":")[1]}
    legacy = [{"Config": blob(cfg), "RepoTags": [tag], "Layers": [blob(layer_ref)]}]
    archive = temp / NAME
    with archive.open("wb") as dst, gzip.GzipFile(filename="", fileobj=dst, mode="wb", mtime=0, compresslevel=1) as zipped, tarfile.open(fileobj=zipped, mode="w|") as tar:
        add(tar, "oci-layout", encode({"imageLayoutVersion": "1.0.0"}))
        add(tar, "index.json", encode({"schemaVersion": 2, "mediaType": "application/vnd.oci.image.index.v1+json", "manifests": [ref]}))
        add(tar, "manifest.json", encode(legacy))
        for meta, source in ((ref, manifest), (cfg, config), (layer_ref, layer)):
            add(tar, blob(meta), source)
    # Validate every stored blob before making the archive available.
    with tarfile.open(archive, "r|gz") as tar:
        found = set()
        for member in tar:
            if member.name.startswith("blobs/sha256/"):
                digest = hashlib.file_digest(tar.extractfile(member), "sha256").hexdigest()
                if member.name != "blobs/sha256/" + digest:
                    raise ValueError(member.name)
                found.add(member.name)
        if found != {blob(ref), blob(cfg), blob(layer_ref)}:
            raise ValueError("Incomplete archive")
    digest = sha(archive)
    archive.replace(DIST / NAME)
    (DIST / (NAME + ".sha256")).write_text(digest + "  " + NAME + "\n", "ascii", newline="\n")
    print(tag, (DIST / NAME).stat().st_size, digest)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(dir=DIST) as temp:
        build(Path(temp))
