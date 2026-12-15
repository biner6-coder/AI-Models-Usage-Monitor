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

[![Version](https://img.shields.io/badge/version-v0.3-16b979.svg)](https://github.com/biner6-coder/AI-Models-Usage-Monitor/releases)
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
  Weekly   41% (5d 23h)
 5 Hours    6% (2h 50m)
```
> Hover or enable countdown display: `it will fully refresh in 5 days, 23 hours.`

---

## Key Features

- **ChatGPT Codex & Gemini Antigravity Monitoring**
  - First-class monitoring for **ChatGPT Codex** and **Gemini Antigravity** (`Codex`, `Antigravity`, `Codex-o4`, `Antigravity-Pro`, `Antigravity-Flash`).
  - Automatically syncs live model-group quotas and exact reset timestamps via the official Google Antigravity CLI (`agy usage --json`) and local OpenAI Codex session logs (`~/.codex/sessions`), or tracks minute-accurate calibrated timers with a customizable **auto-fetch interval**.
- **Precision Taskbar Typography, Alignment & Style Presets**
  - Right-aligned `Weekly` / `5 Hours` labels (`y` and `s` flush right), vertically-aligned `%` signs, and symmetric vertical midline centering with adjustable **line spacing gap (`px`)**.
  - Clean, non-bold high-contrast taskbar rendering with customizable **Font Family**, **Font Size**, **5 built-in style presets**, horizontal offset, and multi-model side-by-side spacing (no rotating carousel).
  - Adaptive dark/light high-contrast transparent `AI` ring icon across both the system tray and taskbar windows.
- **First-Launch Quick Setup Wizard & External `config.yaml`**
  - Friendly 3-step onboarding wizard on first launch guiding model selection, data source / calibration, and refresh interval.
  - All preferences are persisted cleanly in an external human-readable **`config.yaml`** file (right alongside the app or in `%LOCALAPPDATA%\AIModelsUsageMonitor`), never locked inside the executable.
- **Historical Usage Statistics**
  - Persists local quota deltas and usage snapshots; query by **specific date (24-hour hourly breakdown)**, **Last 24 Hours**, **Last 7 Days**, or **Last 30 Days**, filter by AI model, and export to **CSV**.
- **Resizable Fluent Settings, Dark/Light Themes & Online Update Check**
  - Smooth, zero-lag asynchronous Settings & History windows that resize freely by dragging edges/corners and adapt automatically to **Windows 11 Dark & Light Themes**.
  - Compact **dropdown language selector** (5 languages: **English** default, **简体中文**, **繁體中文**, **日本語**, **한국어**), GitHub link, and one-click **Check for Updates**.
- **Ultra-Lightweight & Zero Extra Dependencies**
  - Written in pure Go + native Win32 / GDI+ / DWM APIs (`0` third-party packages in `go.mod`), requiring **zero external runtimes**.

---

## Installation

### Option 1: Windows Setup Installer (`AI Models Usage Monitor_v0.3-windows-x64.exe`)
1. Download and run **`AI Models Usage Monitor_v0.3-windows-x64.exe`** from [GitHub Releases](https://github.com/biner6-coder/AI-Models-Usage-Monitor/releases).
2. The installer automatically detects your **previous installation folder** on upgrades, lets you pick a language from the dropdown (**English** by default), and offers **Desktop shortcut**, **Start Menu shortcut**, and **Launch at Windows startup**.
3. Uninstall anytime via **Windows Control Panel → Programs and Features** (or **Windows 11 Settings → Installed Apps**).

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
- `AI Models Usage Monitor_v0.3-windows-x64.exe` — Multi-language Windows x64 Setup Installer

---

## Architecture & Zero-Dependency Design

```text
AI-Models-Usage-Monitor/
├── assets/               # Transparent ring-AI PNGs & dark/light/universal ICOs
├── cmd/
│   ├── app/              # Main app entrypoints (Windows Win32 & darwin/arm64 foundation)
│   ├── installer/        # Windows x64 GUI Setup Wizard (v0.3, detects previous install dir)
│   └── uninstaller/      # Control Panel compliant uninstaller
├── internal/
│   ├── core/             # OS-agnostic engine: config.yaml codec, agy/codex providers, async monitor, updater, history, i18n
│   └── winui/            # Zero-dependency Win32 + GDI+ + DWM layered taskbar, resizable UI & onboarding wizard
└── tools/
    ├── genassets/        # Pure-Go alpha cutout, ICO encoder & AMD64 COFF .syso builder
    └── build/            # One-command release packaging pipeline
```

---

## Roadmap

- [x] **`v0.1` — Initial Windows 10 / 11 Release**
- [x] **`v0.2` — Typography Presets, Live `agy` Sync & Resizable Settings**
- [x] **`v0.3` — External `config.yaml`, Onboarding Wizard, Right-Aligned Midline Typography & Stability Overhaul**
- [ ] **`v0.4` — macOS arm64 (Apple Silicon) Menu Bar Release**
- [ ] **`v0.5` — Microsoft Store Official Listing**

---

## License

Released under the [MIT License](LICENSE).

---

## Reference Project

- https://github.com/zhongyang219/trafficmonitor
