# AGENTS.md

## 入口（开工前先读）
- 需求与验收标准：`SPEC.md`
- 任务清单与执行顺序：`TASKS.md`（从第一个未完成的 `[ ]` 开始）
- 架构与取舍：`docs/design.md`（进入实现阶段后补充）
- 当前进度：以 `TASKS.md` 的复选框为准
- 找不到这些文件，或发现冲突 → 先停下来问；不要自行改验收标准。

## 项目
- 一句话说明：well-f2f 的桌面 GUI 前端——Go 单程序，内嵌 Caddy 作唯一路由前层（Caddyfile 配置），PocketBase 存储（零端口），SvelteKit 管理面板，well-f2f sdk 隧道引擎，MyGo 提供系统托盘与移动端入口；通过 `*.well.localhost` / `*.well-net.localhost` 访问好友主页与服务、管理本机。
- 技术栈：Golang 1.27（PocketBase + 内嵌 Caddy + well-f2f sdk + MyGo）+ pnpm + TypeScript + SvelteKit（adapter-static）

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

- 验证按改动范围选最小命令：改哪个包只跑该包 `go test ./<pkg>/...`；只改文档/`.gitignore` 不跑构建测试；改前端才跑 `pnpm -C web check` / `pnpm -C web build`；改跨包接口、嵌入前端资源或任务完成/提交前才跑全量检查，不要每次小改都全量。

## 目录
- 后端按包划分（进入实现阶段后按 SPEC 设计细化）
- 前端：`web/`（SvelteKit 静态包，go:embed）
- 不要改：`web/build/`、`web/node_modules/`、PocketBase 数据目录等生成物

## 项目特有约定
- 前后端分离；不做集成/部署胶水（CORS）。
- `web/src/routes/+layout.ts` 必须 `export const trailingSlash = 'always';`
- 隧道引擎直接 import well-f2f 的 `sdk` 包（`remoon.net/well-f2f/sdk`），不重写协议；本地开发用 go.mod `replace` 指向 `../well-f2f`。
- well-f2f 是独立仓库：需要修改 well-f2f 时先征得确认，改动与提交都在 `../well-f2f` 仓库完成；well-net 只更新 replace 指向与依赖用法。
- 内嵌 Caddy 作唯一前层：Caddyfile 是唯一路由配置中心，增删路由走 Caddy 热重载（`caddy.Load`），不改 Go 代码。
- 前端类型与后端接口同步，避免字段漂移；错误响应沿用 PocketBase 默认结构 `{"status","message","data"}`。
- 尽量通过 PocketBase 后台（内置 REST API / Admin UI）完成大部分操作，SvelteKit 面板只做简化与封装；执行类操作用 collection 的 `do_action` select 字段触发（PATCH 设置，PB `OnRecordUpdateRequest` hook 读取后清空并执行，参考 go-onebots）。

## 坑与备注
- 嵌入 Caddy：二进制 +40MB、首次编译 3–5 分钟（well-net2 实测）。
- PocketBase cron 挂在 OnServe 钩子：必须走 `apis.Serve` 完整生命周期；用 memListener 注入 `ServeEvent.Listener` 实现零端口。
- Caddy 模块 API 以官方文档为准，实现时先查再写。
- MyGo 为 beta 版（v1.0.0-beta.14），API 以官方文档（mygo.run）为准。
- Caddy host 通配符只匹配一层 label：`*.well.localhost` 不匹配 `blog.alice.well.localhost`，需在 Caddyfile 另写 `*.*.well.localhost`。
- PocketBase 模块路径已迁移到 `ganigeorgiev.com/pocketbase/pocketbase`（当前 v0.43.3），import 与 ozzo validation 均换用 `ganigeorgiev.com/pocketbase/...`；对应 modernc.org/sqlite v1.64.0 / libc v1.80.1，与 Caddy 2.11.9 无版本冲突。
- PocketBase superuser 的 API 响应会自动 unhide `hidden` 字段；敏感字段需在 `OnRecordEnrich` 里 `Record.Hide(...)` 脱敏。
- PocketBase `ServeEvent.InstallerFunc` 仅在无真实 superuser 时触发；创建真实 superuser 后 PB 会自动删除 installer 占位 superuser（`__pbinstaller@example.com`）。
