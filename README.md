<h1 align="center">AI-Usage</h1>

<p align="center">
  <b>A 100% local-first, zero-cgo, zero-dependency native Windows desktop overlay for tracking AI subscription quotas — hand-crafted in pure Go Win32 with Frosted & Liquid Glass UI.</b><br/>
  <sub>一款 100% 本地优先、纯 Go 零外部依赖构建的 Windows 原生 AI 用量桌面悬浮速览工具（支持系统 Acrylic 磨砂玻璃与液态玻璃双质感）。</sub>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.23%2B%20Pure%20Win32%20(No%20CGO)-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Pure Go Win32" />
  <img src="https://img.shields.io/badge/Tests-40%2B%20Go%20Unit%20Test%20Suites-10B981?style=for-the-badge" alt="40+ Unit Tests" />
  <img src="https://img.shields.io/badge/UI-Frosted%20%26%20Liquid%20Glass-38BDF8?style=for-the-badge" alt="Frosted & Liquid Glass" />
  <img src="https://img.shields.io/badge/Platform-Windows%2010%2F11%20x64-0078D6?style=for-the-badge&logo=windows&logoColor=white" alt="Windows 10/11" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-F59E0B?style=for-the-badge" alt="MIT License" /></a>
</p>

<p align="center">
  <a href="#-english">English</a> •
  <a href="#-中文说明">中文说明</a> •
  <a href="#-build--test-from-source">Build & Test</a>
</p>

---

## 📸 Preview

| Frosted Glass Hover Panel (Mist Blue) | Pure Black Settings Window (DPI-Aware) |
| :---: | :---: |
| <img src="docs/screenshots/preview_frosted_panel.png" alt="Frosted Glass Hover Panel" height="360" /> | <img src="docs/screenshots/preview_settings_dark.png" alt="Pure Black Settings Window" height="360" /> |

<p align="center">
  <img src="docs/screenshots/preview_frosted_vs_liquid.png" alt="Frosted Glass vs Liquid Glass Comparison" width="96%" />
  <br/>
  <sub><i>Left: Matte Frosted Glass (Default) · Right: Specular Liquid Glass (Right-click to toggle)</i></sub>
</p>

---

## 🌍 English

### Why AI-Usage?
Heavy AI builders juggle multiple subscriptions (Antigravity, Codex/ChatGPT, Gemini, Grok, Muse, Cue, etc.) with different billing reset dates and quota caps. **AI-Usage** is a featherweight (~4 MB), **100% pure-Go, zero-WebView, zero-cgo, zero-network** native Windows desktop overlay that keeps every quota and countdown visible at a glance without touching your accounts or scraping credentials.

### ✨ Highlights & Systems Craftsmanship
- **Dual Hand-Drawn Glass Engine (`softgfx.go` · `frosted_glass.go` · `liquid_effect.go` · `os_glass_windows.go`)**:
  - **Frosted Glass (Default)**: Clean matte frosted surface with tiled fine grain, crisp 1 px specular edge highlights, and soft ambient shadows.
  - **Liquid Glass (Right-click to switch)**: Glossy specular refraction edges and custom-drawn glass capsules.
  - **Native DWM Backdrop Blur**: Uses Windows 11 22H2+ System Acrylic backdrop (falling back cleanly to Win10 Acrylic / self-drawn opaque glass when unavailable) — zero desktop screenshots, zero capture hacks, smooth 60 FPS dragging even at 150%–250% DPI scaling (`ghost_guard.go`, `drag_composite.go`).
- **5 Instant-Switch Themes**: Ceramic White (`#F3EADF`), Pure Black (`#000000` with magenta-amber accents), Mist Blue, Warm Sand, and Dusk Violet — live-updating dock, hover panel, compact strip, and native Win32 input fields without restart.
- **Two Compact Views + Auto Urgency Sorting**:
  - Switch between **Floating Dock + Hover Panel** and **Always-On Compact Vertical Strip** (`compact_render.go`).
  - Always sorts subscriptions by **remaining days ascending** (amber warning dot when ≤ 3 days).
  - Toggle between **Used %** and **Remaining %**; progress bars automatically use a 4-tier remaining-quota color ramp (Blue ≥ 80%, Green ≥ 50%, Yellow ≥ 20%, Red < 20%).
- **Borderless Live-Reflow Settings Window**: Custom soft-3D title bar, smooth edge/corner resizing with real font reflow (zero `StretchBlt` stretching), automatic single-column responsive layout (`< 600` logical px), and mouse-wheel scrolling.
- **Rock-Solid Local Persistence & Diagnostics**:
  - Atomic writes (`tmp` → rename) to `%APPDATA%\AIQuotaFloat\usage.json`.
  - Rotating runtime & crash logs at `%APPDATA%\AIQuotaFloat\logs\` (`crash_windows.go`, `diagnostics.go`) — never logs balances, accounts, or screen content.
  - Verified by **40+ automated Go unit & layout test suites**.

### 🚀 Build & Test from Source

**Prerequisites**: [Go 1.23+](https://go.dev/dl/) (pure Go standard library only — zero external dependencies, zero C compiler needed!).

```bash
# 1. Clone the repository
git clone https://github.com/lrz199911-coder/AI-Usage.git
cd AI-Usage

# 2. Run all 40+ unit & visual layout tests
go test ./...

# 3. Build standalone Windows x64 GUI executable (auto-embeds icon via rsrc_windows_amd64.syso)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w -H windowsgui" -o AI-Usage.exe .
```

Or double-click `build_windows.bat` on Windows. Launch modes via CLI flags or `scripts/`:
- `--safe` — Crisp mode with native Windows DWM Acrylic backdrop (default)
- `--frosted` — Frosted glass mode
- `--live` — Ambient reactive glass mode

---

## 🇨🇳 中文说明

**AI-Usage（AI 用量速览）** 是一款 100% 本地优先、不联网、不抓取账号的 Windows 原生桌面 AI 用量悬浮工具。采用 **纯 Go + 原生 Win32 API（无 cgo、无第三方依赖、无 WebView/Electron 内核）** 实现，包含 100+ 源码与测试文件，编译后体积仅约 4 MB，在 100%–250% 高分屏下依然顺滑跟手。

### 核心特性
- **双玻璃自绘引擎（磨砂玻璃 / 液态玻璃）**：默认采用温润克制的磨砂玻璃，右键一键切换苹果风「液态玻璃」；结合 Windows 10/11 原生 DWM Acrylic 系统背景模糊（自动兼容回退，不截屏、拖动无残影）。
- **五种即时切换主题**：陶瓷白、纯黑、雾蓝、暖沙、暮紫，悬浮小框、悬停面板、简洁竖栏与原生输入框实时同步换色。
- **悬浮小框 + 简洁竖栏双布局**：支持「已用 / 剩余」百分比切换、四档余量色条（蓝 ≥ 80% / 绿 ≥ 50% / 黄 ≥ 20% / 红 < 20%），速览始终按剩余天数升序排列（≤ 3 天琥珀色提醒）。
- **无边框自由缩放设置窗**：16 ms 实时真字体重排（绝不拉伸模糊），支持高分屏自适应滚动与窄窗单列排布。
- **安全本地存档与日志诊断**：数据原子写入 `%APPDATA%\AIQuotaFloat\usage.json`，内置自动轮换运行/崩溃日志（`%APPDATA%\AIQuotaFloat\logs\`），附带 40+ 项 Go 自动化单元测试。

### 作者 / Author
Built by **Pengduo Li (Ethan)** — PhD Candidate @ HIT Shenzhen · **μ² Studio** (*Solid in Science. Fluid in Design.*).

Released under the [MIT License](LICENSE).
