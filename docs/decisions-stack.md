# 技术选型：Q2MFetch 桌面应用

日期：2027-01-01　状态：已确认

## 结论

**Wails v3（Go 1.26+）+ Vue 3 / TypeScript / Tailwind**，外部依赖 `yt-dlp` 与 `ffmpeg`，本地 `SQLite`（`modernc.org/sqlite`，纯 Go）+ JSON 配置。

选它的理由：本机已有 Go 1.27.5 + Node 22 + yt-dlp + ffmpeg，仓库 `go.mod` 也已建好；项目 90% 的工作是「管子进程 + 管文件 + 管界面」，Go 与 Web 前端正好覆盖；Go 写音频标签库偏弱，标签统一交给 ffmpeg 完成。

备选：Tauri 2 + Rust（`lofty` 标签库更强，但要装 Rust 工具链，收益不抵成本）、Electron + Node（最省事但 100MB+ 体积）。

## 已确认的产品约束

| 项 | 决定 |
|---|---|
| 平台 | Windows 优先，同时要 macOS / Linux |
| 产物格式 | 默认音频格式可在 mp3 / flac 等之间选；用户可改；另可选视频 |
| 登录态 | 需要 B 站 cookie（`--cookies-from-browser` 或 cookies.txt） |
| 批量来源 | 支持合集 / 收藏夹 / 分 P / UP 主空间等 URL 批量枚举 |
| 下载模式 | 仅音频（默认）与视频两种，均可选 |

## 由约束推导出的实现要点

### 三平台
- 路径一律走 `os.UserConfigDir` / `os.UserCacheDir`，不硬编码 `%APPDATA%`。
- 工具定位按平台区分：Windows `yt-dlp.exe`，macOS `yt-dlp_macos`，Linux `yt-dlp_linux`；ffmpeg 同理。
- Wails 不能交叉编译三端；先在本机把 Windows 跑通，macOS/Linux 交给 GitHub Actions 三平台矩阵构建。
- Linux 依赖 GTK4 + WebKitGTK 6.0（Wails v3 默认），打包说明里写清。

### 格式与下载模式
- 设置项「默认模式」：仅音频 / 视频；「默认音频格式」：mp3 / flac / m4a / opus / wav；有损格式带码率档位。
- 仅音频：`yt-dlp -x --audio-format <fmt>`；flac 为无损容器，源是 AAC 时转 flac 不会变无损，只是重新封装。
- 视频：`-f "bv*+ba/b"`，合并封装交给 ffmpeg。
- 下载完成后统一由 ffmpeg 写标签：`-c copy -metadata ...`，封面 `-map 1 -disposition:v attached_pic`。

### Cookie
- 设置里二选一：浏览器名（传给 `--cookies-from-browser`）或 cookies.txt 路径；只存引用，不复制内容。
- 没有 cookie 时 1080p 以上拿不到，需明确提示。

### 批量链接（合集 / 收藏夹等）
- 直接用 yt-dlp 自带的提取器枚举，不自己调 B 站 API：
  - `BilibiliFavoritesList` 收藏夹
  - `BilibiliCollectionList` 合集
  - `BilibiliSeriesList` UP 主系列
  - `BilibiliPlaylist` 分 P
  - `BilibiliSpaceVideo` / `BilibiliSpaceAudio` UP 主投稿
- 枚举命令：`yt-dlp --flat-playlist -J <url>`，只拿条目列表不下载；取每个条目的 `id`（BV 号）与标题，再统一规范化成 `https://www.bilibili.com/video/BV.../` 入队。
- 单个 BV / av / b23.tv 链接走自写正则解析与规范化；收藏夹、合集等复杂 URL 交给上面的 flat-playlist 路径，两条路最后都汇成「标准链接列表」。

### 规则与批量管理（上一轮结论保留）
- 规则是结构化槽位（字段 + 锚点/分隔符），运行时编译为正则；用户手写正则走 `dlclark/regexp2`（Go 标准库不支持环视）。
- 残留分档：所有规则都不命中时，用 uploader 当 artist、清洗后的标题当 title，并标记「未匹配」。
- 重命名先出「旧名 → 新名」预览，重名自动加后缀，过滤非法字符。
- 媒体库（原「工作区」）只存索引，移动用 `os.Rename`，跨盘退化 copy+remove。

## 多语言（i18n）

- 前端用自带的轻量词典（`frontend/src/lib/i18n.ts`）：`locales/zh-CN.ts` 是语言源，新增文案先写这里；其它语言文件（如 `locales/en-US.ts`）用 `Record<keyof typeof zhCN, string>` 约束，缺 key 时 `vue-tsc` 直接报错。
- 界面文案统一通过 `t('key', { n: 1 })` 读取；当前语言由 `localStorage['q2m.locale']` 决定，可选 `system`（跟随系统）或具体语言，设置页「语言」栏目切换后即时生效。
- 新增语言只需新建 `locales/<locale>.ts`、在 `dicts` 与 `localeList` 里登记，再补上 `settings.language.mode.<locale>` 文案。
- 后端（Go）返回的错误信息目前仍是中文，后续如要本地化，需要改为错误码 + 前端映射（或由前端传入当前语言）。
