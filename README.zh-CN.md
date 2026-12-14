<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="assets/logo.png">
  <img alt="AI 模型用量监控 Logo" src="assets/logo.png" width="112">
</picture>

# AI 模型用量监控
### AI Models Usage Monitor

**直接从你的 Windows 任务栏监控 AI 编程工具的使用限制、每周配额和连续五小时限制。**

[English](README.md) · [简体中文](README.zh-CN.md) · [产品需求文档 (PRD)](PRD.md)

[![Version](https://img.shields.io/badge/版本-v0.1-16b979.svg)](#)
[![Platform](https://img.shields.io/badge/平台-Windows%2010%20%7C%2011-0078D4.svg)](#)
[![Roadmap](https://img.shields.io/badge/路线图-macOS%20arm64%20%7C%20微软商店-64748b.svg)](#版本路线图)
[![Dependencies](https://img.shields.io/badge/第三方依赖-0%20依赖-brightgreen.svg)](#跨平台零依赖架构)
[![License](https://img.shields.io/badge/开源协议-MIT-blue.svg)](LICENSE)

</div>

---

## 项目简介

在日常使用 **ChatGPT Codex**、**Gemini Antigravity** 等 AI 编程工具时，开发者经常受到 **连续 5 小时滚动限额（5 Hours Rolling Limit）** 与 **每周总配额（Weekly Quota）** 的双重限制。传统查看方式往往需要频繁切换浏览器后台或翻找多级 IDE 面板。

**AI 模型用量监控（AI Models Usage Monitor）** 参考经典工具 [TrafficMonitor](https://github.com/zhongyang219/trafficmonitor) 的任务栏内嵌交互形态，以超轻量级原生窗口直接常驻于 **Windows 10 / Windows 11 任务栏**，一眼查看实时配额比例与完全刷新剩余时间，并能与已安装的 `TrafficMonitor` 融洽并排共存。

```text
Weekly    68%
5 Hours   82%
```
> 支持任务栏直接勾选或悬停调出刷新倒计时：`it will fully refresh in 6 days, 2 hours.`

---

## 核心特性

- **聚焦主流 AI 编程配额监控**
  - 首发支持 **ChatGPT Codex** 与 **Gemini Antigravity**（含旗下细分模型配额项）。
  - 支持自动感知本地会话限额日志（如 `~/.codex/sessions`），或通过手动校准配额配合实时倒计时精准追踪。
- **灵活的模型选择、排序与指标勾选（固定直显，不轮播）**
  - 用户可在设置中自由勾选要显示的 **ChatGPT Codex**、**Gemini Antigravity** 模型（支持单选或多选）。
  - 支持自由调整模型排列顺序（`↑ 上移` / `↓ 下移`），勾选多个模型时按排定顺序**从左到右横向固定并排展示（无轮播闪烁）**。
  - 支持独立勾选是否在任务栏显示 **`Weekly`**、**`5 Hours`** 以及 **`刷新剩余时间`**。
- **与 TrafficMonitor 融洽无缝共存**
  - 自动探测系统中正在运行的 `TrafficMonitor` 任务栏内嵌窗口实时坐标，自动避让并紧靠在其左侧并排停靠（支持微调水平偏移与间距），字体大小与双行基线保持协调一致。
- **本地历史用量统计**
  - 自动记录各时间段的额度变化与消耗增量，数据安全存储在本地 `%LOCALAPPDATA%\AIModelsUsageMonitor`。
  - 支持**按具体日期（查看某一天 24 小时各时段消耗分布）**、**最近 24 小时**、**最近 7 天**、**最近 30 天**及**按模型筛选**查看可视化趋势柱状图与明细列表，支持一键导出 **CSV**。
- **适配 Windows 11 深色与浅色主题**
  - 任务栏文字与透明环形 `AI` 托盘图标实时跟随系统任务栏深浅色（`SystemUsesLightTheme`）自动反转高对比配色；详情弹窗、设置与历史统计界面完整适配 Windows 11 深色（Dark）与浅色（Light）圆角主题。
- **全链路 5 国多语言支持**
  - 安装包向导与软件设置界面均内置 **简体中文、繁體中文、English、日本語、한국어** 5 种语言，切换即时生效。
- **极致轻量化与零额外依赖**
  - 采用纯 Go 标准库 + Windows 原生 Win32 / GDI+ / DWM 接口开发（`go.mod` **零第三方依赖包**）。
  - 主程序仅约 **`3.57 MB`**，**无需安装任何外部运行时**（无需 .NET Runtime、WebView2、Electron、Node 或 Python），内存与 CPU 占用极低。

---

## 安装与使用

### 方式一：使用安装包安装（`AI Models Usage Monitor_v0.1.exe`）
1. 双击运行 **`AI Models Usage Monitor_v0.1.exe`**。
2. 在安装向导顶部选择安装及软件语言（**简体中文 / 繁體中文 / English / 日本語 / 한국어**）。
3. 可自由选择**安装目标文件夹**，并按需勾选：
   - `[x]` 在桌面生成快速启动图标（桌面快捷方式）
   - `[x]` 在开始菜单建立快速启动图标（开始菜单程序组）
4. 安装完成后，可随时在 **Windows 控制面板 → 卸载程序**（或 Windows 11 **设置 → 已安装的应用**）中标准干净卸载。

### 方式二：从源码编译

本地仅需安装 **Go 1.22+**（无需安装 C++ 编译器或第三方打包软件）：

```powershell
# 克隆仓库
git clone https://github.com/biner6-coder/AI-Models-Usage-Monitor.git
cd AI-Models-Usage-Monitor

# 一键生成透明图标、Windows 原生资源并编译主程序、卸载程序与 v0.1 安装包
go run ./tools/build
```

编译产物说明：
- `build/AIModelsUsageMonitor.exe` — 轻量级任务栏主程序（约 `3.57 MB`）
- `build/unins000.exe` — 控制面板标准卸载程序
- `AI Models Usage Monitor_v0.1.exe` — 5 国多语言图形化安装程序（约 `6.38 MB`）

---

## 跨平台零依赖架构

为支撑后续 `macOS arm64` 版本与 `Microsoft Store` 上架规范，项目采用严格的分层架构：

- **`internal/core`（跨平台核心层）**：100% 平台无关的数据采集引擎、配额倒计时计算、本地历史用量统计聚合、配置持久化与 5 国多语言词典，可直接交叉编译至 `darwin/arm64`。
- **`internal/winui`（Windows 原生视图层）**：基于 32 位逐像素 Alpha 分层窗口（`UpdateLayeredWindow`）与双缓冲 GDI+ / DWM 渲染任务栏窗口、毛玻璃圆角详情卡片、设置中心与历史统计图表。
- **Microsoft Store 合规存储**：程序安装目录保持只读，所有用户配置与历史统计数据统一隔离存储于 `%LOCALAPPDATA%\AIModelsUsageMonitor`。

---

## 版本路线图

- [x] **`v0.1` — Windows 10 / 11 首发版本**
  - 透明背景环形 `AI` 品牌图标与深浅色 Windows 11 主题自适应
  - 任务栏内嵌 `Weekly` / `5 Hours` 双行监控、刷新剩余时间显示及 TrafficMonitor 无缝共存
  - ChatGPT Codex 与 Gemini Antigravity 模型勾选与从左到右自定义排序固定并排显示
  - 本地历史用量统计（按日期、按时间段可视化图表与 CSV 导出）
  - 简中、繁中、英、日、韩 5 国多语言界面与 `AI Models Usage Monitor_v0.1.exe` 标准安装包
- [ ] **`v0.2` — macOS arm64 (Apple Silicon) 版本**
  - 复用 `internal/core` 核心层，发布原生 macOS 顶部菜单栏（Menu Bar）轻量版本
- [ ] **`v0.3` — Microsoft Store 正式上架**
  - 完成数字签名与商店提交封装，正式上架微软应用商店

---

## 开源协议

本项目基于 [MIT License](LICENSE) 协议开源。
