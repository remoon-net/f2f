# 开发文档

面向开发者的构建、调试与内部说明。日常使用请看 [README](../README.zh.md)。

## 环境要求

- Go 1.27+
- Node.js + pnpm
- we-local 仓库位于本仓库同级目录 `../we-local`（`go.mod` 中有 `replace remoon.net/we-local => ../we-local`）

```sh
pnpm -C web install
pnpm -C web build && go run .
```

启动后会显示托盘图标，点击即可打开管理面板。本地数据保存在 MyGo 用户数据目录下的 `pb_data`（Linux 为 `$XDG_CONFIG_HOME/we-local/pb_data`，默认 `~/.config/we-local/pb_data`；Android 为应用用户数据目录）。在源码目录运行（如 `go run .`）时改用仓库根目录的 `./pb_data`，避免与安装版冲突；可用环境变量 `WE_DATA_DIR` 覆盖。

首次启动会自动创建初始超级管理员：`admin@we-net.localhost` / `admin@we-net.localhost`。

## 路由与地址

默认端口 `7799`（可在原生设置界面修改，监听 `0.0.0.0`）：

| 用途 | 地址 |
|---|---|
| 管理面板 | `http://we-net.localhost:7799/` |
| PocketBase API | `http://we-net.localhost:7799/api/` |
| 我的主页 | `http://we.localhost:7799/` |
| 我的主页元数据 | `http://we.localhost:7799/.well-known/we-local.json` |
| 好友主页 | `http://<alias>.we.localhost:7799/` |
| 我的服务 | `http://<name>.we-net.localhost:7799/` |
| 其他节点直连 whip | `ws://<本机地址>:7799/api/salt/whip/<任意>`（无需 salt linker，填到好友的 `whip_urls`；默认关闭，在管理面板「连接器」页开启） |

## 无 GUI 服务器运行（headless）

服务器等没有桌面环境时使用 `--headless`：不初始化 MyGo 托盘/窗口（无需 GTK/WebKitGTK 与显示服务器），只运行 PocketBase、Caddy 与隧道服务，并始终启动本机服务（忽略 `userprefs` 中的「随应用启动」开关）。收到 `SIGINT`/`SIGTERM` 后退出。

```sh
./we-local --headless
```

数据保存在 `$XDG_CONFIG_HOME/we-local/pb_data`（默认 `~/.config/we-local/pb_data`，systemd 服务需确保对应目录可写）；端口来自 `$XDG_CONFIG_HOME/we-local/preferences.json`（默认 `7799`），可在其中写入 `{"port": 7799}` 修改。

纯服务器使用单独打包的 `we-local-headless_<version>_amd64.deb`：不依赖 GTK/显示服务器（不走 MyGo 桌面打包），仅包含 headless 二进制 `/usr/bin/we-local-headless` 与 systemd 服务 `/usr/lib/systemd/system/we-local-headless.service`（默认不启用、不启动，状态目录 `/var/lib/we-local-headless`）。手动启用：

```sh
sudo systemctl enable --now we-local-headless
```

桌面 deb 中的 `/usr/bin/we-local --headless` 仍可手动运行；如需 systemd 常驻服务，请使用内置 `we-local-headless.service` 的 `we-local-headless` deb。

## 构建安装包

应用显示名为 `we local`，包标识 `net.remoon.we`（由网址 `we.remoon.net` 反向生成）。

```sh
# Linux deb 与 Windows 安装程序
make packages

# 单独构建
make linux           # Linux 桌面 deb + headless deb
make linux-headless  # 仅 Linux headless deb
make windows         # Windows 安装程序

# Android 签名包：按 ABI 拆分的 APK（交互输入密码）
make android
# 可选：通用 APK/AAB
make android-universal
```

`make linux-headless` 通过 `go tool nfpm` 调用 Go 模块内锁定的 nfpm（版本见 `go.mod` 的 `tool` 指令），无需单独安装。

安装包版本由 `VERSION` 环境变量控制，Makefile 默认 `VERSION=0.5.4`，可覆盖：`VERSION=0.6.0 make packages`。`mygo.config.ts` 读取 `process.env.VERSION`，未设置时（如直接运行 `go tool mygo`）使用 `0.0.0`。

产物分别位于：

- `dist/linux-amd64/we-local_<version>_amd64.deb`（桌面版）
- `dist/linux-headless-amd64/we-local-headless_<version>_amd64.deb`（无界面服务器版，不依赖 GTK/显示服务器）
- `dist/windows-amd64/we-local-setup-<version>-amd64.exe`
- `dist/android/we-local-<version>-arm64-v8a.apk`、`-armeabi-v7a.apk`、`-x86_64.apk`（按 ABI 拆分，`make android` 默认产物）
- `dist/android/we-local-<version>.apk`（通用 APK）与 `.aab`（单独运行 `make android-universal` 时生成）

## Android 构建与调试

```sh
# 构建 APK（交互输入 keystore 密码）
make android

# 开发模式
GOFLAGS=-tags=no_default_driver MYGO_LDFLAGS=-checklinkname=0 go tool mygo dev -platform android
```

启动模拟器后：

```sh
adb install dist/android/we-local-*.apk
adb forward tcp:17799 tcp:7799
curl -H 'Host: we-net.localhost:7799' http://127.0.0.1:17799/
```

## 目录结构

```
.
├── main.go                 # 程序入口：整合 PocketBase / Caddy / sdk 节点 / 托盘 / 原生 UI
├── Caddyfile               # 唯一路由配置中心（内嵌，支持热重载）
├── internal/
│   ├── caddymod/           # Caddy 自定义模块（welocal_pb / welocal_web / welocal_home / welocal_tunnel）
│   ├── mobileui/           # Android 原生入口列表
│   ├── node/               # store 配置 → we-local sdk 节点同步
│   ├── pair/               # 好友配对服务
│   ├── store/              # PocketBase 集合、迁移与钩子
│   └── userprefs/          # MyGo 用户偏好（端口、自启动）
├── modules/androidbg/      # Android specialUse 前台服务原生模块
├── web/                    # SvelteKit 管理面板（adapter-static，go:embed）
├── assets/                 # 托盘图标
├── resources/              # 应用图标
└── mygo.config.ts          # MyGo 应用配置
```

## 常用命令

| 用途 | 命令 |
|---|---|
| 安装前端依赖 | `pnpm -C web install` |
| 本地运行 | `pnpm -C web build && go run .` |
| 单包测试 | `go test ./<pkg>/...` |
| 全部测试 | `go test ./...` |
| 格式化检查 | `gofmt -l .` |
| 前端类型检查 | `pnpm -C web check` |
| 前端构建 | `pnpm -C web build` |
| 全量检查 | `go test ./... && go build ./... && go vet ./... && pnpm -C web check && pnpm -C web build` |
| 浏览器端到端测试 | `node scripts/e2e-browser.mjs` |

- `node scripts/e2e-browser.mjs` 会自动构建前端/桌面端/wasm SDK，启动临时 salt-linker、we-local、测试上游与 Playwright Chromium，依次验证 `relay_only` / `direct_only` / `auto` 下的双向服务暴露与 100MB 大文件传输（SHA-256 校验），结束后清理临时目录与进程。
- 可用环境变量：`WE_E2E_SIZE_MB`（默认 100）、`WE_E2E_MODES`（默认 `relay_only,direct_only,auto`）、`WE_E2E_SKIP_BUILD=1`（跳过 `pnpm -C web build`）、`WE_E2E_KEEP=1`（保留临时目录）、`WE_LOCAL_REPO`、`SALT_LINKER_BIN`、`PLAYWRIGHT_MODULE`、`PLAYWRIGHT_CHROMIUM_EXECUTABLE`。

## 技术栈

Golang 1.27 · PocketBase v0.43（SQLite）· 内嵌 Caddy v2 · we-local sdk · MyGo · pnpm · TypeScript · SvelteKit（adapter-static）· Tailwind CSS
