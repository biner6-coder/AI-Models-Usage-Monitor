<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="assets/logo.png">
  <img alt="AI 模型用量监控 Logo" src="assets/logo.png" width="112">
</picture>

# AI 模型用量监控
### AI Models Usage Monitor

**直接从你的 Windows 任务栏监控 AI 编程工具的使用限制、每周配额和连续五小时限制。**

> 本软件由 **Google Antigravity** 辅助开发。

[English](README.md) · [简体中文](README.zh-CN.md) · [产品需求文档 (PRD)](PRD.md)

[![Version](https://img.shields.io/badge/版本-v0.3-16b979.svg)](https://github.com/biner6-coder/AI-Models-Usage-Monitor/releases)
[![Platform](https://img.shields.io/badge/平台-Windows%2010%20%7C%2011%20(x64)-0078D4.svg)](#)
[![Roadmap](https://img.shields.io/badge/路线图-macOS%20arm64%20%7C%20微软商店-64748b.svg)](#版本路线图)
[![Dependencies](https://img.shields.io/badge/第三方依赖-0%20依赖-brightgreen.svg)](#跨平台零依赖架构)
[![License](https://img.shields.io/badge/开源协议-MIT-blue.svg)](LICENSE)

</div>

---

## 项目简介

在日常使用 **ChatGPT Codex**、**Gemini Antigravity** 等 AI 编程工具时，开发者经常受到 **连续 5 小时滚动限额（5 Hours Rolling Limit）** 与 **每周总配额（Weekly Quota）** 的双重约束。传统查看方式往往需要频繁切换浏览器页面或翻找多级设置面板。

**AI 模型用量监控（AI Models Usage Monitor）** 以超轻量级原生窗口直接常驻于 **Windows 10 / Windows 11 任务栏**，一眼查看实时配额比例与完全刷新剩余时间。

```text
  Weekly   41% (5d 23h)
 5 Hours    6% (2h 50m)
```
> 支持任务栏直接勾选或悬停调出刷新倒计时：`it will fully refresh in 5 days, 23 hours.`

---

## 核心特性

- **聚焦主流 AI 编程配额与官方精准倒计时同步**
  - 原生支持 **ChatGPT Codex** 与 **Gemini Antigravity**（`Codex`、`Antigravity`、`Codex-o4`、`Antigravity-Pro`、`Antigravity-Flash`）。
  - 支持通过 Google Antigravity 官方 CLI（`agy usage --json`）与本地 OpenAI Codex 会话限额日志（`~/.codex/sessions`）自动同步真实配额与精确刷新时间，也支持手动校准并自定义**自动获取时间间隔**。
- **像素级任务栏对齐排版、行距微调与 5 套字体预设**
  - `Weekly`（`y`）与 `5 Hours`（`s`）严格**靠右对齐**，剩余量 `%` 符号**上下垂直对齐**，两行相对任务栏**上下中线对称居中**，支持手动微调**上下行距（px）**、水平偏移与多模型并排间距（固定直显，不轮播）。
  - 采用非加粗高清字体渲染，内置 **5 套精选预设方案**、字体下拉选择与字号调节。
  - 深浅色任务栏与系统托盘图标均完整呈现清晰的透明环形 **`AI`** 字样。
- **首次启动配置向导与外部 `config.yaml`**
  - 安装后首次启动自动弹出 **3 步引导向导**，快速引导完成监控模型勾选、数据源/校准设置与自动获取时间间隔配置。
  - 所有用户配置自动生成并持久化在外部可读的 **`config.yaml`** 文件中（优先位于安装目录，只读目录自动回落至 `%LOCALAPPDATA%\AIModelsUsageMonitor`），不锁死在程序内部。
- **本地历史用量统计**
  - 支持**按具体日期（24 小时各时段分布）**、**最近 24 小时**、**最近 7 天**、**最近 30 天**及**按模型筛选**查看可视化趋势图与明细列表，支持一键导出 **CSV**。
- **零卡顿异步刷新、可拉伸设置窗口与检查更新**
  - 所有配额拉取均采用后台异步调度，设置点击顺滑零卡顿；设置与历史窗口均支持**鼠标拖拽边缘自由缩放**，完整适配 **Windows 11 深色与浅色主题**。
  - 下拉式 5 国多语言选择（默认 **English**，支持简中/繁中/英/日/韩）、内置版本号与一键**在线检查更新**。
- **极致轻量化与零额外依赖**
  - 纯 Go 标准库 + Windows 原生 Win32 / GDI+ / DWM 接口开发（`go.mod` **零第三方依赖包**），无需安装任何外部运行时。

---

## 安装与使用

### 方式一：使用安装包安装（`AI Models Usage Monitor_v0.3-windows-x64.exe`）
1. 从 [GitHub Releases](https://github.com/biner6-coder/AI-Models-Usage-Monitor/releases) 下载并运行 **`AI Models Usage Monitor_v0.3-windows-x64.exe`**。
2. 覆盖升级时安装包会**自动检测上次安装位置**；顶部下拉框可切换 5 国语言（默认 **English**），支持勾选桌面快捷方式、开始菜单快捷方式及**开机自动启动**。
3. 安装完成后，可随时在 **Windows 控制面板 → 卸载程序**（或 Windows 11 **设置 → 已安装的应用**）中一键干净卸载。

### 方式二：从源码编译

本地仅需安装 **Go 1.22+**（无需安装 C++ 编译器或第三方打包工具）：

```powershell
git clone https://github.com/biner6-coder/AI-Models-Usage-Monitor.git
cd AI-Models-Usage-Monitor

go run ./tools/build
```

---

## 跨平台零依赖架构

- **`internal/core`（跨平台核心层）**：100% 平台无关的 `config.yaml` 编解码、数据采集引擎（`agy usage --json` / Codex）、异步调度、在线更新检测、本地历史统计与 5 国多语言词典，可直接交叉编译至 `darwin/arm64`。
- **`internal/winui`（Windows 原生视图层）**：基于 32 位逐像素 Alpha 分层窗口与双缓冲 GDI+ / DWM 渲染任务栏窗口、圆角详情卡片、可拉伸设置中心、历史统计图表与首次启动向导。

---

## 版本路线图

- [x] **`v0.1` — Windows 10 / 11 首发版本**
- [x] **`v0.2` — 任务栏字体预设、官方 `agy` 配额同步与可缩放设置**
- [x] **`v0.3` — 外部 `config.yaml`、首次启动向导、任务栏右对齐中线排版与稳定性全面修复**
- [ ] **`v0.4` — macOS arm64 (Apple Silicon) 顶部菜单栏版本**
- [ ] **`v0.5` — Microsoft Store 正式上架**

---

## 开源协议

本项目基于 [MIT License](LICENSE) 协议开源。

---

## 参考项目

- https://github.com/zhongyang219/trafficmonitor
