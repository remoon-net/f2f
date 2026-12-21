# 任务清单

> 规则：按顺序执行，一次一项；完成后勾选并运行验收命令。
> 不得修改验收标准、删除任务或改变顺序；需求变化先改 SPEC.md，再改本文件。
> 状态：[ ] 待办　[~] 进行中　[x] 完成　[!] 阻塞

对应规格：SPEC.md

## 阶段 0：准备
- [x] T0 初始化项目骨架（Go + SvelteKit 双目录）
      - 范围：`go.mod`（we-local replace + PocketBase + 内嵌 Caddy + MyGo）、`main.go`（PB memListener 零端口 + Caddy 前层 + sdk 节点 + MyGo 托盘）、4 个 Caddy 自定义模块骨架、`web/`（SvelteKit + adapter-static + Tailwind + trailingSlash）
      - 验收：`go build ./...` 与 `pnpm -C web build` 通过；程序启动后 Caddy 监听 7799、PB 零端口（cron 正常）、托盘可点击打开管理页
      - 依赖：无
      - 验证：全量检查通过；启动后仅 127.0.0.1:7799 监听，四类 host 路由均命中（管理页 200、`/api/health` 200、we.localhost 主页与 we-local.json 200、服务子域 404、好友域经隧道 502）。

## 阶段 1：数据与配置基础
- [x] T1 PocketBase 数据模型与迁移（`internal/store/`）
      - 对应：AC-1
      - 范围：只改 `internal/store/`（含测试）与 `main.go` 启动初始化；建 `settings`（KV：key/value）/ `friends` / `services` / `linkers` 集合与迁移；settings 缺省 key（name、profile、stun_urls；已知 key 校验 value，未知 key 原样保存）；services `name` 允许特殊名 `@`（主页服务）；linkers 参考 ../well 表结构（name/disabled/status/linker/whip，linker 必填且为 ws/wss）；friends/services 字段校验与唯一约束；friends 的 `identity_private`/`psk` 设 hidden、`has_psk` 由 hook 维护；`OnRecordCreateRequest` 自动生成 per-peer X25519 密钥对；friends/services/linkers 加 `do_action` select 字段（services `reload`、friends/linkers `reconnect`/`disconnect`）与 `OnRecordUpdateRequest` 读 do_action 清空框架（动作阶段 2 实现；settings 不保留 do_action，阶段 2 再定）
      - 验收：`go test ./internal/store/...` 通过（首次迁移建表、settings 默认 key、字段校验、唯一冲突）
      - 依赖：T0
      - 验证：`go test ./internal/store/...` 通过（迁移建表与默认 settings key、KV 已知 key 校验与未知 key 保留、services 特殊名 `@`、linkers CRUD/字段/校验、唯一冲突、X25519 生成、has_psk 维护、hidden 字段语义（后由 T25 调整为 superuser 可见）、do_action 清空）；全量检查通过；隔离目录启动后库中四表与默认 settings 行已创建。
- [x] T2 配置读写走 PB 内置 CRUD（本地 loopback 自动 superuser）
      - 对应：AC-1
      - 范围：不新增 `internal/api/`；在 `main.go` 注册 Go 中间件（PB `OnServe` 挂到 Router）：本地 loopback 请求自动注入首个 superuser 上下文以通过 collection API rules；`InstallFunc` 创建初始 superuser（`admin@we-net.localhost` / `admin@we-net.localhost`）；CRUD 全部走 PB 内置 REST API（`/api/collections/{collection}/records`），错误结构沿用 PB 默认 `{"status","message","data"}`（校验 400 / 未找到 404 / 唯一冲突 400）
      - 验收：启动后 curl 验证三个集合的 CRUD、唯一冲突、hidden 字段（`identity_private`/`psk`）语义正确（后由 T25 调整为 superuser 可见）
      - 依赖：T1
      - 验证：`go test ./...` 通过（新增 InstallFunc 幂等创建 admin、loopback 自动 superuser、非 loopback 403、hidden 字段语义（后由 T25 调整）、PB 错误结构）；全量检查通过；启动后 curl 验证三集合 CRUD、唯一冲突 400、未找到 404、has_psk 正确（密钥字段后由 T25 改为 superuser 可见）、admin 账号可登录。
- [x] T3 well-known 与主页数据动态化
      - 对应：AC-1
      - 范围：只改 `internal/caddymod/`、`main.go` 及测试；`welocal_home` 实时读取 store 的 settings 与启用 services；well-known 输出 name/profile/services（无绝对 URL）；主页显示 title/bio
      - 验收：`go test ./internal/caddymod/...` 通过；curl PATCH settings 或新增 service 后 well-known 立即变化
      - 依赖：T1、T2
      - 验证：`go test ./internal/caddymod/...` 与全量检查通过；启动后用 curl PATCH settings 与新增 service，`/.well-known/we-local.json` 与主页立即反映变化

## 阶段 2：配置生效
- [x] T4 动态 sdk 节点配置（friends/settings/linkers → sdk）
      - 对应：AC-2
      - 范围：只改 `internal/store/`（事件/触发所需）、新增 sdk 协调包（如 `internal/node/`）、`main.go` 及测试；启动时按 store 加载节点，PB hooks 增量同步：`settings.stun_urls` → Direct STUN（`SetDeviceOptions`），启用的 `friends` → `sdk.PeerConfig`（alias、identity_private/public、peer_public、psk、pairing_code、whip_urls；`AddPeer`/`UpdatePeer`/`RemovePeer`），未禁用的 `linkers` → `SetLinkURLs`；`linkers.status` 写配置态（connecting/stopped/disabled）；实现 friends/linkers 的 `do_action` reconnect/disconnect 并清空
      - 验收：`go test ./internal/...` 与 `go test ./...` 通过（配置映射、启停与增删改同步、do_action 执行与清空、STUN 更新）；启动后改动三表配置节点同步变化
      - 依赖：T3
      - 验证：`go test ./...` 与全量检查通过（新增 coordinator 映射/增量同步/do_action 单测与 PB API 集成测试）；启动后 curl 创建好友与 linker、PATCH do_action，确认 do_action 清空且 linker status 在 connecting/stopped 间同步
- [x] T5 services → Caddyfile 路由与热重载
      - 对应：AC-2
      - 范围：只改 `internal/caddymod/`、`internal/store/`（事件/触发所需）、`main.go` 及测试；按启用的 services 生成 Caddyfile 路由（`<name>.we-net.localhost` 反代 upstream；启用 `@` 时 `we.localhost` 主页反代其 upstream 且 `/.well-known/we-local.json` 仍由 `welocal_home` 优先处理，否则主页用 `welocal_home`）；配置变化与 `do_action=reload` 时重建并 `caddy.Load` 热重载，加载失败保留旧配置
      - 验收：单测生成的 Caddyfile 含/不含预期路由；启动后新增/修改/禁用 service 与 `@` 后 curl 路由即时生效；`do_action=reload` 后字段清空并重载
      - 依赖：T3
      - 验证：`go test ./...` 与全量检查通过（新增 Caddyfile 生成/适配/热重载与非法输入单测）；启动后 curl 验证新增/修改/禁用 service 与 `@` 即时生效、well-known 保留、do_action=reload 清空并重载
- [x] T6 入站隧道分发（好友 → 我）
      - 对应：AC-2
      - 范围：只改 `internal/node/`（或 `internal/caddymod/`）、`main.go` 及测试；sdk `SetServices` 注册 `home` 与各启用 service 处理器：收到隧道请求重写 Host 为本机 Caddy 对应 host（`we.localhost:7799` / `<name>.we-net.localhost:7799`）并转发本机 Caddy；未启用/不存在服务不可访问
      - 验收：集成测试中好友经隧道访问我的主页与启用 service 成功，禁用/不存在服务失败；全量检查通过
      - 依赖：T4、T5
      - 验证：`go test ./...` 与全量检查通过（新增 forwarder 重写 Host/转发/502 单测、services 同步单测与真实 sdk 节点 + mock linker 的入站隧道集成测试）；好友经隧道访问主页与启用服务成功，禁用/不存在服务返回 404
- [x] T7 阶段 2 端到端验收
      - 对应：AC-2
      - 范围：测试与必要修复；双实例（或本地 relay 集成测试）验证好友/服务互访、配置动态生效与 do_action；不改验收标准
      - 验收：`go test ./...` 与仓库全量检查通过；双实例互访主页与服务通过
      - 依赖：T4、T5、T6
      - 验证：`go test ./...` 与全量检查通过；新增双实例（两个 PB store + sdk 节点 + mock linker）集成测试，双向主页/服务互访、动态新增服务、禁用服务 404、do_action disconnect/reconnect 均通过

## 阶段 3：管理面板
- [x] T8 管理面板基础（SPA + API 客户端 + 组件）
      - 对应：AC-3
      - 范围：只改 `web/src/**`（必要时 `web/package.json`，默认不新增依赖）及测试；根布局改为 `prerender=true` + `ssr=false` 并保留 `trailingSlash='always'`；`web/src/lib/` 增加类型、PB 内置 CRUD 客户端（settings/friends/services、do_action、PB 错误解析）；自研按钮/输入/卡片/开关/确认对话框/字段错误/空态/加载/通知组件；导航 `/`、`/friends/`、`/services/`
      - 验收：`pnpm -C web check` 与 `pnpm -C web build` 通过；导航与基础状态可用
      - 依赖：T7
      - 验证：`pnpm -C web check` 通过；`pnpm -C web dev` 下 `/`、`/friends/`、`/services/` 均返回 200（按用户要求开发期用 dev 检查，不再用 build）
- [x] T9 好友管理页面
      - 对应：AC-3
      - 范围：只改 `web/src/routes/friends/**`、`web/src/lib/**` 及测试；列表展示 alias/display_name/has_psk/enabled/whip_urls/identity_public；添加好友表单（alias、display_name、peer_public、psk/pairing_code 至少一个、whip_urls、enabled）；启停、`do_action=reconnect/disconnect`、删除确认；PB 字段错误按字段展示；变更后刷新与反馈
      - 验收：`pnpm -C web check` 与 `build` 通过；手动验证列表、创建、校验错误、启停、reconnect/disconnect、删除，响应不含 secret
      - 依赖：T8
      - 验证：`pnpm -C web check` 通过；`pnpm -C web dev` + 浏览器验证列表展示、创建、字段错误、启停、disconnect、删除确认（按用户要求开发期用 dev 检查，不跑 build）
- [x] T10 主页与服务配置页面
      - 对应：AC-3
      - 范围：只改 `web/src/routes/+page.svelte`、`web/src/routes/services/**`、`web/src/lib/**` 及测试；主页设置 name + profile(title/bio/avatar) PATCH KV 行；服务列表/新增/编辑/删除/启停，`@` 主页服务标注，显示访问地址，`do_action=reload`；变更后刷新与反馈
      - 验收：`pnpm -C web check` 与 `build` 通过；保存 settings 后 well-known/主页立即变化；服务 CRUD 与路由/`@` 生效
      - 依赖：T8
      - 验证：`pnpm -C web check` 通过；`pnpm -C web dev` + 浏览器验证主页设置加载/保存、服务列表/新增/编辑/重载/删除，`@` 标注与访问地址展示正常
- [x] T11 阶段 3 验收
      - 对应：AC-3
      - 范围：测试与必要修复；`pnpm -C web check`、`pnpm -C web build` 与仓库全量检查；启动后手动验证页面与 API 交互；不改验收标准
      - 验收：全量检查通过；AC-3 全部满足
      - 依赖：T9、T10
      - 验证：`pnpm -C web check` 通过；`pnpm -C web dev` 下浏览器验证三个页面渲染与交互（列表、表单校验/保存、启停、do_action、删除、通知）；Go 测试 `go test ./...` 通过

## 阶段 4：好友配对
- [x] T12 we-local sdk 配对模式（修改 we-local，需确认）
      - 对应：AC-4
      - 范围：只改 `../we-local` 的 `sdk/` 及测试；`PeerConfig` 增加 `Pairing` 标志；配对模式 `Dial.PeerPublic` 可为空、`Dial.PairingCode` 必填；`acceptConfigFor` 的 verify 在配对模式跳过 `PeerPublic` 比对、校验配对码并记录对端 static；`Node` 握手成功后回写该 peer 的 `PeerPublic` 并触发 `OnPaired(name, peerPublic)` 回调；非配对模式行为不变；改动与提交在 we-local 仓库
      - 验收：we-local 仓库测试通过（配对模式握手 + 回写 + 非配对模式不变）；本仓库更新 replace 后 `go test ./...` 通过
      - 依赖：T11
      - 备注：已确认可修改 we-local；实施前向用户汇报具体改动再动手
      - 验证：`go test ./sdk/...` 通过（新增配对模式 verify 与端到端握手回写/OnPaired 测试）；`go test ./...`（we-local 仓库）与 `go test ./...`（本仓库）通过
- [x] T13 配对核心与 store 变更（internal/pair/ + internal/store/）
      - 对应：AC-4
      - 范围：新增 `internal/pair/` 及测试；邀请状态内存管理（invite_id、secret、6 位码、5 分钟过期、3 次尝试）；邀请链接编解码；`friends.peer_public` 改为可选（新增迁移）；store 配对创建/回写好友方法（显式身份 + 空 peer_public + pairing_code；配对成功写 peer_public/psk/alias/display_name/whip_urls 并清 pairing_code）
      - 验收：`go test ./internal/pair/...` 与 store 测试通过（链接编解码、过期、错误码/尝试次数、PSK 生成、配对创建与回写）
      - 依赖：T12
      - 验证：`go test ./internal/pair/... ./internal/store/... ./...` 与全量检查通过（新增邀请生命周期/过期/失败次数、链接编解码、alias 派生、PSK 生成，store 迁移与配对创建/完成/删除测试）
- [x] T14 配对握手与 HTTP 接口
      - 对应：AC-4
      - 范围：只改 `internal/pair/`、`internal/node/`、`internal/store/`（必要时）、`main.go` 及测试；sdk 配对模式 `AddPeer` + 内部 `_pair` service + `OnPaired` 回写；B 生成长期身份 `AddPeer` 后经隧道调 `_pair`；新增 `POST /api/welocal/pair/invite` 与 `POST /api/welocal/pair/join`（PB Router，JSON 错误结构）；whip_urls 取启用 linkers 的 whip
      - 验收：双实例集成测试（可复用 mock linker）完成生成邀请→加入→双方 friends 写入（密钥/PSK/whip_urls/alias 正确、pairing_code 清空、peer_public 回写）→双向互访；错误码/过期/重复使用/尝试超限失败；`go test ./...` 通过
      - 依赖：T13
      - 验证：`go test ./...` 与全量检查通过；新增 pair service 单测（邀请创建/链接/过期/错误码/次数/握手缺失/公钥不一致/ServeJoin 错误映射）、http 路由测试（main_test）与双实例 mock linker 集成测试（完整配对→双方 friends 校验→双向互访，错误码/尝试超限/重复使用/非法链接失败）
- [x] T15 配对 UI（好友页）
      - 对应：AC-4
      - 范围：只改 `web/src/**`、`web/package.json`、`web/pnpm-lock.yaml` 及测试；新增已确认依赖 `qrcode`；好友页增加「配对好友」：生成邀请（链接复制、二维码、6 位码、过期提示）与加入邀请（粘贴链接 + 6 位码 + 提交），错误/成功反馈并刷新好友列表；补充 api 类型/调用
      - 验收：`pnpm -C web check` 通过；`pnpm -C web dev` 下浏览器验证生成邀请二维码/复制/过期展示与加入邀请错误/成功流程
      - 依赖：T14
      - 验证：`pnpm -C web check` 通过；`pnpm -C web dev` + 浏览器验证真实后端无 linker 时错误提示、mock 邀请展示（二维码 data URL、6 位码、倒计时/到期时间、链接复制成功通知）、加入邀请错误提示与成功提交后好友列表刷新；待配对占位好友在列表中隐藏
- [x] T16 阶段 4 验收
      - 对应：AC-4
      - 范围：测试与必要修复；`go test ./...`、`pnpm -C web check` 与 dev 验证；不改验收标准
      - 验收：AC-4 全部满足；双实例从零配对后可互访，二维码/6 位码/过期/错误场景正常
      - 依赖：T12、T13、T14、T15
      - 验证：`go test -count=1 ./...`、`go build ./...`、`go vet ./...`、`gofmt -l .`、`pnpm -C web check` 通过；`../we-local` `go test ./sdk/...` 通过；`pnpm -C web dev` 浏览器验证二维码/6 位码/倒计时/过期态/复制/加入错误与成功流程；双实例集成测试覆盖配对互访与失败场景

## 阶段 5：Android 移动端
- [x] T17 Android 构建基础与平台分层
      - 对应：AC-5
      - 范围：go.mod/go.sum 以 tool 方式加入 `github.com/egoist/mygo/cmd/mygo`；新增 `mygo.json`、`resources/icon.png`；`main.go` 按平台取数据目录（Android 用 MyGo `PathUserData/pb_data`，桌面不变）与平台 UI 入口；拆出 `platform_desktop.go`（`//go:build !android`，沿用托盘）与 `platform_android.go` 骨架（`//go:build android`）；`AGENTS.md` 补 Android 命令与备注
      - 验收：`go tool mygo build -platform android` 产出 APK；桌面全量检查通过且行为/数据目录不变
      - 依赖：无
      - 验证：`GOFLAGS=-tags=no_default_driver MYGO_LDFLAGS=-checklinkname=0 go tool mygo build -platform android` 产出 `dist/android/we-local-0.1.0.apk`/`.aab`；桌面 `go test ./...`、`go build ./...`、`go vet ./...`、`gofmt -l .`、`pnpm -C web check`、`pnpm -C web build` 通过；Waydroid x86_64 安装启动后数据写入 MyGo 用户数据目录，Caddy 监听 127.0.0.1:7799（`MYGO_LDFLAGS=-checklinkname=0` 规避 anet 的 go:linkname，`no_default_driver` + `mattn/go-sqlite3` 规避 modernc libc 在 amd64 Android 的 seccomp 崩溃，见 SPEC 阶段 5）
- [x] T18 移动端入口列表与原生 UI
      - 对应：AC-5
      - 范围：新增 `internal/mobileui/`（入口列表构建与单测：管理页、我的主页、启用好友主页、启用服务；store 变化/回到前台时刷新）；`platform_android.go` 用 MyGo 原生 UI 渲染列表，点击 `mygo.Shell.OpenExternal` 用系统浏览器打开；含空/加载/错误态
      - 验收：`internal/mobileui` 单测与原生 UI 测试通过；模拟器上点击条目能在系统浏览器打开对应地址
      - 依赖：T17
      - 验证：`go test ./internal/mobileui/...` 通过（列表构建、配对占位隐藏、空态/错误重试/刷新、`ui.Tester` 点击打开 URL）；Waydroid 实测：原生窗口显示「本机/我的主页/好友/我的服务」，点击管理页在系统浏览器打开 `http://we-net.localhost:7799/`，通过 API 新增服务后列表自动刷新出现「博客」，点击打开 `http://blog.we-net.localhost:7799/`
- [x] T19 Android 前台服务常驻
      - 对应：AC-5
      - 范围：新增 `modules/androidbg/`（`mygo native new -lang kotlin`：Go 接口 + Kotlin 实现 + AndroidManifest，`specialUse` 前台服务 + 常驻通知）；App 启动时启动并持有；非 Android 平台为空操作
      - 验收：模拟器上启动 App 后 `dumpsys activity services` 可见前台服务；切后台/打开系统浏览器后经 `adb forward` 访问 127.0.0.1:7799 仍正常
      - 依赖：T18
      - 验证：`go tool mygo native check modules/androidbg` 通过；Waydroid 启动后 `dumpsys activity services net.remoon.we` 显示 `WeService`（`isForeground=true`、常驻通知）；切到系统浏览器 45s 后进程仍活，`adb forward tcp:17799 tcp:7799` + `curl -H 'Host: we-net.localhost:7799' http://127.0.0.1:17799/` 返回 200、well-known 正常
- [x] T20 阶段 5 验收
      - 对应：AC-5
      - 范围：测试与必要修复；`go test ./...`、`go tool mygo build -platform android`、模拟器安装与 adb 验证；不改验收标准
      - 验收：AC-5 全部满足
      - 依赖：T17、T18、T19
      - 验证：`go test -count=1 ./...`、`go build ./...`、`go vet ./...`、`gofmt -l .`、`pnpm -C web check`、`pnpm -C web build` 通过；多 ABI APK 构建通过（`dist/android/we-local-0.1.0.apk`）；Waydroid x86_64（Android 13/API 33）安装并实测入口列表、系统浏览器打开、后台常驻、adb forward 访问 127.0.0.1:7799 正常

## 阶段 6：策略方案（profiles）
- [x] T21 profiles 数据模型、迁移与 hooks（internal/store/）
      - 对应：AC-6
      - 范围：新增 `profiles` 集合（`name` 唯一、`direct_policy` select、`is_default` bool）与 `friends.profile` 单值 relation；迁移创建默认 profile（`默认`/`auto`）并把现有 `friends.direct_policy` 迁移为 profile 关联后移除该字段；默认 profile 不可删除/不可取消默认、其他 profile 不可设为默认、被引用的 profile 拒绝删除；profiles 变更发事件；`ListProfiles` 读取
      - 验收：store 测试通过（集合与默认 profile、friends 字段形态、旧数据迁移、CRUD/校验、删除保护）
      - 依赖：T20
      - 验证：`go test ./internal/store/...` 通过（新增 `TestMigrationsWithStoreHooksRegistered`、`TestMigrateProfilesFromFriendDirectPolicy`、`TestProfilesAPIAndHooks`，更新迁移与好友 API 测试）
- [x] T25 移除好友密钥字段的响应脱敏
      - 对应：AC-6
      - 范围：删除 `OnRecordEnrich` 中的 `Record.Hide("identity_private", "psk")`，恢复 PB 默认行为（superuser / Admin UI 可见 `hidden` 字段）；同步调整测试与 SPEC/AGENTS 描述
      - 验收：superuser API 响应可读取 `identity_private`/`psk`；Admin UI 中字段有值；相关测试通过
      - 依赖：T21
      - 验证：`go test ./...`、`go build ./...`、`go vet ./...`、`gofmt -l .` 通过（更新 store/pairing/main 测试断言为 superuser 可见）
- [x] T22 协调器按好友 profile 解析直连策略（internal/node/）
      - 对应：AC-6
      - 范围：`ConfigStore` 增加 `ListProfiles`；`friends` 事件与 `profiles` 事件均触发同步；按 `friend.profile` 解析直连策略（空/缺失回落默认 profile，默认缺失按 `auto`），profile/好友变更后按新策略重建 peer
      - 验收：coordinator 测试通过（profile 解析、默认回落、profile 变更触发重建）
      - 依赖：T21
      - 验证：`go test ./internal/node/...` 通过（更新 `TestCoordinatorMapsFriendDirectPolicy` 覆盖显式 profile、默认回落与 profile 变更重建）
- [x] T23 策略方案管理页面与好友页 profile 选择（web/）
      - 对应：AC-6
      - 范围：新增 `/profiles/`、`/profiles/new/`、`/profiles/[id]/edit/` 与 `ProfileForm`；导航加入策略方案；好友页与 `/friends/new/` 改为选择 profile 并展示 profile 名称与直连策略；API 客户端与类型同步
      - 验收：`pnpm -C web check` 与 `pnpm -C web build` 通过；页面覆盖常态/空/错误/禁用与默认 profile 不可删提示
      - 依赖：T21、T22
      - 验证：`pnpm -C web check` 通过（0 errors/0 warnings）；Svelte 自动修复检查全部无问题；`pnpm -C web build` 通过
- [x] T24 阶段 6 验收
      - 对应：AC-6
      - 范围：测试与必要修复；不改验收标准
      - 验收：AC-6 全部满足；仓库全量检查通过
      - 依赖：T21、T22、T23
      - 验证：`go test ./...`、`go build ./...`、`go vet ./...`、`gofmt -l .`、`pnpm -C web check`、`pnpm -C web build` 通过

## 阶段 7：策略方案服务访问控制（profiles.allowed_services）
- [x] T26 profile 允许访问服务列表、预置 @ 主页服务与入站鉴权
      - 对应：AC-7
      - 范围：`profiles` 新增多选 relation `allowed_services`（关联 `services`，删除服务自动移除）；迁移预置 `@` 主页服务（空 upstream/caddyfile 表示内置主页）并给默认 profile 预设 `@`，存量非默认 profile 保持为空；Caddyfile 生成支持空 `@`；协调器分配唯一 loopback peer IP 并按 profile `allowed_services` 对入站服务鉴权（`home` ↔ `@`，空拒绝，403 `service_forbidden`，`_pair` 不受限）；前端 ProfileForm 多选服务、策略方案列表展示可访问服务；同步 SPEC/TASKS/AGENTS 与 e2e 脚本
      - 验收：AC-7 全部满足；store/caddymod/node/main 测试与全量检查通过
      - 依赖：T24
      - 验证：`go test ./...`、`go build ./...`、`go vet ./...`、`gofmt -l .`、`pnpm -C web check`、`pnpm -C web build` 通过（新增 store 迁移/关系校验测试、访问控制单测与集成/e2e 权限配置；Svelte autofixer 无问题）

## 后续阶段（待细化）
- 暂无（iOS 不考虑，见 SPEC.md「不做」）

## 完成定义
- [x] 所有 AC 通过
- [x] 全量检查命令通过
- [x] 无调试代码、临时文件、被注释掉的代码
