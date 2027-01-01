# 下载站构建与测试

在仓库根目录建立 `dist/`，放入与 [release.json](../release.json) 匹配的 Windows 3D、ESP32、Windows 终端和 Linux 终端四个 ZIP，以及 Android APK。使用 Go 1.24 或更高版本、Python 3.11 或更高版本，从本目录运行以下命令。

```sh
go test ./...
go vet ./...
python3 -B package.py
```

构建脚本先检查客户端长度和 SHA-256，再编译静态 HTTP 服务，生成支持 `docker load` 的 Linux amd64 镜像及其校验文件。输出在 `../dist/`。默认监听 TCP 54322，以 65532 用户运行，只读取镜像中列出的客户端和校验清单。下载包与游戏服分别部署，无需连接数据库。

在 Linux x86-64 上运行 `python3 -B verify.py`，从镜像解包并启动临时回环服务，检查路由、字节区间、共享带宽、单 IP 与总并发限制、取消传输后回收名额。按[运行说明](../README.md#客户端下载站)启动容器后，可用 `curl -fsS http://127.0.0.1:54322/SHA256SUMS` 检查服务。

单 IP 的配额按连接来源计算。下载工具拆分出的每条并行请求分别占一个名额。仅使用 HEAD 查询文件元数据不占用下载名额。
