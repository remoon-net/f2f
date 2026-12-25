# Changelog

## [0.5.4] - 2026-12-25

- 添加: 策略方案「已允许的服务」拆分为独立两列列表，支持拖动与上移/下移排序，并将顺序保存至 `allowed_services`；策略方案列表与好友发现接口按该顺序返回服务
- 变更: 好友「断开」改为断开即禁用（保存 `enabled=false`），移除好友列表中冗余的「断开」按钮，原「重连」按钮更名为「重置节点」（`do_action=reconnect`），禁用状态下置灰
- 修复: headless 安装包输出到独立目录 `dist/linux-headless-amd64/`

## [0.5.3] - 2026-12-25

- 添加: 添加好友页自动生成本机密钥对与 PSK（支持重新生成与复制）、策略方案选择，Whip URLs 改为可拖拽排序的多行列表，移除配对码字段；新增 `POST /api/welocal/keypair` 接口
- 添加: 加入配对页支持选择策略方案、粘贴邀请链接自动解析并回填对方公钥与 Whip URLs，支持按需连接与创建后立即启用
- 变更: 配对加入接口支持策略方案、对端 Whip URLs、按需连接与启用开关；创建好友接口支持传入身份密钥对

## [0.5.2] - 2026-12-25

- 添加: 独立 `we-local-headless` deb 安装包（不依赖 GTK，内置默认不启用的 `we-local-headless.service`），移除桌面 deb 的 systemd 注入脚本
- 添加: `/api/welocal/version` 版本接口，管理面板侧边栏底部展示源码入口与版本号，设置页新增「关于」卡片
- 变更: 默认 Android 构建只输出 `arm64-v8a` / `armeabi-v7a` / `x86_64` 拆分 APK，通用 APK/AAB 改为单独运行 `make android-universal`
- 变更: 安装包版本改由 `VERSION` 环境变量传入，Makefile 默认 `0.5.2`；headless deb 使用 `go tool nfpm` 构建
- 修复: 切换到桌面宽度时自动关闭移动端导航抽屉，恢复页面滚动并允许侧边栏独立滚动

## [0.5.1] - 2026-12-25

- 添加: 管理面板路由拆分为 `(admin)` / `(guest)` 分组，新增 `/login/` 登录页；支持从 GUI 打开管理页时附带 superuser token 自动登录
- 添加: 管理面板与 PocketBase Admin UI 共用 `localStorage` 登录态，可直接进入 `/_/`
- 添加: 设置页新增「进入 PocketBase」与「退出登录」入口，并将原主页设置改为全局「设置」页
- 添加: Linux deb 安装包内置默认不启用的 `we-local.service`（`--headless`、DynamicUser、StateDirectory），需手动 `systemctl enable --now we-local`
- 变更: 移除本地 loopback 请求自动注入 superuser 的中间件，改为显式 superuser 登录鉴权
- 变更: 登录页默认填入 `admin@we-net.localhost`，打开管理页优先选择该账号
- 变更: 更新 README 安装包与连接方式说明；补充 GPL-3.0 许可证
- 修复: 失效或过期 token 自动清理并跳回登录页

## [0.5.0] - 2026-12-24

- 添加: 管理面板支持中英文界面切换，默认跟随浏览器语言，设置页切换并持久化到 localStorage
- 添加: linker 支持 `http://` 与 `https://` 链接
- 变更: README 改为面向用户的使用说明，提供中文（`README.zh.md`）与英文（`README.md`）版本，开发与构建说明移至 `docs/development.md`
- 变更: 不再为 sdk.Profile 写死 TransportMode，改由 we-local SDK 根据 direct.policy 推导
- 修复: 同步 e2e 浏览器测试到 we-local 新 SDK 配置（profiles/defaultProfile，well-known 去掉已移除的 `name` 字段）

## [0.4.1] - 2026-12-23

- 修复: `make android packages` 中桌面安装包未继承 Android 签名密码环境变量，导致 Windows/Linux 产物使用 `we local debug` 名称与 debug 包名

## [0.4.0] - 2026-12-23

- 添加: 好友直连 whip，新增 `welocal_whip` Caddy 指令，其他节点可直接连接 `ws://<地址>:<端口>/api/salt/whip/<标识>` 而无需 salt linker；所有站点改为监听 `0.0.0.0`
- 添加: 连接器页增加「本地监听」开关（`settings.local_listen`，默认关闭），开启时热重载加载 whip 站点块并展示地址示例
- 添加: 设置页支持 STUN 服务器并设默认值
- 添加: 安卓主页后台保活引导区，提供 MIUI 自启动管理与省电策略设置入口
- 修复: 重启后不自动生成配对码，过期/空码前端显示占位
- 变更: mygo 配置迁移到 `mygo.config.ts`，支持无密钥 debug 包（debug 应用名与包名后缀）
- 变更: Android 构建拆分为各架构目标

## [0.3.1] - 2026-12-22

- 添加: 「加入邀请」支持扫描二维码（摄像头实时识别或选择图片），自动填入邀请链接；支持设置本机好友别名（必填）与显示名称（可选），提交前校验别名格式与重名
- 添加: 「生成邀请」支持选择策略方案、设置好友别名与显示名称；展示未完成待配对列表（二维码、6 位配对码、邀请链接、过期状态与剩余时间），支持重新生成配对码和删除待配对
- 变更: 配对邀请改用 PocketBase `friends` 集合 REST API 创建/查询/重生成/删除（通过 `do_action=pair` / `regenerate_code` 触发），待配对记录持久保留不再自动清理，重启后恢复邀请链接并重新生成内存配对码
- 变更: 好友列表窄屏操作区改为网格布局
- 修复: 邀请二维码密度过高且尺寸过小导致扫码失败；二维码改用低纠错、4 格留白并放大显示，扫描器提升摄像头采集分辨率
- 修复: 移动端弹窗使用 `dvh` 动态视口高度，避免被浏览器工具栏遮挡；新建配对弹窗底部按钮被提示文字挤压换行

## [0.3.0] - 2026-12-22

- 添加: 配对加入方不再要求本端启用 linker whip；B 端无 `whip_urls` 时由 B 主动连接 A，A 复用该隧道双向访问 B；好友无可用连接时查看服务立即返回 502 `friend_offline`「好友未连接」
- 添加: 连接器列表展示实际连接状态（已连接 / 连接失败 / 连接中 / 已停止 / 已禁用），每 2 秒轮询刷新；Whip URL 支持点击
- 添加: `/.well-known/we-local.json` 按请求好友的有效 profile `allowed_services` 过滤并缓存（按 peer IP 识别，不附加额外请求头，services/profiles 变更时清空缓存）；`@` 主页服务也纳入 well-known，访问地址生成 `http://<alias>.we.localhost:<端口>`
- 添加: 好友管理页新增「查看服务」入口；主页与好友管理列表支持按 alias/display_name 搜索过滤，主页条目可在查看服务左侧跳转好友管理并自动按该 alias 筛选
- 变更: 传输策略通过 we-local SDK `profiles` 下发（`Node.SetProfiles`），好友通过 profile 引用有效策略；适配 we-local SDK 0.3.0
- 变更: 移除 well-known 及好友服务接口中的 `name` / `profile` 字段
- 修复: 源码目录运行（`go run .`）改用本目录 `./pb_data`，避免与安装版共用用户数据目录；支持 `WE_DATA_DIR` 覆盖
- 变更: 安装包构建拆分为 `make linux` / `make windows`（`make packages` 仍同时构建两者）

## [0.2.1] - 2026-12-22

- 修复: 安装版桌面端改用用户数据目录（`~/.config/we-local/pb_data`），解决 deb 安装到 `/opt` 后桌面快捷方式启动因 `pb_data` 无写权限失败的问题
- 修复: 更换高清应用图标与托盘图标（原 512 图标由 48x48 放大导致模糊）

## [0.2.0] - 2026-12-22

- 添加: 策略方案按服务访问控制（`allowed_services`，空 = 拒绝全部），协调器为好友分配唯一 loopback IP 并按入站权限拦截
- 添加: 好友按需连接（`on_demand`）与连接状态展示（`/api/welocal/friends/status`，首页与好友页状态徽标轮询刷新），会话空闲 120s 自动断开
- 添加: 连接器支持 SSH linker 地址（`ssh://user:pass@sshd.host:22/80/127.0.0.1` 反向 SSH 隧道）
- 变更: 首页精简为已启用好友列表并弹窗查看服务，完整好友管理（弹窗编辑、启停、重连断开、Whip URLs 排序）移至独立 `/friends/` 页面，设置页路由改为 `/settings/`
- 变更: 移动端导航改为左侧抽屉（汉堡按钮、遮罩、Esc、滑入滑出动画），桌面端保持左侧固定导航
- 修复: 好友离线时查看服务页面卡死（服务发现超时缩短为 3s，页面先展示加载态并在超时后提供错误与重试）

## [0.1.0] - 2026-12-21

首个版本：we-local 的桌面 / Android GUI 前端，通过 `*.we.localhost` / `*.we-net.localhost` 访问好友主页与服务、管理本机。

- 添加: 单程序内嵌 Caddy 作为唯一路由前层（Caddyfile 配置中心，支持热重载）与 PocketBase 存储（`memListener` 零端口，内置 REST API / Admin UI），集成 we-local sdk 隧道引擎
- 添加: SvelteKit 静态管理面板（`go:embed`），支持好友管理（手动添加或邀请链接 / 二维码 / 6 位确认码配对）、主页与服务配置、自定义 Caddyfile 声明、linkers 连接器管理与亮色主题
- 添加: 按 Host 路由访问本机、好友主页与服务（`we.localhost` / `we-net.localhost`），提供 `.well-known/we-local.json` 发现与主页元数据
- 添加: 桌面端 MyGo 系统托盘与隐藏设置窗口，支持启停本机服务、打开管理页、修改端口与随应用启动开关
- 添加: Android 原生入口列表与 `specialUse` 前台服务常驻，支持按 Host 访问本机服务
- 添加: `--headless` 无界面模式，无 GUI 服务器可跳过 MyGo 托盘 / 窗口与 GTK 依赖直接运行
- 添加: 安装包构建（Linux deb、Windows 安装程序）与 Android 签名 APK / AAB 拆分构建
- 添加: 单元测试与浏览器端到端测试（`relay_only` / `direct_only` / `auto` 双向服务暴露与 100MB 传输校验）
