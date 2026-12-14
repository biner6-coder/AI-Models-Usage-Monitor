<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="assets/logo.png">
  <img alt="AI Models Usage Monitor Logo" src="assets/logo.png" width="112">
</picture>

# AI Models Usage Monitor
### AI 模型用量监控

**Monitor AI coding tools usage limits, weekly quotas, and rolling five-hour limits directly from your Windows taskbar.**

[English](README.md) · [简体中文](README.zh-CN.md) · [Product Requirements (PRD)](PRD.md)

[![Version](https://img.shields.io/badge/version-v0.1-16b979.svg)](#)
[![Platform](https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-0078D4.svg)](#)
[![Roadmap](https://img.shields.io/badge/roadmap-macOS%20arm64%20%7C%20MS%20Store-64748b.svg)](#roadmap)
[![Dependencies](https://img.shields.io/badge/dependencies-zero-brightgreen.svg)](#architecture--zero-dependency-design)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

</div>

---

## Overview

Developers working with AI coding assistants frequently hit **rolling 5-hour rate windows** and **weekly usage quotas**. Checking remaining limits usually requires opening browser dashboards or digging through deep IDE menus.

 Inspired by [TrafficMonitor](https://github.com/zhongyang219/trafficmonitor), **AI Models Usage Monitor** embeds a crisp, ultra-lightweight usage monitor directly into your **Windows 10 / Windows 11 taskbar**, displaying your live **Weekly** quota, **5 Hours** rolling limit, and exact **refresh countdown** at a glance—while coexisting seamlessly right beside TrafficMonitor.

```text
Weekly    68%
5 Hours   82%
```
> Hover or enable countdown display: `it will fully refresh in 6 days, 2 hours.`

---

## Key Features

- **Focused AI Coding Quota Monitoring**
  - First-class support for **ChatGPT Codex** and **Gemini Antigravity** (including sub-model quota tracking).
  - Auto-discovers local session rate-limit logs (`~/.codex/sessions`) or tracks calibrated quotas with live rolling reset timers.
- **Granular Taskbar Customization (No Carousel)**
  - Choose any single model or multiple models from **ChatGPT Codex** and **Gemini Antigravity**.
  - Reorder selected models freely (`↑ Move Up` / `↓ Move Down`); multiple models render **fixed side-by-side from left to right** (never rotating/carousel).
  - Independently toggle **`Weekly`**, **`5 Hours`**, and **`Refresh Remaining Time`** on the taskbar.
- **Seamless Coexistence with TrafficMonitor**
  - Automatically detects a running `TrafficMonitor` taskbar window (`RECT`) and docks cleanly to its left with configurable spacing—zero overlap, matching baseline typography.
- **Historical Usage Statistics**
  - Automatically logs local quota deltas and usage snapshots in `%LOCALAPPDATA%\AIModelsUsageMonitor`.
  - Inspect usage by **specific date (24-hour hourly breakdown)**, **Last 24 Hours**, **Last 7 Days**, or **Last 30 Days**, filter by AI model, and export reports to **CSV**.
- **Windows 11 Dark & Light Theme Adaptation**
  - Dynamically adapts taskbar text & transparent tray icons to `SystemUsesLightTheme`, and styles the Flyout card, Settings, and History windows to match Windows 11 Dark & Light modes (`AppsUseLightTheme` or manual override).
- **5-Language Internationalization (i18n)**
  - Full localization in **English**, **简体中文**, **繁體中文**, **日本語**, and **한국어**—both inside the application Settings and right inside the Setup Installer wizard.
- **Ultra-Lightweight & Zero Extra Dependencies**
  - Written in pure Go + native Win32 / GDI+ / DWM APIs (`0` third-party packages in `go.mod`).
  - Standalone `~3.5 MB` native executable requiring **zero external runtimes** (no .NET runtime, no WebView2/Electron, no Python/Node).

---

## Installation

### Option 1: Windows Setup Installer (`AI Models Usage Monitor_v0.1.exe`)
1. Run **`AI Models Usage Monitor_v0.1.exe`**.
2. Choose your preferred language (**简体中文 / 繁體中文 / English / 日本語 / 한국어**).
3. Select your destination folder and choose whether to create **Desktop** and **Start Menu** quick-launch shortcuts.
4. Uninstall anytime via **Windows Control Panel → Programs and Features** (or **Windows 11 Settings → Installed Apps**).
5. Supports silent installation (`"AI Models Usage Monitor_v0.1.exe" /S`) for automated deployment and Microsoft Store compatibility.

### Option 2: Build from Source

Requires only **Go 1.22+** on Windows (zero CGo or third-party dependencies required):

```powershell
# Clone repository
git clone https://github.com/biner6-coder/AI-Models-Usage-Monitor.git
cd AI-Models-Usage-Monitor

# Build transparent icons, PE resources, main app, uninstaller, and v0.1 Setup EXE
go run ./tools/build
```

Build outputs:
- `build/AIModelsUsageMonitor.exe` — Main lightweight taskbar application (`~3.57 MB`)
- `build/unins000.exe` — Standard Windows uninstaller
- `AI Models Usage Monitor_v0.1.exe` — Multi-language Windows GUI Setup Installer (`~6.38 MB`)

---

## Architecture & Zero-Dependency Design

To support the upcoming **macOS arm64** Menu Bar release while keeping the Windows client native and tiny, the project is cleanly separated into two layers:

```text
AI-Models-Usage-Monitor/
├── assets/               # Transparent ring-AI PNGs & multi-size dark/light ICOs
├── cmd/
│   ├── app/              # Main app entrypoints (Windows Win32 & darwin/arm64 foundation)
│   ├── installer/        # 5-language Windows GUI Setup Wizard (v0.1)
│   └── uninstaller/      # Control Panel compliant uninstaller
├── internal/
│   ├── core/             # 100% OS-agnostic engine: providers, history stats, config, 5-lang i18n
│   └── winui/            # Zero-dependency Win32 + GDI+ + DWM layered taskbar & Fluent UI
└── tools/
    ├── genassets/        # Pure-Go alpha cutout, ICO encoder & AMD64 COFF .syso builder
    └── build/            # One-command full release packaging pipeline
```

- **Microsoft Store Ready**: Application binaries stay read-only in the install directory while all user configuration (`config.json`) and usage history (`history.jsonl`) are isolated under `%LOCALAPPDATA%\AIModelsUsageMonitor`.

---

## Roadmap

- [x] **`v0.1` — Windows 10 / 11 Initial Release**
  - Transparent brand icon & Dark/Light Windows 11 theme adaptation
  - Taskbar embedded `Weekly` / `5 Hours` monitor + refresh countdown + TrafficMonitor coexistence
  - ChatGPT Codex & Gemini Antigravity monitoring with model selection & custom side-by-side ordering
  - Local Historical Usage Statistics (by date & time slot + CSV export)
  - 5-language support (Simplified Chinese, Traditional Chinese, English, Japanese, Korean) in both App & Installer (`AI Models Usage Monitor_v0.1.exe`)
- [ ] **`v0.2` — macOS arm64 (Apple Silicon) Release**
  - Native macOS top Menu Bar (`NSStatusItem`) UI powered by the shared `internal/core` engine
- [ ] **`v0.3` — Microsoft Store Official Listing**
  - Code signing and official publication to the Microsoft Store on Windows

---

## License

Released under the [MIT License](LICENSE).
