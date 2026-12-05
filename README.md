# AI用量（AI Usage）

曾用名 Bot-AI。本地桌面「AI 用量速览」：用来查看和编辑各模型的额度、余额与重置时间。不联网、不抓取账号，数据只保存在本机。

## 功能

- **悬浮小框、悬停面板、简洁竖栏**三种界面布局，可在设置里切换。把窗口拖到屏幕右侧时，面板会在左侧展开。右键小框或竖栏可打开设置或退出。
- **三种显示模式**：稳定清晰（双击 `AI用量.exe` 的默认模式）、毛玻璃、环境响应。压缩包内附带三个中文启动脚本，可分别进入对应模式。
- **五种主题色**，设置后即时生效、无需重启：陶瓷白、纯黑、雾蓝、暖沙、暮紫。主题会同时作用于设置窗口、悬浮小框、悬停面板和简洁竖栏。
- **用量显示**可在「已用」和「剩余」之间切换，立即作用于设置列表、悬停面板和简洁竖栏。金额模式下的余额不受影响。
- **用量速览按剩余天数排序**：悬停面板、简洁竖栏始终按剩余天数从少到多排列（已到期或 0 天的在最前）；没有设置重置日期的项目排在最后。该顺序与设置列表里的自定义顺序相互独立。
- **我的模型**：可新增、删除、编辑模型，并用上移 / 下移 / 置顶 / 置底调整设置列表中的顺序。编辑项包括名称、用量类型（百分比或金额）、已用 / 剩余额度、余额、下次重置时间和恢复周期（不自动 / 每天 / 每周 / 每月）。
- **设置窗口**使用自定义标题栏（无系统标题栏），可用鼠标拖动边框和四角调整大小；内容按窗口尺寸重新排版。
- **关闭时最小化到托盘**（默认关闭）。托盘提示为「AI 用量速览」。
- **兼容旧版**：窗口类名仍为 `AIQuotaDock`，可以沿用已有的模型列表，也可以替换正在运行的旧版 Bot-AI / Bot-AI-10 实例。配置写在 `%APPDATA%\AIQuotaFloat\usage.json`。
- 全新安装时的默认项目为 ChatGPT、Gemini、Grok Bot、Muse、Cue。

界面截图中的模型名称、用量和日期为演示数据。

## 界面预览

悬停面板（陶瓷白，稳定清晰）：

![悬停面板](docs/screenshots/hover-panel.png)

悬停面板（毛玻璃）：

![毛玻璃悬停面板](docs/screenshots/hover-panel-frosted.png)

简洁竖栏（陶瓷白）：

![简洁竖栏](docs/screenshots/compact-sidebar.png)

简洁竖栏（纯黑）：

![纯黑简洁竖栏](docs/screenshots/compact-sidebar-dark.png)

设置窗口（陶瓷白）：

![设置](docs/screenshots/settings.png)

设置窗口（纯黑）：

![纯黑设置](docs/screenshots/settings-dark.png)

## 系统要求

- Windows 64 位桌面系统（本发布包为 amd64）
- 解压后即可运行，无需安装

## 下载与安装

请到本仓库的 [Releases](../../releases/latest) 页面下载 `AI-Usage-win-x64.zip`。

1. 解压压缩包，进入 `AI用量` 文件夹。
2. 双击 `AI用量.exe` 启动（默认进入「稳定清晰」模式）；或使用文件夹中的「稳定清晰模式启动.bat」「毛玻璃模式启动.bat」「环境响应玻璃模式启动.bat」指定显示模式。
3. 再次启动会接管正在运行的同名窗口，不会同时打开两个实例。
4. 若设置窗口打开失败，可查看 `%APPDATA%\AIQuotaFloat\logs\ai-usage.log`。

## 源码说明

本软件为闭源项目。本仓库只提供产品介绍、界面截图和发布说明，**不包含源代码**。

---

## English

**AI用量 (AI Usage)**, formerly Bot-AI, is a local Windows desktop overlay for tracking AI model quotas, balances, and reset times. It does not connect to the network or scrape accounts. All data stays in `%APPDATA%\AIQuotaFloat\usage.json`.

- Download `AI-Usage-win-x64.zip` from [Releases](../../releases/latest). Unzip and run `AI用量.exe` (amd64). No installer. No separate product version number is published in the current package.
- Three layouts: floating badge, hover panel, and compact sidebar. Three display modes: stable/clear (the default when you double-click the exe), frosted glass, and environment-responsive glass.
- Five themes (Ceramic White, Pure Black, Mist Blue, Warm Sand, Dusk Purple), used/remaining usage toggle, sort-by-days-remaining on the overview, a resizable settings window, and optional close-to-tray.
- Compatible with existing Bot-AI / Bot-AI-10 data via the same `AIQuotaDock` window class.
- This repository is closed source: it ships documentation and screenshots only, not the program source.
