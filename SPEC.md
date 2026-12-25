# we 规格书

- 状态：done
- 更新：2026-12-21
- 相关：AGENTS.md、TASKS.md、docs/design.md（待建）

## 1. 目标
we-local 的桌面 GUI 前端：Go 单程序。内嵌 Caddy 作唯一路由前层（Caddyfile 配置 + 热重载），PocketBase 存储（零端口），SvelteKit 管理面板，we-local sdk 隧道引擎，MyGo 系统托盘（桌面）与移动端入口（Android）。本机 7799 端口提供全部 HTTP 能力。

## 2. 范围
### 已完成（阶段 0：骨架）
- Go + SvelteKit 双目录骨架，`go build ./...` 与 `pnpm -C web build` 通过
- go.mod 引用 we-local（`replace remoon.net/we-local => ../we-local`）、PocketBase、内嵌 Caddy、MyGo
- 内嵌 Caddy 前层 + 4 个自定义模块骨架（welocal_pb / welocal_web / welocal_home / welocal_tunnel）
- PocketBase 经 memListener 零端口启动（`apis.Serve` 完整生命周期，cron 正常）
- MyGo 托盘骨架（App.Run + tray 图标 + 点击打开 `http://we-net.localhost:7799`）
- SvelteKit adapter-static + Tailwind + `trailingSlash='always'`

### 阶段 1：数据与配置基础（已完成）
- `internal/store/`：PocketBase 数据模型与迁移，`settings`（KV）/`friends`/`services` 三集合，字段校验与默认值
- 配置 CRUD 直接用 PocketBase 内置 REST API（`/api/collections/{collection}/records`），不写 `internal/api/` 手写 CRUD；本地 loopback 请求经 Go 中间件自动以首个 superuser 身份执行，`InstallFunc` 内创建初始 superuser
- `welocal_home`：`/.well-known/we-local.json` 实时读取启用的 services；`we.localhost` 主页实时读取 store（settings + services）
- 本阶段只落数据与配置 API，不接隧道动态配置、不做服务反代路由热重载与前端页面

### 阶段 2：配置生效（已完成）
- `friends` / `settings` / `linkers` → sdk 节点动态更新：启动时按 store 加载，之后由 PocketBase hooks 增量同步（`AddPeer` / `UpdatePeer` / `RemovePeer`、`SetDeviceOptions`、`SetLinkURLs`）
- `settings.stun_urls` → sdk Direct STUN；启用的 `friends` → sdk PeerConfig（alias、per-peer X25519 密钥、peer_public、psk/pairing_code、whip_urls）；未禁用的 `linkers` → device link URLs；`linkers.status` 写入配置态
- `do_action` 生效：friends/linkers `reconnect` / `disconnect`，services `reload`
- `services`（含特殊 `@` 主页服务）→ Caddyfile 路由生成与 `caddy.Load` 热重载
- 入站隧道分发：sdk ServeSession 按 service 分发 → 重写 Host 为本机 Caddy 对应 host → Caddy 反代
- `friends` / `settings` / `linkers` / `services` 变更即时生效，隧道互访打通

### 阶段 3：管理面板（已完成）
- `web/` 改为 SvelteKit SPA 模式（`prerender = true` + `ssr = false`，保持 `trailingSlash = 'always'`），客户端通过同源 `/api/collections/...` 走 PocketBase 内置 REST API；好友服务发现走只读接口 `GET /api/welocal/friends/{id}/services`（服务端经隧道读取好友 well-known）
- 自研基础组件（按钮、输入、卡片、开关、确认对话框、字段错误、空态、加载、通知），响应式、键盘可操作；导航：主页 `/`（精简好友列表与弹窗服务）、好友 `/friends/`、策略方案 `/profiles/`、服务 `/services/`、连接器 `/linkers/`、设置 `/settings/`
- 好友管理：首页 `/` 好友列表只展示已启用好友条目（alias/display_name，不展示完整密钥/连接详情）；点击好友弹出对话框加载其提供的服务（含加载/空/错误态，展示服务名/标题/描述与访问地址 `http://<service>.<alias>.we.localhost:<端口>`）；独立页面 `/friends/` 展示好友条目（列表内展示连接状态徽标并直接启用开关、「重置节点」按钮（`do_action=reconnect`；禁用即断开，不再单独提供断开按钮）；首页 `/` 同样展示连接状态徽标，每 3 秒轮询刷新），点击好友弹出 `FriendManageDialog` 管理（可编辑 alias、display_name、Whip URLs、策略方案、按需连接，只读 identity_public，删除确认），列表行提供「查看服务」入口弹出 `FriendDialog` 读取好友服务；首页 `/` 与 `/friends/` 好友列表提供搜索框，按 alias/display_name 大小写不敏感过滤（无匹配显示空态并可清空），首页好友条目的「查看服务」左侧提供「好友管理」链接（`/friends/?q=<alias>`）自动填入该 alias 并筛出对应好友；`/friends/<alias>/services/` 保留为直达路由；添加好友表单（`/friends/new/`，alias、display_name、peer_public、psk/pairing_code 至少一个、profile、whip_urls、on_demand、enabled）；策略方案管理（`/profiles/`、`/profiles/new/`、`/profiles/[id]/edit/`：列表/新增/编辑/删除，默认 profile 不可删）；配对（`/friends/pair/invite/`、`/friends/pair/join/`）；PB 字段校验错误按字段展示
- 页面内选项与子视图各有独立子路径（添加、配对邀请/加入、好友服务、服务新增/编辑、Linker 新增/编辑），支持刷新与浏览器后退/前进
- 主页设置：settings 的 `name` 与 `profile`（title/bio/avatar）表单，PATCH KV 行
- 服务管理：列表/新增/编辑/删除/启停；特殊 `@` 主页服务标注说明；显示访问地址 `http://<name>.we-net.localhost:7799`；支持 `do_action=reload`；支持 `caddyfile` 自定义配置声明（留空时默认 `reverse_proxy upstream`）
- 连接器管理（linkers）：列表展示 name、禁用/配置态（status）、linker URL、whip URL；新增/编辑（name、linker、whip、disabled）、启停、删除（确认）、`do_action=reconnect/disconnect`；PB 字段校验错误按字段展示
- 所有变更成功后刷新数据并反馈结果

### 阶段 4：好友配对（已完成）
- 修改 we-local sdk 增加配对模式（已确认，改动与提交在 `../we-local`）：`PeerConfig` 增加 `Pairing` 标志；配对模式下 `Dial.PeerPublic` 可为空、`Dial.PairingCode` 非空；入站握手在配对模式下跳过公钥预比对，配对码通过后把对端 static 回写为该 peer 的 `PeerPublic` 并通过回调通知上层
- A 生成邀请（邀请链接 + 二维码 + 6 位确认码，5 分钟过期，最多 3 次尝试）时即创建 `friends` 记录（非临时：A 长期身份、`peer_public` 空、`pairing_code=secret`、占位 alias），协调器以配对模式 `AddPeer` 并注册内部 `_pair` service
- B 生成自己的长期 X25519 身份并 `AddPeer`（B 长期身份 + A 公钥 + `secret` + 邀请中的 A whip_urls），通过隧道调用 A 的 `_pair` service 发送 6 位码与自身信息
- A 校验 6 位码/过期/尝试次数后生成 PSK，把握手回写的 B 公钥写入 `friends.peer_public` 并写入 `psk`/alias/`display_name`/`whip_urls`、清空 `pairing_code`，返回 PSK；B 写入本机 friends（B 长期身份 + A 公钥 + PSK）
- 邀请状态放内存（invite_id、secret、6 位码、过期时间、尝试次数）；`friends.peer_public` 改为可选（配对期间为空，配对成功回写）
- 新增配对 HTTP 接口：`POST /api/welocal/pair/invite`、`POST /api/welocal/pair/join`（注册在 PocketBase Router，沿用 JSON 错误结构）
- 前端好友页增加配对入口：生成邀请（复制链接、二维码、6 位码、过期提示）与加入邀请（粘贴链接 + 输入 6 位码）；二维码使用前端 npm `qrcode` 依赖
- 生成邀请的 A 端 `whip_urls` 取自已启用 `linkers` 的 `whip` 字段，无法获取时给出明确错误（B 需要用它拨号 A）；加入的 B 端 `whip_urls` 可选（缺省取本机启用 linkers 的 `whip`，可为空），为空时由 B 主动连接 A，A 复用该隧道双向访问 B
- we-local sdk 支持单条隧道双向复用：出站 session 也接受对端请求（`ManagerConfig.OnSession`），网关的 friend session source 优先使用活跃入站 session、否则走本机出站 manager；无 `whip_urls` 的 peer 仍可接收并复用入站连接；peer 既无出站 manager 又无活跃入站 session 时立即返回 `ErrPeerNotConnected`，tunnel handler 返回 502 `friend_offline`「好友未连接」

### 阶段 5：移动端（Android，已完成）
- 同一主程序支持 Android（Go 构建标签区分桌面/移动）：手机上同样运行 PocketBase（零端口）、内嵌 Caddy（127.0.0.1:7799）与 we-local sdk；桌面与 Android 数据目录均使用 MyGo 用户数据目录（`PathUserData` 下 `pb_data`）
- Android 上 PocketBase 的 SQLite 驱动改用 `github.com/mattn/go-sqlite3`（cgo，`no_default_driver` 构建标签 + `pocketbase.Config.DBConnect`）：PocketBase 默认的纯 Go 驱动 `modernc.org/libc v1.80.1` 在 linux/amd64 上直接调用 `SYS_lstat`/`SYS_stat`，被 Android seccomp 拦截导致启动崩溃（Waydroid x86_64 实测）；桌面端保持默认纯 Go 驱动
- 移动端主页为 MyGo 原生 UI 入口列表，数据实时来自本机 store：管理页 `http://we-net.localhost:7799`、我的主页 `http://we.localhost:7799`、启用的好友主页 `http://<alias>.we.localhost:7799`、启用的服务 `http://<name>.we-net.localhost:7799`；点击用系统浏览器打开（`mygo.Shell.OpenExternal`）
- 后台常驻：新增 Kotlin 原生模块 `modules/androidbg/` 启动 `specialUse` 类型前台服务（常驻通知），App 启动即持有，切到后台/系统浏览器后本地服务持续可用（不用 MyGo `Power.KeepRunning`，其仅约 3 分钟）
- 新增 `mygo.json` 与 `resources/icon.png`；Go 模块以 tool 方式加入 `github.com/egoist/mygo/cmd/mygo`（v1.0.0-beta.14），用 `go tool mygo build -platform android` 构建

### 阶段 6：策略方案（profiles，已完成）
- 新增 `profiles` 集合（`name` 唯一、`direct_policy` select、`is_default` bool）；迁移创建默认 profile（`默认`，`direct_policy=auto`）
- `friends` 增加单值 relation `profile`（可选，空 = 默认 profile），移除 `friends.direct_policy`；已有好友的 `direct_policy` 取值迁移为对应 profile 关联（`auto` 留空回落默认，`relay_only`/`direct_only` 生成对应 profile）
- 默认 profile 不可删除、不可取消默认，其他 profile 不可设为默认；被好友引用的 profile 拒绝删除；协调器按 `friend.profile` 解析生效直连策略并在 profile 变更时重建成员 peer
- 管理面板新增 `/profiles/` 策略方案管理（列表/新增/编辑/删除），好友列表与添加好友改为选择策略方案
- 阶段 7 补充：`/profiles/` 布局同时加载服务列表，编辑/新增表单支持多选 `allowed_services`，已允许服务支持拖动/上移下移排序并保存数组顺序，列表展示各方案可访问服务（按数组顺序，空显示禁止访问所有服务）

### 阶段 7：策略方案服务访问控制（已完成）
- `profiles` 新增多选 relation `allowed_services`（关联 `services` 记录，`CascadeDelete=false`，删除服务时自动从 profile 中移除）；为空表示该 profile 下好友不能访问任何服务
- 迁移预置 `@` 主页服务（`enabled=true`，`upstream`/`caddyfile` 为空表示使用内置主页）；仅默认 profile 预设允许 `@`，存量非默认 profile 保持为空（升级后严格拒绝，需手动配置）
- 协调器为每个好友分配稳定唯一的 loopback peer IP（sdk `PeerConfig.IP`），入站请求按 RemoteAddr 反查好友→profile→allowed_services 鉴权；`home` 入站服务映射 `@` 权限；无权限返回 403 `service_forbidden`；内部服务 `_pair` 不受限；profile 或服务权限变更后立即生效（无需重建 peer/服务 handler）

### 不做（Non-goals）
- 不做 iOS 移动端
- 不做 VPN / TUN / 整网 IP
- we-local 为独立仓库，仅通过 sdk / gateway 集成；修改 we-local 前先征得确认（阶段 4 配对模式已确认需修改）
- 永不使用 TLS（本地 loopback，隧道加密在 we-local 层）

## 3. 行为 / 用户场景
- 场景 1（管理）：托盘点击打开 `http://we-net.localhost:7799`，看到好友列表，可添加好友、配置暴露服务与主页
- 场景 2（主页）：访问 `http://we.localhost:7799` 看到自己主页（默认 welocal_home，可改成反代其它端口）；访问 `http://<friend>.we.localhost:7799` 打开好友主页（经隧道）
- 场景 3（互访）：访问 `http://blog.<friend>.we.localhost:7799` 走隧道访问好友暴露的服务；好友访问我的 `<service>.we-net.localhost` 经隧道 + Caddy 反代到本机 upstream
- 场景 4（移动端，Android）：手机上打开 MyGo App，主页显示入口列表；点击用系统浏览器打开管理页、我的主页、好友主页或我的服务链接；App 切到后台后本地服务仍经常驻前台服务存活
- 场景 5（配对）：A 生成邀请链接/二维码与 6 位码 → B 粘贴链接并输入 6 位码 → 双方自动互写好友并建立连接，免手动配置即可互访

## 4. 验收标准（必须可验证）
- AC-0（阶段 0，已完成）：`go build ./...` 与 `pnpm -C web build` 通过；程序启动后 Caddy 监听 7799、PocketBase 零端口且 cron 正常、托盘可点击打开管理页、四个 host 路由命中
- AC-1（阶段 1）：
  - 全新数据目录启动后自动创建 `settings` / `friends` / `services` / `linkers` 集合与默认 settings 键（`name`/`profile`/`stun_urls`）
  - PocketBase 内置 CRUD（`/api/collections/{collection}/records`）可完成规定的 CRUD；本地 loopback 请求经中间件自动以 superuser 身份执行（`InstallFunc` 创建初始 superuser `admin@we-net.localhost` / `admin@we-net.localhost`）；错误响应沿用 PB 默认结构 `{"status","message","data"}`；`identity_private` 与 `psk` 为 `hidden` 字段（PB 默认对 superuser 可见，本地 loopback 自动 superuser 可读写，不做额外脱敏）
  - `GET http://we.localhost:7799/.well-known/we-local.json` 实时反映启用的 services（按 profile 过滤）；`http://we.localhost:7799/` 实时反映 settings；services 只含 `name`/`title`/`description`，不含绝对 URL
  - `go test ./internal/...` 与仓库全量检查通过
- AC-2（阶段 2）：
  - 启动时按 store 加载 sdk 节点：`settings.stun_urls`、启用的 `friends`（alias + X25519 身份 + peer_public + psk/pairing_code + whip_urls）、未禁用的 `linkers`（linker URL）生效
  - 经 PB CRUD/PATCH 增删改好友、修改 STUN、启停 linker 后 sdk 节点动态更新；`friends`/`linkers` 的 `do_action` `reconnect` / `disconnect` 执行后字段清空且连接行为生效；`linkers.status` 反映配置态（`connecting` / `stopped` / `disabled`）
  - 启用的 services 生成 `<service>.we-net.localhost` 反代到对应 upstream；启用 `@` 时 `we.localhost` 主页反代其 upstream，否则内置 `welocal_home`；`/.well-known/we-local.json` 始终由 `welocal_home` 提供；配置变化或 `do_action=reload` 后立即热重载，`do_action` 清空
  - 入站隧道按 service 分发并重写 Host 到本机 Caddy 对应 host：好友可访问我的主页（`home`）与启用服务，未启用或不存在的服务不可访问
  - 双实例（或本地 relay 集成测试）互访主页与服务通过；`go test ./...` 与仓库全量检查通过
- AC-3（阶段 3）：
  - `pnpm -C web build` 产物可在 `we-net.localhost:7799` 根路径（非 `/api`）访问，`trailingSlash='always'`，页面为 SPA 模式
  - `/`（进入管理面板的首页）展示精简好友列表，且只显示已启用好友（仅 alias/display_name，页面不展示 `identity_private`/`psk` 等技术详情）；点击好友弹出对话框仅加载其提供的服务（服务名/标题/描述与访问地址，含加载/空/错误态）；完整好友信息与管理操作在独立页面 `/friends/`；添加好友与配对有独立路径并支持刷新/后退；唯一冲突、格式错误、`psk`/`pairing_code` 至少一个等 PB 校验错误按字段展示
  - `/friends/` 好友管理页（好友条目列表，点击在 `FriendManageDialog` 弹窗中管理，不含查看好友服务入口）；`/friends/new/` 添加好友；`/friends/pair/invite/` 生成邀请、`/friends/pair/join/` 加入邀请（`/friends/pair/` 跳转 `/friends/pair/invite/`）
  - `/settings/` 可读取并 PATCH settings 的 `name`/`profile`，保存后主页立即反映变化
  - `/services/` 可列表、启停、删除、重载服务；`/services/new/` 新增与 `/services/<name>/edit/` 编辑（`@` 用 `%40` 编码）有独立路径；支持 upstream 与 Caddyfile 配置声明（留空 Caddyfile 时默认 `reverse_proxy upstream`，填写后替代默认路由）；`@` 特殊主页服务有标注，显示访问地址，`do_action=reload` 后字段清空且路由生效
  - `/linkers/` 可列表、启停、删除、触发 `reconnect`/`disconnect`；`/linkers/new/` 新增与 `/linkers/<id>/edit/` 编辑（name、linker、whip、disabled）；校验错误按字段展示，status 展示配置态
  - 覆盖常态/空/加载/错误/禁用状态，响应式且键盘可操作；`pnpm -C web check`、`pnpm -C web build` 与仓库全量检查通过；启动后手动验证页面与 API 交互正常
- AC-4（阶段 4）：
  - we-local sdk 配对模式可用：配对模式 peer 可携带空 `PeerPublic` 完成首次握手，握手成功后 `PeerPublic` 回写为对端真实公钥；非配对模式行为不变（we-local 仓库测试通过）
  - A 通过界面/接口生成邀请，得到邀请链接、二维码、6 位码与过期信息；邀请 5 分钟过期且最多 3 次尝试，过期或错误码后加入失败并给出明确错误
  - B 粘贴邀请链接并输入正确 6 位码后，A 与 B 的 `friends` 记录各自就绪：per-peer X25519 密钥匹配（B 公钥由 B 生成、握手回写为 `peer_public`）、PSK 一致且 `has_psk=true`、`pairing_code` 清空、`whip_urls` 与别名已写入；内部 `_pair` service 清理完成，邀请不可重复使用
  - 配对完成后双方无需手动配置即可经隧道互访主页与启用服务；重复使用、错误邀请、错误码、尝试超限不能再次配对
  - 前端好友页可完成生成邀请（含二维码渲染、复制链接）与加入邀请流程，展示过期/错误/成功状态
  - `internal/pair` 单测、双实例集成测试、`go test ./...` 与 `pnpm -C web check` / dev 页面验证通过（前端开发期用 `pnpm dev`）
- AC-5（阶段 5，Android 移动端）：
  - `go tool mygo build -platform android` 产出 APK；桌面端全量检查（`go test ./...`、`go build ./...`、`go vet ./...`、`gofmt -l .`、`pnpm -C web check`、`pnpm -C web build`）仍通过且行为/数据目录不变
  - Android 启动后：Caddy 监听 127.0.0.1:7799、PocketBase 零端口、sdk 节点启动，数据写入 MyGo 用户数据目录
  - App 主页显示入口列表（管理页、我的主页、启用的好友主页、启用的服务），随 store 变化刷新；点击条目用系统浏览器打开对应 URL
  - 切到后台/系统浏览器后进程保持运行：前台服务（常驻通知）存在，经 `adb forward` 访问 127.0.0.1:7799 的管理页与 `/.well-known/we-local.json` 仍正常响应
  - 入口列表构建与原生 UI 视图有自动化测试（无需 Android 设备即可跑）；模拟器（AVD）上完成安装与上述验证
  - iOS 不考虑
- AC-6（阶段 6，策略方案）：
  - 全新数据目录启动后存在 `profiles` 集合与默认 profile（`is_default=true`、`direct_policy=auto`）；`friends` 含单值 `profile` relation（指向 `profiles`，空 = 默认）且不再有 `direct_policy` 字段；已有好友的 `direct_policy` 迁移为对应 profile 关联
  - 默认 profile 不可删除且不可取消默认；被好友引用的 profile 删除返回 400；未被引用的 profile 可删除
  - 协调器按 `friend.profile` 解析直连策略（空或缺失回落默认 profile，默认缺失按 `auto`）；profile 或好友变更后 peer 按新策略重建
  - `/profiles/` 可列表、新增、编辑、删除策略方案；好友页与 `/friends/new/` 可选择策略方案并正确展示当前策略方案
  - `go test ./...` 与 `pnpm -C web check`、`pnpm -C web build` 通过
- AC-7（阶段 7，策略方案服务访问控制）：
  - 迁移预置 `@` 主页服务（空 upstream/caddyfile 使用内置主页），默认 profile 的 `allowed_services` 预设为 `@`；存量非默认 profile 保持为空
  - 好友只能访问其 profile `allowed_services` 包含且已启用的服务；列表为空时主页与所有服务均返回 403；`@` 控制主页（含 well-known），`_pair` 不受限；profile 权限修改立即生效
  - `/profiles/` 编辑页可多选服务；列表展示可访问服务；`pnpm -C web check`、`pnpm -C web build` 与 `go test ./...` 通过

## 5. 约束
- 技术栈：Golang 1.27 + PocketBase v0.43.x（`ganigeorgiev.com/pocketbase/pocketbase`）+ 内嵌 Caddy v2 + we-local sdk + MyGo（beta）+ pnpm + TypeScript + SvelteKit（adapter-static）
- 监听：唯一 TCP 127.0.0.1:7799；PocketBase / 隧道 / 静态均零端口（进程内）
- 安全：默认只监听本机 loopback；隧道加密沿用 we-local（Noise IK）
- 依赖限制：不新增 Web 框架 / ORM；隧道只用 we-local sdk
- 移动端：阶段 5 仅 Android；Android 常驻使用 specialUse 前台服务（Play 上架需申报）
- 操作尽量走 PocketBase 后台（内置 CRUD / Admin UI），SvelteKit 只是简化；执行类操作统一用 `do_action` 字段触发（PATCH 设置，PB `OnRecordUpdateRequest` hook 读取后清空并执行，参考 go-onebots）

## 6. 接口与数据契约
- 路由（Caddyfile 唯一配置中心）：
  - `we-net.localhost`：`/api`、`/_` → PB；其它 → SvelteKit embed
  - `we.localhost`：
    - 主页：`services` 中存在启用的 `@`（特殊主页服务）时反代其 upstream，否则内置 `welocal_home`
    - 固定路由 `GET /.well-known/we-local.json`：服务发现，告诉好友我暴露了哪些服务
  - `<service>.we-net.localhost`：自己暴露的服务（reverse_proxy 本机 upstream）
  - `<friend>.we.localhost`、`*.<friend>.we.localhost`：好友主页/服务（welocal_tunnel）
- well-known 返回（v1）：
  ```json
  {
    "v": 1,
    "services": [{"name": "blog", "title": "博客", "description": "…"}]
  }
  ```
  `services` 按请求好友的 profile `allowed_services` 过滤并按该数组顺序返回，按 profile 缓存（本地请求返回全部启用服务，按 `name` 排序）
  服务只给名字、不给绝对 URL（访问者按自己当前 Host 拼，避免别名泄漏）
- 入站（好友→我）：隧道 → sdk ServeSession 按 service 分发 → 重写 Host 为本机 Caddy 对应 host → Caddy 反代

### 数据模型（阶段 1，PocketBase collections）
- `settings`（KV 集合，`key` + `value`，缺省自动创建默认 key）
  - `key`（text，唯一，不可修改）：配置键；允许任意 key，已知 key 校验 value，未知 key 原样保存
  - `value`（json）：配置值
  - 已知 key 与默认值：
    - `name`：我的显示名（字符串，≤100）
    - `profile`：`{"title":"","bio":"","avatar":""}`（JSON 对象，字符串字段）
    - `stun_urls`：JSON 字符串数组，直连 STUN 列表
- `linkers`（设备入站 linker 列表，参考 ../well linkers 表）
  - `name`：可选名称（≤100）
  - `disabled`（bool，默认 false）：禁用该 linker
  - `status`（text，可选）：运行时状态（阶段 2 写入）
  - `linker`（URL，必填，`ws://`、`wss://`、`http://`、`https://` 或 `ssh://user:pass@sshd.host:22/80/127.0.0.1`）：设备入站 linker link URL（we-local `device.linkURLs`；ssh 为反向 SSH 端口转发）
  - `whip`（URL，可选）：对应 whip 地址
  - `do_action`（select，可选，枚举 `reconnect`/`disconnect`）：执行类操作入口，见「do_action 机制」；阶段 2 生效
- `profiles`（策略方案，阶段 6/7）
  - `name`（text，必填，≤100，唯一）：策略方案名称
  - `direct_policy`（select，可选，枚举 `auto`/`relay_only`/`direct_only`，默认 `auto`）：该方案的直连策略
  - `allowed_services`（relation 多选，关联 `services`，`CascadeDelete=false`，最多 200 项）：允许该 profile 下好友访问的服务；为空表示不允许访问任何服务；数组顺序即服务展示顺序（策略方案列表与好友发现接口均按此顺序）；默认 profile 预设 `@` 主页服务；删除服务时自动从该列表移除
  - `is_default`（bool）：默认策略方案标记；初始迁移创建一条（`默认`，`auto`）；默认 profile 不可删除、不可取消默认，其他 profile 不可设为默认
- `friends`
  - `alias`（唯一，`^[a-z0-9-]{1,32}$`，对应 `<friend>.we.localhost`）
  - `display_name`
  - `identity_private` / `identity_public`：X25519 密钥（hex，32 字节；每个好友关系独立，创建时自动生成）
  - `peer_public`：对方在该关系中的公钥（hex，32 字节；可选，配对模式期间为空，配对成功由 sdk 握手回写）
  - `psk`：关系 PSK（hex，32 字节，可选）；`pairing_code`（可选）；两者至少一个非空
  - `has_psk`（bool，由 hook 根据 `psk` 是否非空自动维护，供面板展示）
  - `profile`（relation 单值，可选，指向 `profiles`）：好友使用的策略方案；为空或指向不存在记录时使用默认 profile（阶段 6；原 `direct_policy` 已迁移移除）
  - `whip_urls` JSON 字符串数组（可选，出站拨号）
  - `on_demand`（bool，默认 true）：按需连接，仅访问时拨号，空闲 120s 自动断开且不后台重连
  - `enabled`（默认 true）
  - `identity_private` 与 `psk` 字段 `hidden`：非 superuser 响应不返回；本地 loopback 自动 superuser（含 Admin UI）可见可写，不做额外隐藏
  - `do_action`（select，可选，枚举 `reconnect`/`disconnect`）：执行类操作入口，见「do_action 机制」；`disconnect` 同时将 `enabled` 置为 `false`（断开即禁用）；阶段 2 生效
- `services`（我暴露的服务）
  - `name`（唯一，`^(@|[a-z0-9-]{1,32})$`，对应 `<service>.we-net.localhost`；特殊名 `@` 表示主页服务，迁移默认预置；`upstream`/`caddyfile` 均为空时使用内置主页，否则反代其 upstream 或执行其 Caddyfile 配置作为 `we.localhost` 主页）
  - `title` / `description`
  - `upstream`：本机上游（`host:port` / `http(s)://host:port` / `unix//path`）；普通服务未填写 `caddyfile` 时必填，`@` 可为空
  - `caddyfile`（text，可选，≤8192）：直接保存 Caddyfile 式配置声明（站点块内指令，如 `reverse_proxy ...`、`handle ... { ... }`、`file_server ...`）；为空时默认生成 `reverse_proxy <upstream>`，非空时替代默认路由声明
  - `enabled`（默认 true）
  - `do_action`（select，可选，枚举 `reload`）：执行类操作入口，见「do_action 机制」；阶段 2 生效

### 配置 API（阶段 1，使用 PocketBase 内置 CRUD，经 `we-net.localhost` 访问）
- 不手写 `internal/api/`，直接暴露 PocketBase 内置 REST API（Caddyfile 的 `/api` → PB 已覆盖此路径）：
```
GET    /api/collections/settings/records          （KV 行列表，可按 ?filter=key='name' 过滤）
GET    /api/collections/settings/records/{id}     （单条 KV 行）
POST   /api/collections/settings/records          {key, value}（写入新增/未知 key）
PATCH  /api/collections/settings/records/{id}     {value}（按行 id 更新 value；key 不可修改）
DELETE /api/collections/settings/records/{id}
GET    /api/collections/friends/records
POST   /api/collections/friends/records           {alias, display_name?, peer_public?, psk?, pairing_code?, profile?, whip_urls?, on_demand?, enabled?}
PATCH  /api/collections/friends/records/{id}      {alias?, display_name?, peer_public?, psk?, pairing_code?, profile?, whip_urls?, on_demand?, enabled?}
DELETE /api/collections/friends/records/{id}
GET    /api/collections/profiles/records
POST   /api/collections/profiles/records          {name, direct_policy?, allowed_services?}（allowed_services 为 services 记录 ID 数组）
PATCH  /api/collections/profiles/records/{id}     {name?, direct_policy?, allowed_services?}
DELETE /api/collections/profiles/records/{id}     （默认 profile 400；被好友引用 400）
GET    /api/collections/services/records
POST   /api/collections/services/records          {name, title?, description?, upstream?, caddyfile?, enabled?}（普通服务 upstream 与 caddyfile 至少一个；@ 两者可空）
PATCH  /api/collections/services/records/{id}     {title?, description?, upstream?, caddyfile?, enabled?}
DELETE /api/collections/services/records/{id}
GET    /api/collections/linkers/records
POST   /api/collections/linkers/records           {name?, disabled?, status?, linker, whip?}
PATCH  /api/collections/linkers/records/{id}      {name?, disabled?, status?, linker?, whip?, do_action?}
DELETE /api/collections/linkers/records/{id}
```
- 好友连接状态（管理面板用只读接口）：`GET /api/welocal/friends/status`，返回 `{items: [{id, alias, state, connected, transport, inbound, outbound, session_id?}]}`（`state` 为 `disconnected`/`connecting`/`relay`/`direct`，前端展示为 未连接/连接中/中继/直连；好友连接按需建立，空闲且未在拨号时为 `disconnected`，请求正在等待建连时为 `connecting`；`transport` 为 `relay`/`direct` 或空；状态来自 sdk `PeerStatuses()`）；隧道未就绪 503、读取好友失败 500，错误结构沿用 `{"status","message","data"}`
- 好友服务发现（管理面板用只读接口）：`GET /api/welocal/friends/{id}/services`，服务端经 sdk 隧道请求好友 `http://home.<alias>.we.localhost/.well-known/we-local.json`，返回 `{port, services: [{name, title, description}]}`（`port` 为当前本机服务端口，供前端拼接服务访问地址）；好友不存在 404、好友禁用 409、隧道或好友响应异常 502，错误结构沿用 `{"status","message","data"}`
- 鉴权：Go 中间件（PB `OnServe` 挂到 Router）识别本地 loopback 请求，自动注入首个 superuser 上下文以通过 collection API rules；`InstallFunc` 内创建初始 superuser（`admin@we-net.localhost` / `admin@we-net.localhost`）
- 好友的 `identity_private` / `psk` 为 `hidden` 字段（非 superuser API 不返回；本地 loopback 自动 superuser 及 Admin UI 可见）；`has_psk` 供面板展示；POST 创建好友时经 PB `OnRecordCreateRequest` hook 服务端生成 per-peer X25519 密钥对（`identity_private` / `identity_public`）
- 错误响应沿用 PB 默认结构 `{"status","message","data"}`：字段校验失败 400、记录未找到 404、唯一约束冲突 400（PB 行为）
- `/.well-known/we-local.json`：只返回 `{v, services}`；`enabled=true` 的 services 按请求好友的有效 profile `allowed_services` 顺序过滤返回（去重，跳过未启用或不存在的服务；本地请求无 profile 时返回全部启用服务，按 `name` 排序，包含 `@` 主页服务）并按 profile 缓存过滤结果；入站好友请求在访问控制层直接按 peer IP 反查 profile 后响应（不附加额外请求头），services 或 profiles 变更时清空缓存

### 配置生效（阶段 2）
- sdk 映射：
  - `settings.stun_urls` → `relay.DirectConfig.STUN`（经 `sdk.SetDeviceOptions` 及节点默认 direct 生效）
  - `friends`：`enabled=true` → `sdk.PeerConfig{Name: alias, IP: 稳定唯一 loopback IP, Dial: tunnel.DialConfig{Identity: {Private, Public}, PeerPublic, PSK, PairingCode}, WhipURLs: whip_urls, Direct: {STUN: stun_urls, Policy: profile.direct_policy}, OnDemand: friend.on_demand}`（hex 字段解码为字节；`psk` 为空则不设；`profile` 为空或缺失回落默认 profile，默认 profile 的 `direct_policy` 映射 `relay.Policy`，空值按 `auto`；`enabled=false` 不加载并移除；`profiles` 集合变更同样触发同步；好友 `on_demand=true` 时仅在访问好友时拨号，会话 `IdleTimeout=120s`，空闲 120s 后自动断开且不后台重连，再次访问时重新按需连接；`on_demand=false` 时恢复常驻自动重连）
  - `linkers`：`disabled=false` → `sdk.SetLinkURLs`；`status` 写配置态（`connecting` / `stopped` / `disabled`；sdk 不暴露实时连接状态，阶段 2 不做实时回写）
  - `do_action`：`reconnect` 重置对应节点（移除并重建 peer，丢弃现有会话；仅启用中的好友/未禁用的 linker 会被重新加载，按需好友不会因此立即拨号）；`disconnect` 断开/移除对应连接（friends 同时保存 `enabled=false`，即断开即禁用）；`services` 的 `reload` 重建路由并热重载；保存后字段清空
- Caddy 路由生成（Caddyfile 唯一配置中心，变更走 `caddy.Load`）：
  - 启用 `<name>` → `http://<name>.we-net.localhost:7799`：`caddyfile` 为空时默认 `route { reverse_proxy <upstream> }`；填写 `caddyfile` 时将该声明原样缩进放入站点块（不再生成默认 `reverse_proxy`）
  - 启用 `@` → `http://we.localhost:7799` 主页：`upstream`/`caddyfile` 都为空时保持内置 `welocal_home`；否则 `caddyfile` 为空时默认反代其 upstream，填写时使用其 `caddyfile` 声明，均保留 `/.well-known/we-local.json` 由 `welocal_home` 优先处理；未启用 `@` 时主页由 `welocal_home` 提供
  - Caddy 标准模块随应用注册（支持 `file_server`、`handle`、`respond` 等标准指令）
  - 服务保存前（create/update validate hook）用当前全部启用服务 + 候选记录生成完整 Caddyfile 并通过 Caddyfile adapter 校验，非法配置返回 400（字段 `caddyfile`/`upstream`）且不写入数据库；热重载加载失败仍保留旧配置
- 入站分发与访问控制：sdk 服务键 `home` 对应本机 `we.localhost:7799`（权限名 `@`），各启用 service 键对应 `<name>.we-net.localhost:7799`；入站 handler 用 `PeerConfig.IP`（RemoteAddr）反查好友 profile 的 `allowed_services`（空集合拒绝全部），无权限返回 403 `{"error":{"code":"service_forbidden",...}}`；内部服务 `_pair` 不受限；有权限时重写 Host 后转发本机 Caddy

### do_action 机制（执行类操作统一入口，参考 go-onebots）
- 需要「执行操作」的 collection 加 `do_action` select 字段（`Required=false`），枚举为该集合支持的动作
- 前端 / Admin UI 通过 PATCH 记录设置 `do_action` 触发动作；PB `OnRecordUpdateRequest` hook 读到非空值后：先 `Set("do_action", "")` 清空（保存后不残留），再按值执行对应动作
- 阶段 1 只落字段与 hook 空框架；具体动作（services `reload`、friends/linkers `reconnect`/`disconnect`）在阶段 2 实现；settings 不保留 `do_action`，阶段 2 再定

### 管理面板（阶段 3）
- 前端路由（静态构建，`trailingSlash='always'`）：`/` 好友列表（首页，精简 + 弹窗服务）、`/friends/` 好友管理、`/friends/new/` 添加好友、`/friends/pair/invite/` 生成邀请、`/friends/pair/join/` 加入邀请、`/friends/<alias>/services/` 好友服务、`/profiles/` 策略方案列表、`/profiles/new/` 添加策略方案、`/profiles/<id>/edit/` 编辑策略方案、`/settings/` 设置、`/services/` 服务管理、`/services/new/` 添加服务、`/services/<name>/edit/` 编辑服务、`/linkers/` 连接器管理、`/linkers/new/` 添加 Linker、`/linkers/<id>/edit/` 编辑 Linker；`/friends/pair/` 跳转 `/friends/pair/invite/`
- `+layout.ts` 使用 `prerender = true` 与 `ssr = false`，数据在客户端通过同源 `/api/collections/...` 获取；页面数据在 `+page.ts` 的 `load` 中获取，跨页面复用数据放 `+layout.ts` 的 `load`（`(friends)/+layout.ts` 首页好友列表、`profiles/+layout.ts` 策略方案列表与服务列表、`services/+layout.ts` 服务列表、`linkers/+layout.ts` Linker 列表；`/friends/` 在 `+page.ts` 加载好友与策略方案，`/friends/new/` 在 `+page.ts` 加载策略方案）；变更后用 `invalidate('app:friends' | 'app:profiles' | 'app:services' | 'app:linkers' | 'app:settings' | 'app:friend-services')` 刷新；动态参数路由（`[alias]`、`[name]`、`[id]`）设置 `prerender = false`，`adapter-static` 配置 `fallback: '200.html'`，嵌入 Web Handler 对未命中的页面路径回退 `200.html`（静态资源缺失仍 404）；好友提供的服务通过 `GET /api/welocal/friends/{id}/services` 读取，沿用 loopback 自动 superuser
- API 错误按 PB 默认结构 `{"status","message","data"}` 解析：`data` 中的字段错误映射到对应表单字段，`message` 作为整体错误提示
- 首页好友列表保持精简（不展示 `identity_private`/`psk`/`identity_public`/`whip_urls` 等技术字段）；点击好友在 `FriendDialog` 中按需读取服务发现并展示；`/friends/` 页展示好友条目，点击在 `FriendManageDialog` 弹窗中管理（启停、策略方案、`reconnect`/`disconnect`、删除），不提供查看好友服务入口；创建好友的 `identity_private`/`identity_public` 由服务端 hook 生成
- 好友服务访问地址按 `http://<service>.<alias>.we.localhost:<端口>` 拼接（端口取接口返回的当前本机服务端口）；`@` 主页服务也出现在 well-known 服务列表中，其访问地址为 `http://<alias>.we.localhost:<端口>`
- 服务访问地址按 `http://<name>.we-net.localhost:7799` 展示，`@` 表示主页服务并提示其反代 `we.localhost`

### 好友配对（阶段 4）
- we-local sdk 配对模式（修改在 `../we-local`）：
  - `PeerConfig` 增加 `Pairing bool`；`Pairing=true` 时 `Dial.PeerPublic` 可为空、`Dial.PairingCode` 必填
  - 入站握手（`acceptConfigFor` 的 verify）在配对模式下跳过 `PeerPublic` 比对，仅校验配对码；通过后记录对端 static
  - `Node` 在握手成功后把对端 static 回写为该 peer 的 `PeerPublic`，并触发 `OnPaired(name, peerPublic)` 回调；非配对模式路径不变
  - 单条隧道双向复用：出站 manager 建立 session 后通过 `ManagerConfig.OnSession` 通知 `Node` 在该 session 上接受并服务对端请求；网关 friend session source 优先使用活跃入站 session，无出站 manager 的 peer 复用对端拨入的入站 session，两者都无时立即返回 `ErrPeerNotConnected`
- 邀请链接格式：`we-local://pair?d=<base64url(JSON)>`，JSON 字段：`v`（1）、`id`（invite_id）、`name`（A 显示名）、`public_key`（A 关系公钥 hex）、`whip_urls`（A 的出站拨号地址列表）、`secret`（base64url 握手 secret/配对码）；6 位确认码只保存在 A 的邀请状态与界面展示，不写入链接
- `POST /api/welocal/pair/invite`：生成邀请并创建 A 的 `friends` 记录（A 长期身份、`peer_public` 空、`pairing_code=secret`、占位 alias），以配对模式 `AddPeer`，返回 `{invite_id, link, code, expires_at}`；A 需存在启用且带 `whip` 的 linker，否则返回 400
- B 解析链接后生成自己的长期 X25519 身份，`AddPeer`（B 长期身份、`PeerPublic`=A 公钥、`PairingCode`=secret、`WhipURLs`=邀请中的 A whip_urls），经隧道调用 A 的 `_pair` service
- `POST /api/welocal/pair/join`：请求 `{link, code, display_name?, whip_urls?}`（`whip_urls` 缺省取本机启用 linkers 的 `whip`，可为空）；成功返回 `{friend}`（或好友公开字段）并写入本机 friends；错误沿用 PB 风格 `{"status","message","data"}`
- A 收到加入请求后：校验 invite_id/6 位码/过期/尝试次数；以 sdk 握手回写的 B 公钥为准（与请求体公钥一致性比对）生成 PSK 并写入 friends（`peer_public`=B 公钥、`psk`、alias、`display_name`、`whip_urls`（可为空）、清空 `pairing_code`），返回 PSK；双方 alias 由对方显示名生成（冲突自动加后缀，缺省 `friend`）
- 配对成功后由阶段 2 协调器同步 friends，双方以长期身份 + PSK 重连（非临时）；清理 `_pair` service 与邀请状态；邀请成功/过期/失败后不可重复使用

## 7. 未决问题
- [x] PocketBase 版本确认：v0.43.3（模块路径 `ganigeorgiev.com/pocketbase/pocketbase`）
- [x] we-local 依赖方式：保留本地 replace `../we-local`，与 we-local 同步开发，暂不发布模块版本（阶段 4 配对模式已提交 `../we-local` `c27c34b`）
- [x] 主页服务使用特殊 service 名 `@`（替代 `home_upstream` 配置）
- [x] 好友配对流程（阶段 4 细化，采用 sdk 配对模式）
