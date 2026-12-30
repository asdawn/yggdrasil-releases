# 遗迹传说 · 测试版下载

[**下载 0.1.0-beta.2-town**](https://github.com/asdawn/yggdrasil-releases/releases/tag/v0.1.0-beta.2-town)　·　[SHA-256 校验值](SHA256SUMS)　·　[版本清单](release.json)　·　[源码与联机说明](https://github.com/asdawn/yggdrasil-next/blob/v0.1.0-beta.2-town/next/doc/BETA.md)

**本次更新**　三城铁匠提供武器店和装备店，药商提供道具店和回城卷轴。英灵可收起三件初始绑定装备，按剑士规则穿戴普通装备并获得掉落，经验与熟练度仍翻倍。PC 版联机请一并更新游戏服务端与客户端。小喵机固件同步物品名称，终端版沿用上版。

**PC 操作**　C 打开左侧人物属性，V 打开右侧人物装备与行囊，Z 查看任务和消息。1–4 使用快捷物品，右击格子更换。点击当前技能图标或按 Alt+1 至 Alt+6 选择技能，右键施放。公共野外可使用回城卷轴，每张 80 AQUA。

**只想在 Windows 上试玩？** 下载 3D 版，完整解压后双击 `Play.exe`。单机模式自带本地服务端。连接已有服务器请打开 `Online.cmd`。

| 下载 | 适用设备 | 源码版本 |
| --- | --- | --- |
| [3D 客户端](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.2-town/Reliquia-PC-3D-Beta-Windows-x64.zip) | Windows x64，单机和联机 | [c44e0d7](https://github.com/asdawn/yggdrasil-client-3d/commit/c44e0d704c76fa84b19a7438afd8e9accc20bd1d) |
| [Docker 服务端](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.2-town/yggdrasil-server-linux-amd64.docker.tar.gz) | Linux amd64 离线镜像，支持 SQLite 和 PostgreSQL | [d92a00e](https://github.com/asdawn/yggdrasil-next/commit/d92a00eb8d488b6bf1297e873b2ebe0ca88c508d) |
| [小喵机固件](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.2-town/yggdrasil-esp32-xiaomiao.zip) | 经典 ESP32，含应用和整机固件 | [49c11c0](https://github.com/asdawn/yggdrasil-client-esp/commit/49c11c0cd14b0a718dbb16ff1d220f21f296e420) |
| [终端版 · Windows](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.2-town/yggdrasil-cui-windows-amd64.zip) | Windows x64，需要独立服务端 | [84d80f5](https://github.com/asdawn/yggdrasil-client-cui/commit/84d80f56137e3d36a7154c16638c1d3cb59c5ac6) |
| [终端版 · Linux](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.2-town/yggdrasil-cui-linux-amd64.zip) | Linux amd64，需要独立服务端 | [84d80f5](https://github.com/asdawn/yggdrasil-client-cui/commit/84d80f56137e3d36a7154c16638c1d3cb59c5ac6) |

Android 版目前只有[源码和构建说明](https://github.com/asdawn/yggdrasil-client-android)，本批没有 APK 或 AAB。GitHub 自动生成的 Source code 压缩包只包含本仓库的说明和清单，游戏程序在上表中下载。

## 客户端下载站

[下载 Linux amd64 镜像](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.2-town/yggdrasil-downloads-linux-amd64.docker.tar.gz) · [镜像 SHA-256](https://github.com/asdawn/yggdrasil-releases/releases/download/v0.1.0-beta.2-town/yggdrasil-downloads-linux-amd64.docker.tar.gz.sha256) · [构建与测试](download/)

镜像内置本批四份客户端，导入后即可离线提供下载。首页和客户端校验清单分别位于 `/` 与 `/SHA256SUMS`，不开放服务端镜像和存档。客户端文件支持单区间断点续传。

```sh
sha256sum -c yggdrasil-downloads-linux-amd64.docker.tar.gz.sha256
docker image load -i yggdrasil-downloads-linux-amd64.docker.tar.gz
docker run -d --name yggdrasil-downloads --read-only --cap-drop=ALL \
  --security-opt=no-new-privileges --restart unless-stopped \
  -p 54322:54322 yggdrasil-downloads:0.1.0-beta.2-town
```

打开 `http://服务器地址:54322/`。每个容器的全部下载共享 5 MB/s（5,000,000 字节/秒），最多同时 10 路，每个来源 IP 最多 2 路。超限返回 HTTP 429，可在 3 秒后重试。服务按直接连接的 IP 计数，不信任客户端提交的转发头。反向代理或共享出口下的用户可能共用配额。

## 开服

以下命令在 Linux x86-64 主机启动本机试玩服。首次运行会在容器内创建**临时 SQLite 世界**，停止后账号和进度会一起清除。

```sh
docker image load -i yggdrasil-server-linux-amd64.docker.tar.gz
docker run --rm -d --name yggdrasil-beta --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,nodev,size=128m,mode=1777 \
  -p 127.0.0.1:54321:54321 -p 127.0.0.1:17781:17781 \
  yggdrasil-next-server:0.1.0-beta.2-town
curl http://127.0.0.1:17781/healthz
```

看到 `ok build=next` 后即可连接 `127.0.0.1:54321`。停止临时服用 `docker stop yggdrasil-beta`。如需局域网联机，将第一条端口映射里的 `127.0.0.1` 替换为主机的局域网地址，健康检查仍留在本机。登录口令以明文传输，请在可信网络中使用独立的测试口令。

需要持久化时，先按[服务端部署说明](https://github.com/asdawn/yggdrasil-next/blob/v0.1.0-beta.2-town/next/src/deploy/NEXT.md)准备独立 PostgreSQL 数据库，设置容器可访问的 `YGG_POSTGRES_DSN`。以下命令从主机环境传递连接串，只在第一次初始化空库时使用 `-init`。重启已有世界时去掉最后的 `-init`。

```sh
docker run --rm -d --name yggdrasil-pg --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,nodev,size=128m,mode=1777 \
  -p 127.0.0.1:54321:54321 -p 127.0.0.1:17781:17781 \
  -e YGG_POSTGRES_DSN yggdrasil-next-server:0.1.0-beta.2-town \
  -listen 0.0.0.0:54321 -http 0.0.0.0:17781 -store postgres \
  -terrain3d /game/settings/terrain3d/royalia.json -init
```

## 客户端操作

- **PC 3D** 支持鼠标点地移动、左键普攻、右键技能。按 Esc 打开系统菜单。可从草原农田的乳狼开始测试，坐标为 (22,32)、(24,32) 和 (28,36)。
- **终端版** 解压后在 UTF-8 终端中进入目录，Windows 运行 `play.cmd -server 127.0.0.1:54321`，Linux 运行 `./play.sh -server 127.0.0.1:54321`。推荐 120×40。按 R 注册或 L 登录，进入名册后按 N 创角。用 PgUp 出城，空格普攻，F 拾取，I 打开行囊。
- **小喵机** 先备份并核对板型和分区。兼容的经典 ESP32 4 MB 设备可将 `firmware-merged.bin` 从 `0x0` 整机烧录，原程序和配网数据会被覆盖。只更新兼容应用区时将 `firmware.bin` 写入 `0x10000`。两种方式选一种。详见[烧录说明](https://github.com/asdawn/yggdrasil-client-esp/tree/v0.1.0-beta.2-town)。
- 终端版和掌机请使用 48 格行囊角色。已启用多格行囊的角色请用 3D 版登录。

## 校验与测试范围

使用 Windows PowerShell 的 `Get-FileHash -Algorithm SHA256 文件名` 对照校验值。Linux 下载全部附件后，在同一目录运行 `sha256sum -c SHA256SUMS`。

Windows 3D 成品通过 14 项解压后测试，包括组队、副本、鼠标和仓库。终端版已测试联机和重启恢复。ESP32 已验证固件合并、地图、字形和模拟器重登，未在实体机刷写。两个 Docker 镜像已在 Linux 主机导入并启动，验证了游戏连接、健康状态、下载清单及断点续传。
