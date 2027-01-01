# 遗迹传说 · 测试版下载

[**下载 0.1.0-beta.4-touch**](https://github.com/asdawn/yggdrasil-releases/releases/tag/v0.1.0-beta.4-touch)　·　[SHA-256 校验值](SHA256SUMS)　·　[版本清单](release.json)　·　[开服、客户端与刷机说明](readme.txt)　·　[源码与联机说明](https://github.com/asdawn/yggdrasil-next/blob/e41bad6a64a74d17ccde4ddfcbb36b8693c75c22/next/doc/BETA.md)

**安卓触控版**　支持横屏安全区自适应、进城世界地图、四格物品栏、拖放装备及技能连击。点地移动，点怪普攻，右侧技能按钮可拖动瞄准。长按底栏物品格可更换绑定，长按技能格可设置连击。

**PC 操作**　C 打开左侧人物属性，V 打开右侧人物装备与行囊，Z 查看任务和消息。1–4 使用快捷物品，右击格子更换。点击当前技能图标或按 Alt+1 至 Alt+6 选择技能，右键施放。公共野外可使用回城卷轴，每张 80 AQUA。

**只想在 Windows 上试玩？** 下载 3D 版，完整解压后双击 `Play.exe`。单机模式自带本地服务端。连接已有服务器请打开 `Online.cmd`。

| 下载 | 适用设备 | 源码版本 |
| --- | --- | --- |
| [Android APK](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.4-touch/Reliquia-Android-Beta.apk) | ARM64、x86_64，横屏，版本号 7 | [54d4088](https://github.com/asdawn/yggdrasil-client-android/commit/54d40889c60e76adf51846f1234ffaa674707a61) |
| [3D 客户端](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.4-touch/Reliquia-PC-3D-Beta-Windows-x64.zip) | Windows x64，单机和联机 | [d32355a](https://github.com/asdawn/yggdrasil-client-3d/commit/d32355a2c273f5f810fc09bdc55e9640a5be2ca5) |
| [Docker 服务端 · AMD64](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.4-touch/yggdrasil-server-linux-amd64.docker.tar.gz) | Linux amd64 离线镜像，支持 SQLite 和 PostgreSQL | [e41bad6](https://github.com/asdawn/yggdrasil-next/commit/e41bad6a64a74d17ccde4ddfcbb36b8693c75c22) |
| [Docker 服务端 · ARM64](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.4-touch/yggdrasil-server-linux-arm64.docker.tar.gz) | Linux ARM64 离线镜像，支持 SQLite 和 PostgreSQL | [e41bad6](https://github.com/asdawn/yggdrasil-next/commit/e41bad6a64a74d17ccde4ddfcbb36b8693c75c22) |
| [小喵机固件](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.4-touch/yggdrasil-esp32-xiaomiao.zip) | 经典 ESP32，含应用和整机固件 | [49c11c0](https://github.com/asdawn/yggdrasil-client-esp/commit/49c11c0cd14b0a718dbb16ff1d220f21f296e420) |
| [终端版 · Windows](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.4-touch/yggdrasil-cui-windows-amd64.zip) | Windows x64，需要独立服务端 | [84d80f5](https://github.com/asdawn/yggdrasil-client-cui/commit/84d80f56137e3d36a7154c16638c1d3cb59c5ac6) |
| [终端版 · Linux](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.4-touch/yggdrasil-cui-linux-amd64.zip) | Linux amd64，需要独立服务端 | [84d80f5](https://github.com/asdawn/yggdrasil-client-cui/commit/84d80f56137e3d36a7154c16638c1d3cb59c5ac6) |

GitHub 自动生成的 Source code 压缩包只包含本仓库的说明和清单，游戏程序在上表中下载。

## 客户端下载站

[下载 Linux amd64 镜像](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.4-touch/yggdrasil-downloads-linux-amd64.docker.tar.gz) · [镜像 SHA-256](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.4-touch/yggdrasil-downloads-linux-amd64.docker.tar.gz.sha256) · [构建与测试](download/)

镜像内置本批五份客户端，导入后即可离线提供下载。首页和客户端校验清单分别位于 `/` 与 `/SHA256SUMS`，不开放服务端镜像和存档。客户端文件支持单区间断点续传。

```sh
sha256sum -c yggdrasil-downloads-linux-amd64.docker.tar.gz.sha256
docker image load -i yggdrasil-downloads-linux-amd64.docker.tar.gz
docker run -d --name yggdrasil-downloads --read-only --cap-drop=ALL \
  --security-opt=no-new-privileges --restart unless-stopped \
  -p 54322:54322 yggdrasil-downloads:0.1.0-beta.4-touch
```

打开 `http://服务器地址:54322/`。每个容器的全部下载共享 5 MB/s（5,000,000 字节/秒），最多同时 10 路，每个来源 IP 最多 2 路。超限返回 HTTP 429，可在 3 秒后重试。服务按直接连接的 IP 计数，不信任客户端提交的转发头。反向代理或共享出口下的用户可能共用配额。

## 开服

用 `uname -m` 选择架构。`x86_64` 用 AMD64 镜像，`aarch64` 或 `arm64` 用 ARM64 镜像。两者均使用 TCP 54321，规则、存档格式和启动参数相同。[持久化开服步骤](readme.txt) 同时适用于两个版本。下载站镜像目前仅提供 AMD64。

ARM64 主机先导入以下文件。使用下方命令时跳过 AMD64 导入步骤，并将两处游戏镜像名改为 `yggdrasil-next-server:0.1.0-beta.4-atlas-arm64`。

```sh
sha256sum -c yggdrasil-server-linux-arm64.docker.tar.gz.sha256
docker image load -i yggdrasil-server-linux-arm64.docker.tar.gz
docker image inspect yggdrasil-next-server:0.1.0-beta.4-atlas-arm64 --format '{{.Os}}/{{.Architecture}}'
```

以下命令在 Linux x86-64 主机启动本机试玩服。首次运行会在容器内创建**临时 SQLite 世界**，停止后账号和进度会一起清除。

```sh
docker image load -i yggdrasil-server-linux-amd64.docker.tar.gz
docker run --rm -d --name yggdrasil-beta --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,nodev,size=128m,mode=1777 \
  -p 127.0.0.1:54321:54321 -p 127.0.0.1:17781:17781 \
  yggdrasil-next-server:0.1.0-beta.4-atlas
curl http://127.0.0.1:17781/healthz
```

看到 `ok build=next` 后即可连接 `127.0.0.1:54321`。停止临时服用 `docker stop yggdrasil-beta`。如需局域网联机，将第一条端口映射里的 `127.0.0.1` 替换为主机的局域网地址，健康检查仍留在本机。登录口令以明文传输，请在可信网络中使用独立的测试口令。

需要持久化时，先按[服务端部署说明](https://github.com/asdawn/yggdrasil-next/blob/e41bad6a64a74d17ccde4ddfcbb36b8693c75c22/next/src/deploy/NEXT.md)准备独立 PostgreSQL 数据库，设置容器可访问的 `YGG_POSTGRES_DSN`。以下命令从主机环境传递连接串，只在第一次初始化空库时使用 `-init`。重启已有世界时去掉最后的 `-init`。

```sh
docker run --rm -d --name yggdrasil-pg --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,nodev,size=128m,mode=1777 \
  -p 127.0.0.1:54321:54321 -p 127.0.0.1:17781:17781 \
  -e YGG_POSTGRES_DSN yggdrasil-next-server:0.1.0-beta.4-atlas \
  -listen 0.0.0.0:54321 -http 0.0.0.0:17781 -store postgres \
  -terrain3d /game/settings/terrain3d/royalia.json -init
```

## 客户端操作

- **PC 3D** 支持鼠标点地移动、左键普攻、右键技能。按 Esc 打开系统菜单。可从草原农田的乳狼开始测试，坐标为 (22,32)、(24,32) 和 (28,36)。
- **终端版** 解压后在 UTF-8 终端中进入目录，Windows 运行 `play.cmd -server 127.0.0.1:54321`，Linux 运行 `./play.sh -server 127.0.0.1:54321`。推荐 120×40。按 R 注册或 L 登录，进入名册后按 N 创角。用 PgUp 出城，空格普攻，F 拾取，I 打开行囊。
- **小喵机** 先备份并核对板型和分区。兼容的经典 ESP32 4 MB 设备可将 `firmware-merged.bin` 从 `0x0` 整机烧录，原程序和配网数据会被覆盖。只更新兼容应用区时将 `firmware.bin` 写入 `0x10000`。两种方式选一种。详见[烧录说明](https://github.com/asdawn/yggdrasil-client-esp/tree/49c11c0cd14b0a718dbb16ff1d220f21f296e420)。
- 终端版和掌机请使用 48 格行囊角色。已启用多格行囊的角色请用 3D 版登录。

## 校验与测试范围

使用 Windows PowerShell 的 `Get-FileHash -Algorithm SHA256 文件名` 对照校验值。Linux 下载全部附件后，在同一目录运行 `sha256sum -c SHA256SUMS`。

安卓包已校验签名、文件完整性和触控坐标。Redmi K70 上复核了迈锡尼地面纹理。PC 版沿用 Beta 4 美术更新包，游戏服务端沿用 Beta 4 Atlas。ESP32 固件保持原版本。

ARM64 与 AMD64 来自同一个服务端提交。已核对镜像配置、规则和文件摘要，并在 QEMU 中运行 ARM64 镜像内的程序，验证建档、重开存档、网络、健康检查和使用当前规则的 Linux 终端版登录。尚未在实体 ARM64 设备上验证 Docker 容器。

旧终端包随附的规则会导致登录失败。请按 [使用说明第 5 节](readme.txt) 更新终端版 settings 后再连接。
