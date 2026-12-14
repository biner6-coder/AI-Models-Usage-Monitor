<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="assets/logo.png">
  <img alt="AI Models Usage Monitor Logo" src="assets/logo.png" width="112">
</picture>

# AI Models Usage Monitor
### AI 模型用量监控

**Monitor AI coding tools usage limits, weekly quotas, and rolling five-hour limits directly from your Windows taskbar.**

> Built with the assistance of **Google Antigravity**.

[English](README.md) · [简体中文](README.zh-CN.md) · [Product Requirements (PRD)](PRD.md)

[![Version](https://img.shields.io/badge/version-v0.2-16b979.svg)](https://github.com/biner6-coder/AI-Models-Usage-Monitor/releases)
[![Platform](https://img.shields.io/badge/platform-Windows%2010%20%7C%2011%20(x64)-0078D4.svg)](#)
[![Roadmap](https://img.shields.io/badge/roadmap-macOS%20arm64%20%7C%20MS%20Store-64748b.svg)](#roadmap)
[![Dependencies](https://img.shields.io/badge/dependencies-zero-brightgreen.svg)](#architecture--zero-dependency-design)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

</div>

---

## Overview

Developers working with AI coding assistants frequently manage **rolling 5-hour rate windows** alongside **weekly usage quotas**. Checking remaining allowances usually requires switching to browser dashboards or opening multi-level IDE settings panels.

**AI Models Usage Monitor** embeds a clean, ultra-lightweight usage monitor directly into your **Windows 10 / Windows 11 taskbar**, displaying your live **Weekly** quota, **5 Hours** rolling limit, and exact **refresh countdown** at a glance.

```text
Weekly    68%
5 Hours   82%
```
> Hover or enable countdown display: `it will fully refresh in 6 days, 2 hours.`

---

## Key Features

- **ChatGPT Codex & Gemini Antigravity Monitoring**
  - First-class monitoring for **ChatGPT Codex** and **Gemini Antigravity** (`Antigravity`, `Antigravity-Pro`, `Antigravity-Flash`, `Codex`, `Codex-o4`).
  - Automatically syncs live model-group quotas and exact reset timestamps via the official Google Antigravity CLI (`agy usage --json`) and local OpenAI Codex session logs (`~/.codex/sessions`), or tracks minute-accurate calibrated timers with a customizable **auto-fetch interval**.
- **Flexible Model Selection, Ordering & Custom Naming (No Carousel)**
  - Choose any single model or multiple models and reorder them freely (`↑ Move Up` / `↓ Move Down`).
  - Multiple models render **fixed side-by-side from left to right** (no rotating carousel).
  - Customize the taskbar display name of **every model** directly in Settings; single or multi-model names render cleanly **merged and vertically centered** beside the metrics.
- **Crisp Typography & Built-in Taskbar Style Presets**
  - Clean, non-bold high-contrast taskbar rendering with customizable **Font Family**, **Font Size**, and **5 built-in style presets** (*Classic Clean*, *Modern Large HD*, *Crisp Monospace*, *Developer Code*, *Compact Minimal*).
  - Independently toggle **`Weekly`**, **`5 Hours`**, and **`Refresh Remaining Time`**, and fine-tune horizontal offset and model spacing.
- **Historical Usage Statistics**
  - Persists local quota deltas and usage snapshots in `%LOCALAPPDATA%\AIModelsUsageMonitor`.
  - Inspect usage by **specific date (24-hour hourly breakdown)**, **Last 24 Hours**, **Last 7 Days**, or **Last 30 Days**, filter by AI model, and export reports to **CSV**.
- **Resizable Fluent Settings, Dark/Light Themes & Online Update Check**
  - Freely resizable Settings window adapting automatically to **Windows 11 Dark & Light Themes**.
  - Built-in version details, GitHub project shortcut, and one-click **Check for Updates**.
- **5-Language Dropdown Support (Default: English)**
  - Compact dropdown language selector in both the Setup Installer and Settings (**English**, **简体中文**, **繁體中文**, **日本語**, **한국어**), with **English** set as the default language.
- **Ultra-Lightweight & Zero Extra Dependencies**
  - Written in pure Go + native Win32 / GDI+ / DWM APIs (`0` third-party packages in `go.mod`).
  - Standalone `~3.6 MB` native executable requiring **zero external runtimes**.

---

## Installation

### Option 1: Windows Setup Installer (`AI Models Usage Monitor_v0.2-windows-x64.exe`)
1. Download and run **`AI Models Usage Monitor_v0.2-windows-x64.exe`** from [GitHub Releases](https://github.com/biner6-coder/AI-Models-Usage-Monitor/releases).
2. Select your preferred language from the dropdown (**English** by default).
3. Choose your installation folder and toggle **Desktop shortcut**, **Start Menu shortcut**, and **Launch automatically at Windows startup**.
4. Uninstall anytime via **Windows Control Panel → Programs and Features** (or **Windows 11 Settings → Installed Apps**).

### Option 2: Build from Source

Requires only **Go 1.22+** on Windows (zero CGo or third-party dependencies required):

```powershell
git clone https://github.com/biner6-coder/AI-Models-Usage-Monitor.git
cd AI-Models-Usage-Monitor

go run ./tools/build
```

Build outputs:
- `build/AIModelsUsageMonitor.exe` — Main lightweight taskbar application
- `build/unins000.exe` — Standard Windows uninstaller
- `AI Models Usage Monitor_v0.2-windows-x64.exe` — Multi-language Windows x64 Setup Installer

---

## Architecture & Zero-Dependency Design

```text
AI-Models-Usage-Monitor/
├── assets/               # Transparent ring-AI PNGs & multi-size dark/light ICOs
├── cmd/
│   ├── app/              # Main app entrypoints (Windows Win32 & darwin/arm64 foundation)
│   ├── installer/        # Windows x64 GUI Setup Wizard (v0.2)
│   └── uninstaller/      # Control Panel compliant uninstaller
├── internal/
│   ├── core/             # OS-agnostic engine: agy/codex providers, updater, history, config, i18n
│   └── winui/            # Zero-dependency Win32 + GDI+ + DWM layered taskbar & resizable UI
└── tools/
    ├── genassets/        # Pure-Go alpha cutout, ICO encoder & AMD64 COFF .syso builder
    └── build/            # One-command release packaging pipeline
```

---

## Roadmap

- [x] **`v0.1` — Initial Windows 10 / 11 Release**
- [x] **`v0.2` — Typography Presets, Custom Model Naming, Live `agy` Sync & UX Overhaul (Windows x64)**
- [ ] **`v0.3` — macOS arm64 (Apple Silicon) Menu Bar Release**
- [ ] **`v0.4` — Microsoft Store Official Listing**

---

## License

Released under the [MIT License](LICENSE).

---

## Reference Project

- https://github.com/zhongyang219/trafficmonitor
