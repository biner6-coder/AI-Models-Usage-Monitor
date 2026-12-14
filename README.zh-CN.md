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

[![Version](https://img.shields.io/badge/版本-v0.2-16b979.svg)](https://github.com/biner6-coder/AI-Models-Usage-Monitor/releases)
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
Weekly    68%
5 Hours   82%
```
> 支持任务栏直接勾选或悬停调出刷新倒计时：`it will fully refresh in 6 days, 2 hours.`

---

## 核心特性

- **聚焦主流 AI 编程配额与官方精准倒计时同步**
  - 原生支持 **ChatGPT Codex** 与 **Gemini Antigravity**（`Antigravity`、`Antigravity-Pro`、`Antigravity-Flash`、`Codex`、`Codex-o4`）。
  - 支持通过 Google Antigravity 官方 CLI（`agy usage --json`）与本地 OpenAI Codex 会话限额日志（`~/.codex/sessions`）自动同步真实配额与精确刷新时间，也支持手动校准并自定义**自动获取时间间隔**。
- **自定义模型显示名称、自由排序与居中合并布局（固定直显，不轮播）**
  - 支持自由勾选单个或多个模型，并通过 `↑ 上移` / `↓ 下移` 调整从左到右**固定并排显示顺序（无轮播）**。
  - 用户可在设置中**自定义所有模型在任务栏显示的名称**；开启模型名称显示时，单个名称在指标左侧**合并上下居中**展示，清爽对齐。
- **高清非加粗任务栏字体、字号调节与 5 套预设方案**
  - 采用整数像素对齐与笔触对比度增强的非加粗高清字体渲染，默认字号更清晰醒目。
  - 设置内置 **5 套精选预设方案**（经典清晰、高清大字号、等宽数字对齐、极客编程风、紧凑省空间），并支持自由切换**任务栏字体**、**字号大小**、**水平偏移微调**与**多模型并排间距**。
- **本地历史用量统计**
  - 自动在本地 `%LOCALAPPDATA%\AIModelsUsageMonitor` 记录各时段额度变化与消耗增量。
  - 支持**按具体日期（24 小时各时段分布）**、**最近 24 小时**、**最近 7 天**、**最近 30 天**及**按模型筛选**查看可视化趋势图与明细列表，支持一键导出 **CSV**。
- **可自由拉伸的设置窗口、深浅色主题与检查更新**
  - 设置窗口支持**鼠标拖拽边缘自由调整大小**，完整适配 **Windows 11 深色（Dark）与浅色（Light）主题**。
  - 内置当前版本信息、项目 GitHub 快捷跳转与一键**在线检查更新**功能。
- **下拉式 5 国多语言选择（默认英语）**
  - 安装包与软件设置均采用整洁的**下拉选择框**切换 5 种语言（**English、简体中文、繁體中文、日本語、한국어**），默认语言为 **English**。
- **极致轻量化与零额外依赖**
  - 纯 Go 标准库 + Windows 原生 Win32 / GDI+ / DWM 接口开发（`go.mod` **零第三方依赖包**），主程序仅约 `3.6 MB`，无需安装任何外部运行时。

---

## 安装与使用

### 方式一：使用安装包安装（`AI Models Usage Monitor_v0.2-windows-x64.exe`）
1. 从 [GitHub Releases](https://github.com/biner6-coder/AI-Models-Usage-Monitor/releases) 下载并运行 **`AI Models Usage Monitor_v0.2-windows-x64.exe`**。
2. 可在顶部下拉框切换语言（默认 **English**），自定义选择**安装目录**，并按需勾选：
   - `[x]` 生成桌面快捷方式
   - `[x]` 建立开始菜单快捷方式
   - `[x]` **开机自动启动 AI Models Usage Monitor**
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

- **`internal/core`（跨平台核心层）**：100% 平台无关的数据采集引擎（`agy usage --json` / Codex）、在线更新检测、本地历史用量统计、配置持久化与 5 国多语言词典，可直接交叉编译至 `darwin/arm64`。
- **`internal/winui`（Windows 原生视图层）**：基于 32 位逐像素 Alpha 分层窗口与双缓冲 GDI+ / DWM 渲染任务栏窗口、圆角详情卡片、可拉伸设置中心与历史统计图表。

---

## 版本路线图

- [x] **`v0.1` — Windows 10 / 11 首发版本**
- [x] **`v0.2` — 任务栏字体预设、自定义模型命名、官方 `agy` 配额同步与体验全面升级 (Windows x64)**
- [ ] **`v0.3` — macOS arm64 (Apple Silicon) 顶部菜单栏版本**
- [ ] **`v0.4` — Microsoft Store 正式上架**

---

## 开源协议

本项目基于 [MIT License](LICENSE) 协议开源。

---

## 参考项目

- https://github.com/zhongyang219/trafficmonitor
