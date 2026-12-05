# AI Usage

Formerly **Bot-AI**. A local Windows desktop overlay for viewing and editing each model's quota, balance, and reset time. It does not connect to the network or scrape accounts. All data stays on this computer.

## Features

- **Three layouts**: floating badge, hover panel, and compact sidebar, switched in Settings. When you drag the window to the right edge of the screen, the panel opens on the left. Right-click the badge or sidebar to open Settings or quit.
- **Three display modes**: stable/clear (the default when you double-click `AI用量.exe`), frosted glass, and environment-responsive glass. The zip also includes three Chinese-named launcher scripts, one for each mode.
- **Five themes**, applied immediately without a restart: Ceramic White, Pure Black, Mist Blue, Warm Sand, and Dusk Purple. A theme covers the settings window, floating badge, hover panel, and compact sidebar.
- **Usage display** can switch between "used" and "remaining", and the change applies at once to the settings list, hover panel, and compact sidebar. Balances shown in currency mode are not affected.
- **Overview sorted by days remaining**: the hover panel and compact sidebar always list items from fewest days remaining to most (already reset or 0 days first). Items with no reset date are last. This order is independent of the custom order in the settings list.
- **My models**: add, delete, and edit models, and reorder the settings list with move up / move down / move to top / move to bottom. Editable fields include name, usage type (percentage or currency), used or remaining quota, balance, next reset time, and refresh cycle (none / daily / weekly / monthly).
- **Settings window** uses a custom title bar (no system title bar). You can drag the borders and corners to resize; the layout reflows with the window size.
- **Close to tray** (off by default). The tray tooltip is "AI 用量速览".
- **Compatible with earlier versions**: the window class is still `AIQuotaDock`, so you can keep an existing model list and replace a running Bot-AI / Bot-AI-10 instance. Settings are stored in `%APPDATA%\AIQuotaFloat\usage.json`.
- A fresh install starts with default items for ChatGPT, Gemini, Grok Bot, Muse, and Cue.

Screenshots in this repository use demo model names, usage figures, and dates.

## Screenshots

Hover panel (Ceramic White, stable/clear):

![Hover panel](docs/screenshots/hover-panel.png)

Hover panel (frosted glass):

![Frosted hover panel](docs/screenshots/hover-panel-frosted.png)

Compact sidebar (Ceramic White):

![Compact sidebar](docs/screenshots/compact-sidebar.png)

Compact sidebar (Pure Black):

![Pure Black compact sidebar](docs/screenshots/compact-sidebar-dark.png)

Settings (Ceramic White):

![Settings](docs/screenshots/settings.png)

Settings (Pure Black):

![Pure Black settings](docs/screenshots/settings-dark.png)

## Requirements

- 64-bit Windows desktop (this release is amd64)
- Unzip and run; no installer

## Download and setup

Download `AI-Usage-win-x64.zip` from this repository's [Releases](../../releases/latest) page.

1. Unzip the archive and open the `AI用量` folder.
2. Double-click `AI用量.exe` to start (this enters stable/clear mode by default); or use `稳定清晰模式启动.bat`, `毛玻璃模式启动.bat`, or `环境响应玻璃模式启动.bat` in the same folder to pick a display mode.
3. Starting the app again takes over the already running window of the same name; it will not open a second instance.
4. If the settings window fails to open, check `%APPDATA%\AIQuotaFloat\logs\ai-usage.log`.

No separate product version number is published in the current package.

## Source

This project is closed source. The repository provides a product description, screenshots, and release notes only; it does **not** include program source.

## License / 版权

Copyright © 2026 lrz199911-coder. All rights reserved. 版权所有，保留所有权利。

Free for personal, non-commercial evaluation only. Redistribution, modification, reverse engineering and commercial use are prohibited without written permission. See [LICENSE](LICENSE).
