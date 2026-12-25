# AGENTS.md

## 入口（开工前先读）
- 需求与验收标准：`SPEC.md`
- 任务清单与执行顺序：`TASKS.md`（从第一个未完成的 `[ ]` 开始）
- 架构与取舍：`docs/design.md`（进入实现阶段后补充）
- 当前进度：以 `TASKS.md` 的复选框为准
- 找不到这些文件，或发现冲突 → 先停下来问；不要自行改验收标准。

## 项目
- 一句话说明：we-local 的桌面 GUI 前端——Go 单程序，内嵌 Caddy 作唯一路由前层（Caddyfile 配置），PocketBase 存储（零端口），SvelteKit 管理面板，we-local sdk 隧道引擎，MyGo 提供系统托盘与 Android 移动端（原生 UI 入口列表 + specialUse 前台服务常驻）；通过 `*.we.localhost` / `*.we-net.localhost` 访问好友主页与服务、管理本机。
- 技术栈：Golang 1.27（PocketBase + 内嵌 Caddy + we-local sdk + MyGo）+ pnpm + TypeScript + SvelteKit（adapter-static）

## 命令（必须使用这些，不要自创）
| 用途 | 命令 |
|---|---|
| 安装依赖 | `pnpm -C web install` |
| 本地运行 | `pnpm -C web build && go run .` |
| 跑单个测试 | `go test ./<pkg>/...` |
| 跑全部测试 | `go test ./...` |
| Lint / 格式化 | `gofmt -l .` 与 `pnpm -C web check` |
| 类型检查 / 构建 | `go build ./... && pnpm -C web build` |
| 全量检查（提交前跑这个） | `go test ./... && go build ./... && go vet ./... && pnpm -C web check && pnpm -C web build` |
| 构建安装包（deb + Windows 安装程序） | `make packages`（单独平台：`make linux` / `make windows`） |
| 构建 Android 签名包 | `make android`（交互输入 keystore 密码；输出 arm64-v8a/armeabi-v7a/x86_64 拆分 APK） |
| Android 开发 | `GOFLAGS=-tags=no_default_driver MYGO_LDFLAGS=-checklinkname=0 go tool mygo dev -platform android` |
| Android 验证 | 启动 AVD 后 `adb install` 装 APK，`adb forward tcp:17799 tcp:7799` 再 `curl -H 'Host: we-net.localhost:7799' http://127.0.0.1:17799/` |
| 浏览器端端到端测试 | `node scripts/e2e-browser.mjs`（自动启动临时 salt-linker/we-local/Playwright，测 relay_only、direct_only、auto 双向服务暴露与 100MB 传输） |

- 验证按改动范围选最小命令：改哪个包只跑该包 `go test ./<pkg>/...`；只改文档/`.gitignore` 不跑构建测试；改前端才跑 `pnpm -C web check` / `pnpm -C web build`；改跨包接口、嵌入前端资源或任务完成/提交前才跑全量检查，不要每次小改都全量。

## 目录
- 后端按包划分（进入实现阶段后按 SPEC 设计细化）
- 前端：`web/`（SvelteKit 静态包，go:embed）
- 移动端：`internal/mobileui/`（入口列表）、`modules/androidbg/`（Android 前台服务原生模块）、`mygo.config.ts`、`resources/`
- 不要改：`web/build/`、`web/node_modules/`、`dist/`、PocketBase 数据目录等生成物

## 项目特有约定
- 前后端分离；不做集成/部署胶水（CORS）。
- `web/src/routes/+layout.ts` 必须 `export const trailingSlash = 'always';`
- 隧道引擎直接 import we-local 的 `sdk` 包（`remoon.net/we-local/sdk`），不重写协议；本地开发用 go.mod `replace` 指向 `../we-local`。
- we-local 是独立仓库：需要修改 we-local 时先征得确认，改动与提交都在 `../we-local` 仓库完成；we 只更新 replace 指向与依赖用法。
- 内嵌 Caddy 作唯一前层：Caddyfile 是唯一路由配置中心，增删路由走 Caddy 热重载（`caddy.Load`），不改 Go 代码。
- 前端类型与后端接口同步，避免字段漂移；错误响应沿用 PocketBase 默认结构 `{"status","message","data"}`。
- 管理面板多语言：文案用 `web/src/lib/i18n.svelte.ts` 的 `t(key)`，词典集中在 `web/src/lib/i18n/messages.ts`（zh 的 key 是类型源，en 漏 key 会被 svelte-check 拦下）；默认跟随浏览器语言，设置页切换并持久化到 localStorage `we-local.locale`。
- 尽量通过 PocketBase 后台（内置 REST API / Admin UI）完成大部分操作，SvelteKit 面板只做简化与封装；执行类操作用 collection 的 `do_action` select 字段触发（PATCH 设置，PB `OnRecordUpdateRequest` hook 读取后清空并执行，参考 go-onebots）。

## 坑与备注
- 嵌入 Caddy：二进制 +40MB、首次编译 3–5 分钟（实测）。
- PocketBase cron 挂在 OnServe 钩子：必须走 `apis.Serve` 完整生命周期；用 memListener 注入 `ServeEvent.Listener` 实现零端口。
- Caddy 模块 API 以官方文档为准，实现时先查再写。
- MyGo 为 beta 版（v1.0.0-beta.14），API 以官方文档（mygo.run）为准。
- MyGo Linux 桌面后端要求显示服务器（`gtk_init_check`，并动态加载 `libgtk-4` / `libwebkitgtk-6.0` / `libjavascriptcoregtk-6.0`）；无 GUI 服务器用 `we-local --headless`，跳过 MyGo UI 与事件循环，只跑 PocketBase/Caddy/隧道服务。
- Caddy host 通配符只匹配一层 label：`*.we.localhost` 不匹配 `blog.alice.we.localhost`，需在 Caddyfile 另写 `*.*.we.localhost`。
- PocketBase 模块路径已迁移到 `ganigeorgiev.com/pocketbase/pocketbase`（当前 v0.43.3），import 与 ozzo validation 均换用 `ganigeorgiev.com/pocketbase/...`；对应 modernc.org/sqlite v1.64.0 / libc v1.80.1，与 Caddy 2.11.9 无版本冲突。
- PocketBase superuser 的 API 响应会自动 unhide `hidden` 字段（Admin UI 可直接看到 `identity_private`/`psk`）；不要在 `OnRecordEnrich` 里 `Record.Hide(...)`，否则 Admin UI 里必填的 `identity_private` 会显示为空造成误解。
- PocketBase `ServeEvent.InstallerFunc` 仅在无真实 superuser 时触发；创建真实 superuser 后 PB 会自动删除 installer 占位 superuser（`__pbinstaller@example.com`）。
- PocketBase relation 字段 `CascadeDelete=false` 删除被引用记录时会清空引用（unset）而不是拒绝删除；需要拒绝删除时在 `OnRecordDeleteRequest` hook 里检查引用并返回 `BadRequestError`（默认 profile 删除保护即用此方式）。
- MyGo 自带 `Power.KeepRunning` 在 Android 14+ 仅约 3 分钟（shortService），常驻须自建 `specialUse` 前台服务；原生模块为 beta 特性。
- 桌面/Android 数据目录都须用 MyGo `PathUserData`（PocketBase 默认放可执行文件旁 `pb_data`，deb 安装在 `/opt/we-local` 普通用户不可写；Android 默认 cwd 不可写）；`mygo.config.ts` 需 `android.cleartextLocalhost`。例外：桌面端在源码目录运行（cwd 有 `module remoon.net/we` 的 go.mod）时用本目录 `./pb_data`，避免与安装版 `~/.config/we-local/pb_data` 冲突；`WE_DATA_DIR` 可覆盖。
- 验证 Android 后台常驻用 `adb forward tcp:17799 tcp:7799` + `curl -H 'Host: ...' http://127.0.0.1:17799/`，按 Host 路由验证。
- 小米/红米 HyperOS 的 Greeze（Millet）会在切到其他 App 几分钟后用 `LM FZ` 冻结整个 uid（`/sys/fs/cgroup/apps/uid_<uid>/pid_<pid>/cgroup.freeze`=1），即使有 `specialUse` 前台服务也照冻，端口仍监听但不 accept；仅加 Android doze 白名单/省电策略无限制不够，必须开启 MIUI「自启动管理」里该应用的开关。安卓主页「后台保活」区提供跳转 MIUI 自启动管理和 `REQUEST_IGNORE_BATTERY_OPTIMIZATIONS` 省电策略设置。
- 好友服务访问权限由 `profiles.allowed_services`（多选 relation，空 = 拒绝全部）控制；`home` 入站服务映射 `@` 权限。协调器按好友 ID 派生唯一 loopback `sdk.PeerConfig.IP` 来用入站 `RemoteAddr` 区分好友，不要再让多个好友共用默认 IP `127.0.0.2`。
- 迁移预置 `@` 主页服务（`upstream`/`caddyfile` 均为空表示内置主页）；默认 profile 预设允许 `@`，存量非默认 profile 保持为空（严格拒绝）。
- `MYGO_LDFLAGS=-checklinkname=0` 是 Android 构建必需：`github.com/wlynxg/anet`（pion ICE 间接依赖）用 `//go:linkname` 引用 `net.zoneCache`，Go 1.23+ 链接器默认拒绝；`mygo dev` 是否同样需要待验证。
- Android 上 PocketBase 的 SQLite 驱动用 `github.com/mattn/go-sqlite3`（cgo）：构建需 `GOFLAGS=-tags=no_default_driver`，并在 `dbconnect_android.go` 提供 `pocketbase.Config.DBConnect`。原因：PocketBase 默认的纯 Go 驱动 `modernc.org/libc v1.80.1` 在 linux/amd64 上对 `AT_SYMLINK_NOFOLLOW` 直接调用 `SYS_lstat`(6)/`stat`(4)，被 Android seccomp 拦截（SIGSYS 崩溃，Waydroid x86_64 实测）；桌面端仍用默认驱动。
- MyGo 配置不要设置 `buildCommand`：配置了前端相关字段会触发 `bindings` 推断并构建/运行 app 生成 TypeScript 客户端，桌面构建会启动 PocketBase/Caddy，Android `no_default_driver` 构建会 panic；前端仍用 `pnpm -C web build` 单独构建（go:embed）。
- Android 签名：`mygo.config.ts` 的 `android.keystore` 指向 `$HOME/well-net.jks`（alias `well-net`，与 `../well-android` 一致）；`make android` 交互读取一次密码并导出到本次 make 调用（`make android packages` 时桌面包同样按正式名称构建；CI 也可从外部环境变量传入），密码不写入仓库。未设置 `MYGO_ANDROID_KEYSTORE_PASSWORD` 时配置退回 debug key 签名，应用名改为 `we local debug`、包名改为 `net.remoon.we.debug`（`mygo.config.ts` 里按该环境变量分支），避免与正式包冲突。
- `go tool mygo build -platform linux/amd64` 会清空 `dist/linux-amd64/`，所以 headless deb 产物放在单独的 `dist/linux-headless-amd64/`。

## Svelte AI 工具
- 工作区已接入 Svelte 官方 AI 工具：本地 MCP 配置在 `.vscode/mcp.json`，skills 在 `.github/skills/`，Svelte 子代理在 `.github/agents/svelte-file-editor.agent.md`。
- 若 MCP 工具不可用，可用 `cd web && npx -y @sveltejs/mcp list-sections | get-documentation | svelte-autofixer` 作为等价 CLI。

You are able to use the Svelte MCP server, where you have access to comprehensive Svelte 5 and SvelteKit documentation. Here's how to use the available tools effectively:

### 1. list-sections
Use this FIRST to discover all available documentation sections. Returns a structured list with titles, use_cases, and paths.
When asked about Svelte or SvelteKit topics, ALWAYS use this tool at the start of the chat to find relevant sections.

### 2. get-documentation
Retrieves full documentation content for specific sections. Accepts single or multiple sections.
After calling the list-sections tool, you MUST analyze the returned documentation sections (especially the use_cases field) and then use the get-documentation tool to fetch ALL documentation sections that are relevant for the user's task.

### 3. svelte-autofixer
Analyzes Svelte code and returns issues and suggestions.
You MUST use this tool whenever writing Svelte code before sending it to the user. Keep calling it until no issues or suggestions are returned.

### 4. playground-link
Generates a Svelte Playground link with the provided code.
After completing the code, ask the user if they want a playground link. Only call this tool after user confirmation and NEVER if code was written to files in their project.
