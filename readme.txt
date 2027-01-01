遗迹传说  |  开服与客户端使用说明
适用版本  Beta 4 Touch，含 Atlas 游戏服及单独提供的 ATV 测试版

快速选择
  只想在电脑上试玩      解压 PC 3D 包，双击 Play.exe，无需另外开服。
  连接已有游戏服        向服主取得主机名或 IP 和端口，直接看第 2～6 节。
  自己开服并保留进度    按第 1 节操作，分享游戏端口给同一可信网络的玩家。
  只提供安装包下载      看第 7 节。下载站和游戏服是两个独立的程序。

文中的 GAME_HOST 代表服主提供的主机名或 IP。使用时请替换，不要照抄。
游戏默认使用 TCP 54321。地址与端口分栏时分开填，合在一栏时填 GAME_HOST:54321。
请使用专用测试账号和独立口令。当前游戏登录口令以明文传输，仅在可信网络使用。
进度跟随所选服务器。终端版和小喵机请另建 48 格角色，多格行囊角色请使用 3D 版。

1  游戏服务端  |  Linux x86-64 或 ARM64 + Docker
────────────────────────────────────────────
先执行 uname -m 确认架构。两种镜像使用相同的玩法、端口及存档格式，选对应的一份。
  x86_64           yggdrasil-server-linux-amd64.docker.tar.gz
  aarch64 / arm64  yggdrasil-server-linux-arm64.docker.tar.gz
ARM64 需要 64 位 Linux 环境。下载站镜像目前只提供 x86-64 版本。

以下示例在 Linux 服务器的 Bash 终端执行。先进入镜像所在目录。
示例使用 SQLite，存档保存在宿主机的 ygg-world 子目录。请固定这个目录。
镜像名中的 atlas 是游戏服版本，和这批客户端配套。

1.1  首次导入和准备目录

在同一个 Bash 终端内按架构选一组。若重新打开终端，需再次设置对应的 GAME_IMAGE。

  # x86_64
  docker image load -i yggdrasil-server-linux-amd64.docker.tar.gz
  GAME_IMAGE=yggdrasil-next-server:0.1.0-beta.4-atlas

  # ARM64
  docker image load -i yggdrasil-server-linux-arm64.docker.tar.gz
  GAME_IMAGE=yggdrasil-next-server:0.1.0-beta.4-atlas-arm64

  docker image inspect "$GAME_IMAGE" --format '{{.Os}}/{{.Architecture}}'

核对输出为 linux/amd64 或 linux/arm64。首次建档再执行下列命令。


  sudo install -d -m 700 -o 65532 -g 65532 "$PWD/ygg-world"

上一条命令只为全新世界创建目录。已有存档时跳过，不要覆盖或清空旧目录。
以下命令假定使用常规 Linux Docker。镜像内进程以 UID/GID 65532 运行。

1.2  首次启动新世界

在同一个终端执行。提示输入时填服务器本机的局域网 IPv4，不要填客户端地址。
反斜杠是 Bash 续行符，复制命令时保留，行尾不要添加空格。

  read -rp "服务器本机的局域网 IPv4 > " LAN_IP
  docker run -d --name ygg-init \
    -p "${LAN_IP:?}:54321:54321" \
    --mount "type=bind,src=$PWD/ygg-world,dst=/data" \
    "${GAME_IMAGE:?}" \
    -listen :54321 -store sqlite -savedb /data \
    -terrain3d /game/settings/terrain3d/royalia.json -init
  docker logs ygg-init

看到 next-server、世界、监听端口和存储信息后说明初始化成功。若日志尚未显示，稍等后再查看。
请先正常停止初始化容器，再按 1.3 常驻运行。保留该容器可供查日志，请勿再次启动它。

  docker stop -t 60 ygg-init
  docker logs --tail 10 ygg-init

若提示已有 next.root，说明目录已有世界。确认选对目录，直接使用 1.3。
若提示端口被占用，先核实是否已有服务运行。不要让两个进程共用一份存档。

1.3  启动已有世界

只在第一次创建常驻容器时执行下列命令。仍在原目录操作，已有世界不能带 -init。

  read -rp "服务器本机的局域网 IPv4 > " LAN_IP
  docker run -d --name ygg-game --restart unless-stopped \
    -p "${LAN_IP:?}:54321:54321" \
    --mount "type=bind,src=$PWD/ygg-world,dst=/data" \
    "${GAME_IMAGE:?}" \
    -listen :54321 -store sqlite -savedb /data \
    -terrain3d /game/settings/terrain3d/royalia.json
  docker logs --tail 30 ygg-game

  查看状态    docker ps -a --filter name=ygg-game
  正常关服    docker stop -t 60 ygg-game
  重新开服    docker start ygg-game
  跟踪日志    docker logs -f ygg-game

日常开关服用 stop 和 start。备份前正常关服，确认日志显示存档连接已关闭，
再复制整个 ygg-world 目录。不要只复制单个数据库文件。
若更换宿主机端口，仅改映射中间的 54321，并同步修改客户端连接端口。
局域网玩家无法连接时，检查绑定网卡、主机防火墙和无线网络的客户端隔离。

2  Windows 3D 客户端
────────────────────────────────────────────
文件  Reliquia-PC-3D-Beta-Windows-x64.zip

完整解压并保留 bin、src 等子目录。不要在压缩包内直接运行。
单机  双击 Play.exe，启动器自动启动本地服务，退出游戏时一并关闭。
联机  用记事本打开 Online.cmd，把 --server= 后的原值改为 GAME_HOST:54321，
      替换 GAME_HOST 并保存，双击 Online.cmd。首次使用先注册，再登录并创建角色。

  左键点地移动，点敌人普攻，右键对敌人施放技能。点 NPC 交互。
  1～4 使用快捷物品，右键物品格换绑。点击技能图标切换，右键图标设置连击。
  Z 任务与消息，C 人物与加点预览，V 装备与行囊，Tab 区域地图，Esc 系统菜单。
  把物品拖到对应部位穿戴，拖回行囊空位卸下。多格物品要有连续空位。

3  Android 手机和平板
────────────────────────────────────────────
文件  Reliquia-Android-Beta.apk，适用 ARM64、x86_64。

将 APK 复制到设备，在文件管理器中打开并安装。如系统要求，仅为可信来源授权。
横屏启动，在登录页修改游戏服地址，注册或登录，选择角色进入。
点地移动，点敌人或普攻键攻击，靠近 NPC 点交互。技能键可拖动瞄准后松手施放，
也可以先点技能键再点目标。滑回技能键取消。底部技能格轻点选技能，长按设置连击。
四格快捷物品轻点使用，长按换绑。点底栏按钮开面板，拖动装备到身体部位穿戴。

4  Android TV
────────────────────────────────────────────
文件  Reliquia-ATV-Beta.apk，独立测试包，另行提供，未收录在本批下载镜像。
支持 ARMv7、ARM64 和 x86_64。可与手机版同时安装。尚待实体电视验证。

在电视文件管理器中安装，打开“遗迹传说 TV”。用方向键移动金色焦点，按 OK 编辑
服务器、账号和口令，使用电视输入法完成输入。角色名单左右选择，OK 进入。
  探索    方向键移动，长按连续走，松开停止。OK 打开操作菜单。
  菜单    方向键选择普攻、技能瞄准、交互、快捷栏或各面板，OK 确认。
  瞄准    方向键移动光标，OK 施放，返回取消。
  背包    长按 OK 拿起物品后松开，方向键移动，再按 OK 放下。返回取消拖动。
  返回    优先关闭当前面板或退出光标，探索时打开系统菜单。

5  CUI 终端客户端
────────────────────────────────────────────
完整解压与系统匹配的 ZIP，在支持中文的 UTF-8 终端中进入解压目录。
推荐 120 列 × 40 行。保留包内配置和资源目录。先替换 GAME_HOST。

Windows x64    yggdrasil-cui-windows-amd64.zip
  .\play.cmd -server GAME_HOST:54321

Linux x86-64   yggdrasil-cui-linux-amd64.zip
  chmod +x play.sh yggdrasil-cui
  ./play.sh -server GAME_HOST:54321

R 注册，L 登录，名册中 N 创建角色。PgUp 出城，空格普攻，1 施放技能，
F 拾取，I 打开行囊，Esc 打开菜单。不要与其他版本的规则文件混用。
终端版支持药商、属性分配、基本组队和聊天。小喵机以首个职业技能及基础交互为主。
多格行囊、完整商店、宝石操作和技能连击请使用 3D 客户端。

若提示“规则或协议能力不匹配”，检查包内 README 标注的规则版本。
标注 53a707a7ef 的旧包需更新为与 e41bad6 配套的 settings。
服主可从上面已导入的 Beta 4 游戏镜像中导出匹配文件。
在空目录里执行以下 Bash 命令，GAME_IMAGE 按 1.1 设置。

  cid=$(docker create "${GAME_IMAGE:?}")
  docker cp "${cid:?}:/game/settings" ./settings
  docker rm "$cid"

将导出的 settings 目录放在终端启动脚本旁，先移走旧目录留作备份。
此操作只涉及客户端规则，不要把游戏服的存档目录复制给玩家。

6  学而思小喵机  |  ESP32 刷写、配网和操作
────────────────────────────────────────────
文件  yggdrasil-esp32-xiaomiao.zip
适用  经典 ESP32、4 MB Flash、横屏 160×128 ST7735 的匹配机型。
请勿把这个固件写入其他芯片或不确定型号的设备。

6.1  准备与备份

完整解压 ZIP，在含有两个 .bin 文件的目录打开 PowerShell。使用 USB 数据线，
关闭占用该串口的监视器。以下命令使用 Python 3 和 esptool 4.x。
先查端口。按提示输入设备实际串口名，可在设备管理器中对照插拔前后的变化。

  python -m pip install "esptool>=4.8,<5"
  python -m serial.tools.list_ports -v
  $port = Read-Host "小喵机实际串口名"
  python -m esptool --chip esp32 --port $port --baud 115200 flash_id

确认芯片为经典 ESP32、容量为 4 MB 再备份。不要仅凭串口编号决定写入哪个设备。

  $backup = "xiaomiao-before-$(Get-Date -Format yyyyMMdd-HHmmss).bin"
  python -m esptool --chip esp32 --port $port --baud 460800 read_flash 0x0 0x400000 $backup
  (Get-Item $backup).Length
  Get-FileHash $backup -Algorithm SHA256

备份必须是 4194304 字节。备份可能包含 Wi-Fi 和游戏凭据，请私下保存。
若备份失败、容量不同或分区情况不明，先停止。不要尝试两个地址轮流刷。
有 Python 的 Windows 电脑可用下列命令查看备份内的分区表。每行依次显示
分区名、类型、子类型、起点和容量，地址与容量以十六进制表示。

  python -c "import struct,sys; d=open(sys.argv[1],'rb').read()[0x8000:0x8c00]; print('\n'.join('%s %d %d 0x%x 0x%x'%(s.split(bytes(1))[0].decode('ascii','replace'),t,u,p,n) for m,t,u,p,n,s,f in struct.iter_unpack('<HBBII16sI',d) if m==0x50aa))" $backup

factory 通常是单一出厂应用分区。若看到 app0、app1 等多个应用分区，分区表本身
不能说明当前从哪一个启动，先核实启动槽再决定是否适用 A。
以下 A、B 两种方式只执行一种。写入和校验期间保持供电，不要拔线。

6.2  A  只更新游戏应用，适合已有兼容客户端的小喵机

前提是引导程序兼容，确认当前启动的应用分区起点为 0x10000，空间足够。
本包 firmware.bin 为 1274272 字节。只写应用区，保留原分区表和配网区。

  python -m esptool --chip esp32 --port $port --baud 460800 write_flash 0x10000 firmware.bin
  python -m esptool --chip esp32 --port $port --baud 460800 verify_flash 0x10000 firmware.bin

6.3  B  整机初始化，仅用于确认匹配且接受覆盖原程序和配网数据的设备

整包包含引导程序、分区表、OTA 初始化数据和应用。会改变原有布局，刷后要重新配网。
确认整机备份有效后才可使用。不要将普通 firmware.bin 写到 0x0。

  python -m esptool --chip esp32 --port $port --baud 460800 write_flash 0x0 firmware-merged.bin
  python -m esptool --chip esp32 --port $port --baud 460800 verify_flash 0x0 firmware-merged.bin

确认校验通过并自动重启，屏幕应显示标题或配网页。若未自动重启，等命令退出后重启设备。
若传输不稳，改用 115200 波特率，仍按原选定的文件和偏移重试。不要额外执行全片擦除。

6.4  首次配网与登录

  1. 没有设置时会显示热点信息。更换配置时，在标题页或错误页长按 B 约 1.5 秒。
  2. 手机连接屏幕显示的 XiaoMiao-XXXX 热点。将两组四位数字连起来作为密码，
     保留开头的零，不加空格。手机提示无互联网时选择保持连接。
  3. 打开手机的网络登录提示。若未弹出，在已连接热点的 Wi-Fi 详情里查看
     网关或路由器地址，用浏览器以 HTTP 方式打开该地址。
  4. 填写 2.4 GHz Wi-Fi 名称和密码。游戏服一栏只填掌机可达的主机名或 IP，
     端口另填 54321 或服主指定值。不要填配网热点的网关，也不要填下载站端口。
     填写测试账号和游戏口令，选择“测试 Wi-Fi 并保存”。
  5. 等约 20 秒，成功后热点关闭，掌机返回标题页。此时只代表 Wi-Fi 已连上。
     上下选择登录或注册，按 A 连接游戏服。新账号左右选职业，A 创建角色。
     进入名册后选角色并确认。如果提示接管，A 会让原连接下线，B 取消。

游戏中方向键移动，A 确认、交互、追击或拾取。短按 B 返回、停止或施放首个职业技能，
长按 B 打开菜单。若提示行囊不兼容，换用单独创建的 48 格角色。

7  可选的客户端下载站  |  Linux x86-64 + Docker
────────────────────────────────────────────
文件  yggdrasil-downloads-linux-amd64.docker.tar.gz

仅当需要给其他设备提供安装包时运行。它不处理账号、角色或游戏连接。
在包含镜像的目录执行以下 Bash 命令，按提示填下载主机本机的局域网 IPv4。

  docker image load -i yggdrasil-downloads-linux-amd64.docker.tar.gz
  read -rp "下载主机的局域网 IPv4 > " DL_IP
  docker run -d --name ygg-downloads --read-only --cap-drop=ALL \
    --security-opt=no-new-privileges --restart unless-stopped \
    -p "${DL_IP:?}:54322:54322" yggdrasil-downloads:0.1.0-beta.4-touch

将 DOWNLOAD_HOST 替换为下载主机名或 IP，在浏览器打开 http://DOWNLOAD_HOST:54322/ 。
首页提供 Windows 3D、Android、Windows 和 Linux 终端版、小喵机固件。
下载共享 5 MB/s，总并发上限 10，每个来源 IP 最多 2 路。遇到 HTTP 429 时稍后重试。
下载校验清单位于首页的 /SHA256SUMS。此清单只用于该站提供的客户端文件。

  查看日志    docker logs --tail 30 ygg-downloads
  停止下载    docker stop ygg-downloads
  重新启动    docker start ygg-downloads

8  核对文件与排查连接
────────────────────────────────────────────
Windows 在 PowerShell 中用 Get-FileHash 文件名 -Algorithm SHA256 计算校验值，
Linux 用 sha256sum 文件名。将结果和对应版本清单中同名文件的值比对。
若整套文件和对应 SHA256SUMS 位于同一目录，Linux 可运行 sha256sum -c SHA256SUMS。

能打开下载页但不能登录    下载站和游戏服相互独立，检查游戏服是否启动及游戏端口是否可达。
能登录却看不到原有角色    先确认服务器、账号和存档目录，单机与联机世界互不共用。
显示规则或地图版本不符    使用配套的完整客户端，避免把旧配置、旧地图复制回新版本。
