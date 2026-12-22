# Changelog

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
