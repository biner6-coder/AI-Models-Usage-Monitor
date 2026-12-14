package core

import (
	"fmt"
	"strings"
	"time"
)

const (
	LangEnUS = "en-US"
	LangZhCN = "zh-CN"
	LangZhTW = "zh-TW"
	LangJaJP = "ja-JP"
	LangKoKR = "ko-KR"
)

type LangOption struct {
	Code  string
	Label string
}

// English is placed first as the default language in both Installer and Settings dropdowns.
var SupportedLanguages = []LangOption{
	{Code: LangEnUS, Label: "English"},
	{Code: LangZhCN, Label: "简体中文"},
	{Code: LangZhTW, Label: "繁體中文"},
	{Code: LangJaJP, Label: "日本語"},
	{Code: LangKoKR, Label: "한국어"},
}

type Texts struct {
	AppName             string
	AppDesc             string
	Weekly              string
	FiveHours           string
	WeeklyShort         string
	FiveHoursShort      string
	RefreshedNow        string
	MenuRefresh         string
	MenuShowTaskbar     string
	MenuShowRefreshTime string
	MenuHistory         string
	MenuSettings        string
	MenuAbout           string
	MenuExit            string

	// Flyout
	FlyoutTitle      string
	FlyoutUpdatedAt  string
	FlyoutRefreshBtn string
	FlyoutHistoryBtn string
	FlyoutSettingBtn string
	FlyoutNoModels   string
	WeeklyQuotaLabel string
	FiveHourLabel    string
	SourceAuto       string
	SourceCustom     string
	SourceManual     string

	// Settings Window (Reorganized 4 Tabs)
	SettingsTitle        string
	TabModels            string
	TabTaskbar           string
	TabCalibration       string
	TabGeneral           string
	ModelsSectionDesc    string
	BtnMoveUp            string
	BtnMoveDown          string
	ColShow              string
	ColOrder             string
	ColModelName         string
	ColDisplayName       string
	ColStatus            string
	LblCustomDisplayName string
	BtnApplyName         string
	BtnResetName         string

	TaskbarMetricsHeader string
	OptShowWeekly        string
	OptShowFiveHours     string
	OptShowRefreshTime   string
	OptShowSingleLabel   string
	OptKeepEnglishLabels string

	TaskbarFontHeader string
	LblPreset         string
	PresetDefault     string
	PresetLarge       string
	PresetMonospace   string
	PresetDeveloper   string
	PresetCompact     string
	PresetCustom      string
	LblFontFamily     string
	LblFontSize       string

	TaskbarLayoutHeader string
	LblHorizontalOffset string
	LblModelGap         string

	CalibSectionDesc    string
	LblAutoFetchSec     string
	BtnApplyInterval    string
	LblSelectModel      string
	LblSourceMode       string
	LblWeeklyUsedPct    string
	LblFiveHourUsedPct  string
	LblWeeklyRemHours   string
	LblFiveHourRemMins  string
	BtnAutoScanNow      string

	GeneralHeader       string
	LblLanguage         string
	LblThemeMode        string
	ThemeSystem         string
	ThemeLight          string
	ThemeDark           string
	OptAutoStart        string
	AboutSectionHeader  string
	LblCurrentVersion   string
	LblGitHubRepo       string
	BtnOpenGitHub       string
	BtnCheckUpdate      string
	UpdateChecking      string
	UpdateLatest        string
	UpdateAvailable     string
	UpdateFailed        string
	BtnSaveClose        string
	SavedToast          string

	// History Window
	HistoryTitle      string
	PeriodByDate      string
	PeriodLast24H     string
	PeriodLast7D      string
	PeriodLast30D     string
	FilterAllModels   string
	BtnPrevDay        string
	BtnNextDay        string
	BtnToday          string
	BtnExportCSV      string
	BtnClearHistory   string
	StatTotalDelta    string
	StatPeakFiveHour  string
	StatPeakWeekly    string
	StatActiveSlots   string
	ChartHourlyTitle  string
	ChartDailyTitle   string
	TableTimeSlot     string
	TableModel        string
	TableFiveHourPeak string
	TableWeeklyPeak   string
	TableUsageDelta   string
	ExportSuccessMsg  string
	ClearConfirmMsg   string

	// About Dialog
	AboutMessage string

	// Installer & Uninstaller
	SetupTitle        string
	SetupSubtitle     string
	SetupLangLabel    string
	SetupDirLabel     string
	SetupBrowseBtn    string
	SetupOptDesktop   string
	SetupOptStartMenu string
	SetupOptAutoStart string
	SetupOptLaunchNow string
	SetupBtnInstall   string
	SetupBtnCancel    string
	SetupInstalling   string
	SetupSuccessTitle string
	SetupSuccessMsg   string
	UninstallTitle    string
	UninstallConfirm  string
	UninstallKeepData string
	UninstallDone     string
}

func NormalizeLang(code string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	switch {
	case strings.HasPrefix(c, "zh-tw"), strings.HasPrefix(c, "zh-hk"), strings.HasPrefix(c, "zh-hant"):
		return LangZhTW
	case strings.HasPrefix(c, "zh"):
		return LangZhCN
	case strings.HasPrefix(c, "ja"):
		return LangJaJP
	case strings.HasPrefix(c, "ko"):
		return LangKoKR
	default:
		return LangEnUS
	}
}

func PresetDisplayName(lang, presetID string) string {
	txt := T(lang)
	switch presetID {
	case "default":
		return txt.PresetDefault
	case "large":
		return txt.PresetLarge
	case "monospace":
		return txt.PresetMonospace
	case "developer":
		return txt.PresetDeveloper
	case "compact":
		return txt.PresetCompact
	default:
		return txt.PresetCustom
	}
}

func T(lang string) Texts {
	switch NormalizeLang(lang) {
	case LangZhCN:
		return Texts{
			AppName:              "AI 模型用量监控 (AI Models Usage Monitor)",
			AppDesc:              "直接从你的 Windows 任务栏监控 AI 编程工具的使用限制、每周配额和连续五小时限制。",
			Weekly:               "Weekly",
			FiveHours:            "5 Hours",
			WeeklyShort:          "每周",
			FiveHoursShort:       "5小时",
			RefreshedNow:         "即将刷新",
			MenuRefresh:          "立即刷新额度",
			MenuShowTaskbar:      "显示任务栏监控窗口",
			MenuShowRefreshTime:  "任务栏显示刷新剩余时间",
			MenuHistory:          "历史用量统计...",
			MenuSettings:         "设置...",
			MenuAbout:            "关于 AI Models Usage Monitor",
			MenuExit:             "退出",
			FlyoutTitle:          "AI 模型用量监控",
			FlyoutUpdatedAt:      "更新于",
			FlyoutRefreshBtn:     "刷新",
			FlyoutHistoryBtn:     "历史统计",
			FlyoutSettingBtn:     "设置",
			FlyoutNoModels:       "未勾选任何模型，请在“设置”中勾选要显示的 AI 模型。",
			WeeklyQuotaLabel:     "Weekly 每周配额",
			FiveHourLabel:        "5 Hours 连续五小时限制",
			SourceAuto:           "本地自动感知",
			SourceCustom:         "自定义数据源",
			SourceManual:         "手动校准倒计时",
			SettingsTitle:        "设置 — AI 模型用量监控 v" + AppVersion,
			TabModels:            "模型与命名",
			TabTaskbar:           "任务栏外观",
			TabCalibration:       "数据源与校准",
			TabGeneral:           "通用与关于",
			ModelsSectionDesc:    "勾选要在任务栏显示的模型，调整从左到右排列顺序（固定并排直显），并在下方自定义任务栏显示的模型名称：",
			BtnMoveUp:            "↑ 上移",
			BtnMoveDown:          "↓ 下移",
			ColShow:              "显示",
			ColOrder:             "顺序",
			ColModelName:         "模型全称",
			ColDisplayName:       "任务栏显示名",
			ColStatus:            "当前配额",
			LblCustomDisplayName: "自定义选中模型的显示名：",
			BtnApplyName:         "应用名称",
			BtnResetName:         "恢复默认",
			TaskbarMetricsHeader: "任务栏显示项目",
			OptShowWeekly:        "显示 Weekly（每周配额百分比）",
			OptShowFiveHours:     "显示 5 Hours（连续五小时限制百分比）",
			OptShowRefreshTime:   "显示配额刷新剩余时间",
			OptShowSingleLabel:   "仅显示单个模型时也展示模型名称（左侧上下居中）",
			OptKeepEnglishLabels: "指标保持英文标签 (Weekly / 5 Hours)",
			TaskbarFontHeader:    "任务栏字体与预设方案",
			LblPreset:            "外观预设方案",
			PresetDefault:        "经典清晰 (Segoe UI · 10.5pt · 默认)",
			PresetLarge:          "高清大字号 (Segoe UI · 11.5pt)",
			PresetMonospace:      "等宽数字对齐 (Consolas · 10.5pt)",
			PresetDeveloper:      "极客编程风 (Cascadia Mono · 10pt)",
			PresetCompact:        "紧凑省空间 (Microsoft YaHei UI · 9.5pt)",
			PresetCustom:         "自定义字体样式",
			LblFontFamily:        "任务栏字体",
			LblFontSize:          "任务栏字号",
			TaskbarLayoutHeader:  "任务栏位置调整",
			LblHorizontalOffset:  "水平偏移微调 (px)",
			LblModelGap:          "多模型并排间距 (px)",
			CalibSectionDesc:     "设置自动获取间隔，自动扫描本地会话日志或手动校准当前配额百分比与重置倒计时：",
			LblAutoFetchSec:      "自动获取间隔 (秒)：",
			BtnApplyInterval:     "应用间隔",
			LblSelectModel:       "当前配置模型",
			LblSourceMode:        "数据获取模式",
			LblWeeklyUsedPct:     "Weekly 当前百分比 (%)",
			LblFiveHourUsedPct:   "5 Hours 当前百分比 (%)",
			LblWeeklyRemHours:    "Weekly 刷新剩余小时数",
			LblFiveHourRemMins:   "5 Hours 刷新剩余分钟数",
			BtnAutoScanNow:       "立即重新获取数据",
			GeneralHeader:        "语言、主题与启动项",
			LblLanguage:          "界面语言 (Language)",
			LblThemeMode:         "Windows 11 主题模式",
			ThemeSystem:          "跟随 Windows 系统",
			ThemeLight:           "浅色主题 (Light)",
			ThemeDark:            "深色主题 (Dark)",
			OptAutoStart:         "开机自动启动 AI Models Usage Monitor",
			AboutSectionHeader:   "版本信息与更新",
			LblCurrentVersion:    "当前版本：",
			LblGitHubRepo:        "项目 GitHub：",
			BtnOpenGitHub:        "打开仓库",
			BtnCheckUpdate:       "检查更新",
			UpdateChecking:       "正在连接 GitHub 检查最新版本...",
			UpdateLatest:         "当前已是最新版本 (v" + AppVersion + ")",
			UpdateAvailable:      "发现新版本：",
			UpdateFailed:         "检查更新失败：",
			BtnSaveClose:         "保存并生效",
			SavedToast:           "设置已保存并实时应用至任务栏",
			HistoryTitle:         "历史用量统计 — AI Models Usage Monitor",
			PeriodByDate:         "按日期 (24小时时段)",
			PeriodLast24H:        "最近 24 小时",
			PeriodLast7D:         "最近 7 天",
			PeriodLast30D:        "最近 30 天",
			FilterAllModels:      "全部模型",
			BtnPrevDay:           "◀ 前一天",
			BtnNextDay:           "后一天 ▶",
			BtnToday:             "今天",
			BtnExportCSV:         "导出 CSV",
			BtnClearHistory:      "重置统计",
			StatTotalDelta:       "区间累计消耗点数",
			StatPeakFiveHour:     "5 Hours 最高峰值",
			StatPeakWeekly:       "Weekly 最高峰值",
			StatActiveSlots:      "活跃编程时段数",
			ChartHourlyTitle:     "分时段 AI 额度消耗趋势（按小时统计）",
			ChartDailyTitle:      "每日 AI 额度使用量统计趋势",
			TableTimeSlot:        "日期 / 时间段",
			TableModel:           "AI 模型",
			TableFiveHourPeak:    "5 Hours 峰值",
			TableWeeklyPeak:      "Weekly 进度",
			TableUsageDelta:      "时段消耗量",
			ExportSuccessMsg:     "历史用量 CSV 文件已导出至桌面或数据目录。",
			ClearConfirmMsg:      "确定要清空本地历史用量统计记录吗？",
			AboutMessage:         "AI Models Usage Monitor v" + AppVersion + "\nAI 模型用量监控\n\n直接从你的 Windows 任务栏监控 AI 编程工具的使用限制、每周配额和连续五小时限制。\n\nGitHub: " + GitHubRepoURL,
			SetupTitle:           "安装 AI Models Usage Monitor v" + AppVersion,
			SetupSubtitle:        "AI 模型用量监控 — Windows 10/11 轻量任务栏配额监控工具",
			SetupLangLabel:       "安装与软件语言：",
			SetupDirLabel:        "目标安装目录：",
			SetupBrowseBtn:       "浏览...",
			SetupOptDesktop:      "在桌面生成快速启动图标（桌面快捷方式）",
			SetupOptStartMenu:    "在开始菜单建立快速启动图标（开始菜单快捷方式）",
			SetupOptAutoStart:    "开机自动启动 AI Models Usage Monitor",
			SetupOptLaunchNow:    "安装完成后立即运行",
			SetupBtnInstall:      "立即安装",
			SetupBtnCancel:       "取消",
			SetupInstalling:      "正在复制程序文件并写入系统注册表...",
			SetupSuccessTitle:    "安装完成",
			SetupSuccessMsg:      "AI Models Usage Monitor v" + AppVersion + " 已成功安装！\n您随时可以在 Windows 控制面板 -> 卸载程序中卸载本软件。",
			UninstallTitle:       "卸载 AI Models Usage Monitor",
			UninstallConfirm:     "确定要从您的电脑卸载 AI Models Usage Monitor v" + AppVersion + " 吗？",
			UninstallKeepData:    "是否同时删除本地配置与历史用量统计数据？",
			UninstallDone:        "AI Models Usage Monitor 已成功卸载。",
		}
	case LangZhTW:
		return Texts{
			AppName:              "AI 模型用量監控 (AI Models Usage Monitor)",
			AppDesc:              "直接從你的 Windows 工作列監控 AI 程式設計工具的使用限制、每週配額與連續五小時限制。",
			Weekly:               "Weekly",
			FiveHours:            "5 Hours",
			WeeklyShort:          "每週",
			FiveHoursShort:       "5小時",
			RefreshedNow:         "即將重置",
			MenuRefresh:          "立即重新整理額度",
			MenuShowTaskbar:      "顯示工作列監控視窗",
			MenuShowRefreshTime:  "工作列顯示重置剩餘時間",
			MenuHistory:          "歷史用量統計...",
			MenuSettings:         "設定...",
			MenuAbout:            "關於 AI Models Usage Monitor",
			MenuExit:             "結束",
			FlyoutTitle:          "AI 模型用量監控",
			FlyoutUpdatedAt:      "更新於",
			FlyoutRefreshBtn:     "重新整理",
			FlyoutHistoryBtn:     "歷史統計",
			FlyoutSettingBtn:     "設定",
			FlyoutNoModels:       "尚未勾選任何模型，請在「設定」中勾選要顯示的 AI 模型。",
			WeeklyQuotaLabel:     "Weekly 每週配額",
			FiveHourLabel:        "5 Hours 連續五小時限制",
			SourceAuto:           "本機自動偵測",
			SourceCustom:         "自訂資料來源",
			SourceManual:         "手動校準倒數",
			SettingsTitle:        "設定 — AI 模型用量監控 v" + AppVersion,
			TabModels:            "模型與命名",
			TabTaskbar:           "工作列外觀",
			TabCalibration:       "資料來源與校準",
			TabGeneral:           "一般與關於",
			ModelsSectionDesc:    "勾選要在工作列顯示的模型，調整由左至右排列順序（固定並排直顯），並可自訂工作列顯示名稱：",
			BtnMoveUp:            "↑ 上移",
			BtnMoveDown:          "↓ 下移",
			ColShow:              "顯示",
			ColOrder:             "順序",
			ColModelName:         "模型全稱",
			ColDisplayName:       "工作列顯示名",
			ColStatus:            "目前配額",
			LblCustomDisplayName: "自訂選取模型的顯示名：",
			BtnApplyName:         "套用名稱",
			BtnResetName:         "恢復預設",
			TaskbarMetricsHeader: "工作列顯示項目",
			OptShowWeekly:        "顯示 Weekly（每週配額百分比）",
			OptShowFiveHours:     "顯示 5 Hours（連續五小時限制百分比）",
			OptShowRefreshTime:   "顯示配額重置剩餘時間",
			OptShowSingleLabel:   "僅顯示單一模型時亦顯示模型名稱（左側上下置中）",
			OptKeepEnglishLabels: "指標保持英文標籤 (Weekly / 5 Hours)",
			TaskbarFontHeader:    "工作列字型與預設方案",
			LblPreset:            "外觀預設方案",
			PresetDefault:        "經典清晰 (Segoe UI · 10.5pt · 預設)",
			PresetLarge:          "高解析大字級 (Segoe UI · 11.5pt)",
			PresetMonospace:      "等寬數字對齊 (Consolas · 10.5pt)",
			PresetDeveloper:      "極客開發風 (Cascadia Mono · 10pt)",
			PresetCompact:        "緊湊省空間 (Microsoft YaHei UI · 9.5pt)",
			PresetCustom:         "自訂字型樣式",
			LblFontFamily:        "工作列字型",
			LblFontSize:          "工作列字級",
			TaskbarLayoutHeader:  "工作列位置調整",
			LblHorizontalOffset:  "水平偏移微調 (px)",
			LblModelGap:          "多模型並排間距 (px)",
			CalibSectionDesc:     "設定自動取得間隔，自動掃描本機記錄或手動校準目前配額百分比與倒數計時：",
			LblAutoFetchSec:      "自動取得間隔 (秒)：",
			BtnApplyInterval:     "套用間隔",
			LblSelectModel:       "目前設定模型",
			LblSourceMode:        "資料取得模式",
			LblWeeklyUsedPct:     "Weekly 目前百分比 (%)",
			LblFiveHourUsedPct:   "5 Hours 目前百分比 (%)",
			LblWeeklyRemHours:    "Weekly 重置剩餘小時數",
			LblFiveHourRemMins:   "5 Hours 重置剩餘分鐘數",
			BtnAutoScanNow:       "立即重新取得資料",
			GeneralHeader:        "語言、主題與啟動設定",
			LblLanguage:          "介面語言 (Language)",
			LblThemeMode:         "Windows 11 主題模式",
			ThemeSystem:          "跟隨 Windows 系統",
			ThemeLight:           "淺色主題 (Light)",
			ThemeDark:            "深色主題 (Dark)",
			OptAutoStart:         "開機自動啟動 AI Models Usage Monitor",
			AboutSectionHeader:   "版本資訊與更新",
			LblCurrentVersion:    "目前版本：",
			LblGitHubRepo:        "專案 GitHub：",
			BtnOpenGitHub:        "開啟倉庫",
			BtnCheckUpdate:       "檢查更新",
			UpdateChecking:       "正在連線至 GitHub 檢查更新...",
			UpdateLatest:         "目前已是最新版本 (v" + AppVersion + ")",
			UpdateAvailable:      "發現新版本：",
			UpdateFailed:         "檢查更新失敗：",
			BtnSaveClose:         "儲存並套用",
			SavedToast:           "設定已儲存並即時更新至工作列",
			HistoryTitle:         "歷史用量統計 — AI Models Usage Monitor",
			PeriodByDate:         "依日期 (24小時時段)",
			PeriodLast24H:        "最近 24 小時",
			PeriodLast7D:         "最近 7 天",
			PeriodLast30D:        "最近 30 天",
			FilterAllModels:      "全部模型",
			BtnPrevDay:           "◀ 前一天",
			BtnNextDay:           "後一天 ▶",
			BtnToday:             "今天",
			BtnExportCSV:         "匯出 CSV",
			BtnClearHistory:      "重置統計",
			StatTotalDelta:       "區間累計消耗點數",
			StatPeakFiveHour:     "5 Hours 最高峰值",
			StatPeakWeekly:       "Weekly 最高峰值",
			StatActiveSlots:      "活躍開發時段數",
			ChartHourlyTitle:     "分時段 AI 額度消耗趨勢（依小時統計）",
			ChartDailyTitle:      "每日 AI 額度使用量統計趨勢",
			TableTimeSlot:        "日期 / 時間段",
			TableModel:           "AI 模型",
			TableFiveHourPeak:    "5 Hours 峰值",
			TableWeeklyPeak:      "Weekly 進度",
			TableUsageDelta:      "時段消耗量",
			ExportSuccessMsg:     "歷史用量 CSV 檔案已匯出。",
			ClearConfirmMsg:      "確定要清除本機歷史用量統計記錄嗎？",
			AboutMessage:         "AI Models Usage Monitor v" + AppVersion + "\nAI 模型用量監控\n\n直接從 Windows 工作列監控 AI 程式設計工具的使用限制、每週配額與連續五小時限制。\n\nGitHub: " + GitHubRepoURL,
			SetupTitle:           "安裝 AI Models Usage Monitor v" + AppVersion,
			SetupSubtitle:        "AI 模型用量監控 — Windows 10/11 輕量工作列配額監控工具",
			SetupLangLabel:       "安裝與軟體語言：",
			SetupDirLabel:        "目標安裝資料夾：",
			SetupBrowseBtn:       "瀏覽...",
			SetupOptDesktop:      "在桌面建立快速啟動圖示（桌面捷徑）",
			SetupOptStartMenu:    "在開始功能表建立快速啟動圖示（開始功能表捷徑）",
			SetupOptAutoStart:    "開機自動啟動 AI Models Usage Monitor",
			SetupOptLaunchNow:    "安裝完成後立即啟動",
			SetupBtnInstall:      "立即安裝",
			SetupBtnCancel:       "取消",
			SetupInstalling:      "正在複製程式檔案並註冊解除安裝資訊...",
			SetupSuccessTitle:    "安裝完成",
			SetupSuccessMsg:      "AI Models Usage Monitor v" + AppVersion + " 已成功安裝！\n您可隨時於 Windows 控制台 -> 解除安裝程式中移除本軟體。",
			UninstallTitle:       "解除安裝 AI Models Usage Monitor",
			UninstallConfirm:     "確定要從您的電腦解除安裝 AI Models Usage Monitor v" + AppVersion + " 嗎？",
			UninstallKeepData:    "是否同時刪除本機設定與歷史用量統計資料？",
			UninstallDone:        "AI Models Usage Monitor 已成功解除安裝。",
		}
	case LangJaJP:
		return Texts{
			AppName:              "AI Models Usage Monitor",
			AppDesc:              "Windows タスクバーから AI コーディングツールの使用制限、週間クォータ、連続5時間制限を直接監視します。",
			Weekly:               "Weekly",
			FiveHours:            "5 Hours",
			WeeklyShort:          "週間",
			FiveHoursShort:       "5時間",
			RefreshedNow:         "まもなく更新",
			MenuRefresh:          "今すぐ更新",
			MenuShowTaskbar:      "タスクバーウィンドウを表示",
			MenuShowRefreshTime:  "更新までの残り時間を表示",
			MenuHistory:          "使用量履歴・統計...",
			MenuSettings:         "設定...",
			MenuAbout:            "バージョン情報",
			MenuExit:             "終了",
			FlyoutTitle:          "AI モデル使用量モニター",
			FlyoutUpdatedAt:      "最終更新",
			FlyoutRefreshBtn:     "更新",
			FlyoutHistoryBtn:     "履歴統計",
			FlyoutSettingBtn:     "設定",
			FlyoutNoModels:       "表示するモデルが選択されていません。「設定」から選択してください。",
			WeeklyQuotaLabel:     "Weekly (週間クォータ)",
			FiveHourLabel:        "5 Hours (5時間ローリング制限)",
			SourceAuto:           "ローカル自動検出",
			SourceCustom:         "カスタムソース",
			SourceManual:         "手動キャリブレーション",
			SettingsTitle:        "設定 — AI Models Usage Monitor v" + AppVersion,
			TabModels:            "モデルと表示名",
			TabTaskbar:           "タスクバー外観",
			TabCalibration:       "データ取得・補正",
			TabGeneral:           "一般・バージョン",
			ModelsSectionDesc:    "タスクバーに表示するモデルと順序（左から右へ固定表示）を設定し、表示名を自由にカスタマイズできます：",
			BtnMoveUp:            "↑ 上へ",
			BtnMoveDown:          "↓ 下へ",
			ColShow:              "表示",
			ColOrder:             "順序",
			ColModelName:         "モデル名",
			ColDisplayName:       "表示ラベル",
			ColStatus:            "現在の使用率",
			LblCustomDisplayName: "選択モデルの表示名：",
			BtnApplyName:         "名前を適用",
			BtnResetName:         "初期値に戻す",
			TaskbarMetricsHeader: "タスクバー表示項目",
			OptShowWeekly:        "Weekly（週間クォータ %）を表示",
			OptShowFiveHours:     "5 Hours（連続5時間制限 %）を表示",
			OptShowRefreshTime:   "リセットまでの残り時間を表示",
			OptShowSingleLabel:   "単一モデル時もモデル名を中央に表示",
			OptKeepEnglishLabels: "ラベルを英語表記 (Weekly / 5 Hours) に維持",
			TaskbarFontHeader:    "フォントとプリセット",
			LblPreset:            "スタイルプリセット",
			PresetDefault:        "クラシック標準 (Segoe UI · 10.5pt)",
			PresetLarge:          "ラージ高精細 (Segoe UI · 11.5pt)",
			PresetMonospace:      "等幅コード (Consolas · 10.5pt)",
			PresetDeveloper:      "モダン開発者 (Cascadia Mono · 10pt)",
			PresetCompact:        "コンパクト (Microsoft YaHei UI · 9.5pt)",
			PresetCustom:         "カスタム設定",
			LblFontFamily:        "フォント名",
			LblFontSize:          "フォントサイズ",
			TaskbarLayoutHeader:  "タスクバー位置調整",
			LblHorizontalOffset:  "水平オフセット微調整 (px)",
			LblModelGap:          "複数モデルの間隔 (px)",
			CalibSectionDesc:     "自動取得間隔のカスタマイズ、ローカルログの検出、または現在の使用率の手動補正を行えます：",
			LblAutoFetchSec:      "自動取得間隔 (秒)：",
			BtnApplyInterval:     "間隔を適用",
			LblSelectModel:       "対象モデル",
			LblSourceMode:        "取得モード",
			LblWeeklyUsedPct:     "Weekly 使用率 (%)",
			LblFiveHourUsedPct:   "5 Hours 使用率 (%)",
			LblWeeklyRemHours:    "Weekly 残り時間 (時間)",
			LblFiveHourRemMins:   "5 Hours 残り時間 (分)",
			BtnAutoScanNow:       "今すぐデータを再取得",
			GeneralHeader:        "言語・テーマ・スタートアップ",
			LblLanguage:          "表示言語 (Language)",
			LblThemeMode:         "Windows 11 テーマ設定",
			ThemeSystem:          "システム設定に従う",
			ThemeLight:           "ライトモード (Light)",
			ThemeDark:            "ダークモード (Dark)",
			OptAutoStart:         "Windows 起動時に自動実行する",
			AboutSectionHeader:   "バージョン情報とアップデート",
			LblCurrentVersion:    "現在のバージョン：",
			LblGitHubRepo:        "GitHub リポジトリ：",
			BtnOpenGitHub:        "開く",
			BtnCheckUpdate:       "更新を確認",
			UpdateChecking:       "GitHub から最新バージョンを確認しています...",
			UpdateLatest:         "最新バージョンを使用中です (v" + AppVersion + ")",
			UpdateAvailable:      "新しいバージョンが利用可能です: ",
			UpdateFailed:         "更新の確認に失敗しました: ",
			BtnSaveClose:         "保存して適用",
			SavedToast:           "設定を保存しタスクバーに反映しました",
			HistoryTitle:         "使用量履歴と統計 — AI Models Usage Monitor",
			PeriodByDate:         "日付別 (時間帯)",
			PeriodLast24H:        "過去 24 時間",
			PeriodLast7D:         "過去 7 日間",
			PeriodLast30D:        "過去 30 日間",
			FilterAllModels:      "すべてのモデル",
			BtnPrevDay:           "◀ 前日",
			BtnNextDay:           "翌日 ▶",
			BtnToday:             "今日",
			BtnExportCSV:         "CSV 出力",
			BtnClearHistory:      "履歴クリア",
			StatTotalDelta:       "期間合計消費ポイント",
			StatPeakFiveHour:     "5 Hours ピーク値",
			StatPeakWeekly:       "Weekly ピーク値",
			StatActiveSlots:      "アクティブ時間帯数",
			ChartHourlyTitle:     "時間帯別の AI クォータ消費推移（1時間単位）",
			ChartDailyTitle:      "日別の AI クォータ使用量推移",
			TableTimeSlot:        "日付 / 時間帯",
			TableModel:           "AI モデル",
			TableFiveHourPeak:    "5 Hours ピーク",
			TableWeeklyPeak:      "Weekly 推移",
			TableUsageDelta:      "消費増分",
			ExportSuccessMsg:     "CSV ファイルをエクスポートしました。",
			ClearConfirmMsg:      "使用量履歴データをすべて消去しますか？",
			AboutMessage:         "AI Models Usage Monitor v" + AppVersion + "\n\nWindows タスクバーから AI コーディングツールのクォータと5時間制限を監視します。\nGitHub: " + GitHubRepoURL,
			SetupTitle:           "AI Models Usage Monitor v" + AppVersion + " セットアップ",
			SetupSubtitle:        "Windows 10/11 軽量タスクバー AI クォータ監視ツール",
			SetupLangLabel:       "インストーラーと言語：",
			SetupDirLabel:        "インストール先フォルダ：",
			SetupBrowseBtn:       "参照...",
			SetupOptDesktop:      "デスクトップにショートカットを作成する",
			SetupOptStartMenu:    "スタートメニューにショートカットを作成する",
			SetupOptAutoStart:    "Windows 起動時に自動的に開始する",
			SetupOptLaunchNow:    "完了後にすぐ起動する",
			SetupBtnInstall:      "インストール",
			SetupBtnCancel:       "キャンセル",
			SetupInstalling:      "ファイルを展開しシステムに登録しています...",
			SetupSuccessTitle:    "インストール完了",
			SetupSuccessMsg:      "AI Models Usage Monitor v" + AppVersion + " のインストールが完了しました！\nコントロールパネルからいつでもアンインストールできます。",
			UninstallTitle:       "AI Models Usage Monitor のアンインストール",
			UninstallConfirm:     "AI Models Usage Monitor v" + AppVersion + " をアンインストールしますか？",
			UninstallKeepData:    "設定と使用量履歴データも削除しますか？",
			UninstallDone:        "アンインストールが完了しました。",
		}
	case LangKoKR:
		return Texts{
			AppName:              "AI Models Usage Monitor",
			AppDesc:              "Windows 작업 표시줄에서 AI 코딩 도구의 사용 제한, 주간 할당량 및 연속 5시간 제한을 직접 모니터링합니다.",
			Weekly:               "Weekly",
			FiveHours:            "5 Hours",
			WeeklyShort:          "주간",
			FiveHoursShort:       "5시간",
			RefreshedNow:         "곧 초기화",
			MenuRefresh:          "지금 새로고침",
			MenuShowTaskbar:      "작업 표시줄 모니터 표시",
			MenuShowRefreshTime:  "초기화 남은 시간 표시",
			MenuHistory:          "사용량 기록 통계...",
			MenuSettings:         "설정...",
			MenuAbout:            "프로그램 정보",
			MenuExit:             "종료",
			FlyoutTitle:          "AI 모델 사용량 모니터",
			FlyoutUpdatedAt:      "업데이트",
			FlyoutRefreshBtn:     "새로고침",
			FlyoutHistoryBtn:     "사용 기록",
			FlyoutSettingBtn:     "설정",
			FlyoutNoModels:       "선택된 모델이 없습니다. '설정'에서 표시할 AI 모델을 선택하세요.",
			WeeklyQuotaLabel:     "Weekly (주간 할당량)",
			FiveHourLabel:        "5 Hours (연속 5시간 제한)",
			SourceAuto:           "로컬 자동 감지",
			SourceCustom:         "사용자 지정 소스",
			SourceManual:         "수동 보정 카운트다운",
			SettingsTitle:        "설정 — AI Models Usage Monitor v" + AppVersion,
			TabModels:            "모델 및 표시명",
			TabTaskbar:           "작업 표시줄 모양",
			TabCalibration:       "데이터 및 보정",
			TabGeneral:           "일반 및 정보",
			ModelsSectionDesc:    "작업 표시줄에 나란히 표시할 모델을 선택·정렬하고 사용자 지정 표시 이름을 설정합니다:",
			BtnMoveUp:            "↑ 위로",
			BtnMoveDown:          "↓ 아래로",
			ColShow:              "표시",
			ColOrder:             "순서",
			ColModelName:         "모델 이름",
			ColDisplayName:       "표시 이름",
			ColStatus:            "현재 할당량",
			LblCustomDisplayName: "선택 모델 표시 이름:",
			BtnApplyName:         "이름 적용",
			BtnResetName:         "기본값 복원",
			TaskbarMetricsHeader: "작업 표시줄 표시 항목",
			OptShowWeekly:        "Weekly (주간 할당량 %) 표시",
			OptShowFiveHours:     "5 Hours (연속 5시간 제한 %) 표시",
			OptShowRefreshTime:   "할당량 초기화 남은 시간 표시",
			OptShowSingleLabel:   "단일 모델 표시 시에도 모델 이름 표시 (세로 중앙)",
			OptKeepEnglishLabels: "영문 레이블 유지 (Weekly / 5 Hours)",
			TaskbarFontHeader:    "글꼴 및 프리셋",
			LblPreset:            "스타일 프리셋",
			PresetDefault:        "클래식 기본 (Segoe UI · 10.5pt)",
			PresetLarge:          "선명한 큰 글씨 (Segoe UI · 11.5pt)",
			PresetMonospace:      "고정폭 숫자 정렬 (Consolas · 10.5pt)",
			PresetDeveloper:      "개발자 코딩 스타일 (Cascadia Mono · 10pt)",
			PresetCompact:        "컴팩트 슬림 (Microsoft YaHei UI · 9.5pt)",
			PresetCustom:         "사용자 지정 글꼴",
			LblFontFamily:        "작업 표시줄 글꼴",
			LblFontSize:          "글꼴 크기",
			TaskbarLayoutHeader:  "작업 표시줄 위치 조정",
			LblHorizontalOffset:  "수평 오프셋 미세 조정 (px)",
			LblModelGap:          "모델 간 병렬 간격 (px)",
			CalibSectionDesc:     "자동 가져오기 간격을 설정하고 로컬 로그 스캔 또는 수동 비율 보정을 수행합니다:",
			LblAutoFetchSec:      "자동 가져오기 간격 (초):",
			BtnApplyInterval:     "간격 적용",
			LblSelectModel:       "대상 모델",
			LblSourceMode:        "데이터 모드",
			LblWeeklyUsedPct:     "Weekly 비율 (%)",
			LblFiveHourUsedPct:   "5 Hours 비율 (%)",
			LblWeeklyRemHours:    "Weekly 남은 시간 (시간)",
			LblFiveHourRemMins:   "5 Hours 남은 시간 (분)",
			BtnAutoScanNow:       "지금 데이터 다시 가져오기",
			GeneralHeader:        "언어, 테마 및 시작 설정",
			LblLanguage:          "언어 (Language)",
			LblThemeMode:         "Windows 11 테마",
			ThemeSystem:          "Windows 시스템 설정 따름",
			ThemeLight:           "라이트 모드 (Light)",
			ThemeDark:            "다크 모드 (Dark)",
			OptAutoStart:         "Windows 시작 시 자동 실행",
			AboutSectionHeader:   "버전 정보 및 업데이트",
			LblCurrentVersion:    "현재 버전:",
			LblGitHubRepo:        "GitHub 저장소:",
			BtnOpenGitHub:        "열기",
			BtnCheckUpdate:       "업데이트 확인",
			UpdateChecking:       "GitHub에서 최신 버전을 확인하는 중...",
			UpdateLatest:         "최신 버전을 사용 중입니다 (v" + AppVersion + ")",
			UpdateAvailable:      "새 버전 사용 가능: ",
			UpdateFailed:         "업데이트 확인 실패: ",
			BtnSaveClose:         "저장 및 적용",
			SavedToast:           "설정이 저장되어 작업 표시줄에 적용되었습니다",
			HistoryTitle:         "사용량 기록 통계 — AI Models Usage Monitor",
			PeriodByDate:         "날짜별 (24시간 구간)",
			PeriodLast24H:        "최근 24시간",
			PeriodLast7D:         "최근 7일",
			PeriodLast30D:        "최근 30일",
			FilterAllModels:      "모든 모델",
			BtnPrevDay:           "◀ 이전 날",
			BtnNextDay:           "다음 날 ▶",
			BtnToday:             "오늘",
			BtnExportCSV:         "CSV 내보내기",
			BtnClearHistory:      "기록 초기화",
			StatTotalDelta:       "기간 누적 사용량",
			StatPeakFiveHour:     "5 Hours 최고치",
			StatPeakWeekly:       "Weekly 최고치",
			StatActiveSlots:      "활성 시간대 수",
			ChartHourlyTitle:     "시간대별 AI 할당량 사용 추이 (시간 단위)",
			ChartDailyTitle:      "일별 AI 할당량 사용 추이",
			TableTimeSlot:        "날짜 / 시간대",
			TableModel:           "AI 모델",
			TableFiveHourPeak:    "5 Hours 최고",
			TableWeeklyPeak:      "Weekly 진행률",
			TableUsageDelta:      "사용 증분",
			ExportSuccessMsg:     "사용량 기록 CSV 파일을 내보냈습니다.",
			ClearConfirmMsg:      "로컬 사용량 통계 기록을 모두 초기화하시겠습니까?",
			AboutMessage:         "AI Models Usage Monitor v" + AppVersion + "\n\nWindows 작업 표시줄에서 AI 코딩 도구 할당량을 직접 모니터링합니다.\nGitHub: " + GitHubRepoURL,
			SetupTitle:           "AI Models Usage Monitor v" + AppVersion + " 설치",
			SetupSubtitle:        "Windows 10/11 경량 작업 표시줄 AI 할당량 모니터",
			SetupLangLabel:       "설치 및 프로그램 언어:",
			SetupDirLabel:        "설치 폴더 위치:",
			SetupBrowseBtn:       "찾아보기...",
			SetupOptDesktop:      "바탕 화면에 바로 가기 아이콘 만들기",
			SetupOptStartMenu:    "시작 메뉴에 바로 가기 아이콘 만들기",
			SetupOptAutoStart:    "Windows 시작 시 자동 실행",
			SetupOptLaunchNow:    "설치 완료 후 즉시 실행",
			SetupBtnInstall:      "설치",
			SetupBtnCancel:       "취소",
			SetupInstalling:      "프로그램 파일을 복사하고 제거 정보를 등록하는 중...",
			SetupSuccessTitle:    "설치 완료",
			SetupSuccessMsg:      "AI Models Usage Monitor v" + AppVersion + "이 성공적으로 설치되었습니다!\n제어판 -> 프로그램 제거에서 언제든지 삭제할 수 있습니다.",
			UninstallTitle:       "AI Models Usage Monitor 제거",
			UninstallConfirm:     "컴퓨터에서 AI Models Usage Monitor v" + AppVersion + "을 제거하시겠습니까?",
			UninstallKeepData:    "로컬 설정 및 사용량 기록 데이터도 함께 삭제하시겠습니까?",
			UninstallDone:        "AI Models Usage Monitor가 성공적으로 제거되었습니다.",
		}
	default: // LangEnUS (Default)
		return Texts{
			AppName:              "AI Models Usage Monitor",
			AppDesc:              "Monitor AI coding tools usage limits, weekly quotas, and rolling five-hour limits directly from your Windows taskbar.",
			Weekly:               "Weekly",
			FiveHours:            "5 Hours",
			WeeklyShort:          "Weekly",
			FiveHoursShort:       "5 Hours",
			RefreshedNow:         "Refreshing soon",
			MenuRefresh:          "Refresh Quotas Now",
			MenuShowTaskbar:      "Show Taskbar Monitor",
			MenuShowRefreshTime:  "Show Refresh Countdown on Taskbar",
			MenuHistory:          "Usage History & Statistics...",
			MenuSettings:         "Settings...",
			MenuAbout:            "About AI Models Usage Monitor",
			MenuExit:             "Exit",
			FlyoutTitle:          "AI Models Usage Monitor",
			FlyoutUpdatedAt:      "Updated",
			FlyoutRefreshBtn:     "Refresh",
			FlyoutHistoryBtn:     "History",
			FlyoutSettingBtn:     "Settings",
			FlyoutNoModels:       "No models selected. Enable at least one model in Settings.",
			WeeklyQuotaLabel:     "Weekly Quota",
			FiveHourLabel:        "5 Hours Rolling Limit",
			SourceAuto:           "Auto Local Discovery",
			SourceCustom:         "Custom Source",
			SourceManual:         "Calibrated Countdown",
			SettingsTitle:        "Settings — AI Models Usage Monitor v" + AppVersion,
			TabModels:            "Models & Naming",
			TabTaskbar:           "Taskbar Style",
			TabCalibration:       "Data & Interval",
			TabGeneral:           "General & About",
			ModelsSectionDesc:    "Select models to monitor side-by-side left-to-right (no carousel), adjust order, and customize any model's taskbar display name:",
			BtnMoveUp:            "↑ Move Up",
			BtnMoveDown:          "↓ Move Down",
			ColShow:              "Show",
			ColOrder:             "Order",
			ColModelName:         "Model",
			ColDisplayName:       "Taskbar Name",
			ColStatus:            "Current Quota",
			LblCustomDisplayName: "Custom Display Name:",
			BtnApplyName:         "Apply Name",
			BtnResetName:         "Reset Default",
			TaskbarMetricsHeader: "Taskbar Visible Metrics",
			OptShowWeekly:        "Show Weekly quota percentage",
			OptShowFiveHours:     "Show 5 Hours rolling limit percentage",
			OptShowRefreshTime:   "Show refresh remaining time countdown",
			OptShowSingleLabel:   "Show model display name when a single model is active (vertically centered)",
			OptKeepEnglishLabels: "Keep English metric labels (Weekly / 5 Hours)",
			TaskbarFontHeader:    "Taskbar Font & Style Presets",
			LblPreset:            "Style Preset",
			PresetDefault:        "Classic Clean (Segoe UI · 10.5pt · Default)",
			PresetLarge:          "Modern Large HD (Segoe UI · 11.5pt)",
			PresetMonospace:      "Crisp Monospace (Consolas · 10.5pt)",
			PresetDeveloper:      "Developer Code (Cascadia Mono · 10pt)",
			PresetCompact:        "Compact Minimal (Microsoft YaHei UI · 9.5pt)",
			PresetCustom:         "Custom Typography",
			LblFontFamily:        "Font Family",
			LblFontSize:          "Font Size",
			TaskbarLayoutHeader:  "Taskbar Position Adjustment",
			LblHorizontalOffset:  "Horizontal Offset (px)",
			LblModelGap:          "Side-by-Side Model Gap (px)",
			CalibSectionDesc:     "Customize auto-fetch interval, scan local session logs, or calibrate current percentage and reset countdown:",
			LblAutoFetchSec:      "Auto-Fetch Interval (sec):",
			BtnApplyInterval:     "Apply Interval",
			LblSelectModel:       "Target Model",
			LblSourceMode:        "Source Mode",
			LblWeeklyUsedPct:     "Weekly Percentage (%)",
			LblFiveHourUsedPct:   "5 Hours Percentage (%)",
			LblWeeklyRemHours:    "Weekly Remaining Hours",
			LblFiveHourRemMins:   "5 Hours Remaining Minutes",
			BtnAutoScanNow:       "Fetch & Rescan Now",
			GeneralHeader:        "Language, Theme & Startup",
			LblLanguage:          "Display Language",
			LblThemeMode:         "Windows 11 Theme",
			ThemeSystem:          "Follow Windows System",
			ThemeLight:           "Light Theme",
			ThemeDark:            "Dark Theme",
			OptAutoStart:         "Launch AI Models Usage Monitor at Windows startup",
			AboutSectionHeader:   "Version & Updates",
			LblCurrentVersion:    "Current Version:",
			LblGitHubRepo:        "GitHub Project:",
			BtnOpenGitHub:        "Open GitHub",
			BtnCheckUpdate:       "Check for Updates",
			UpdateChecking:       "Checking GitHub for the latest release...",
			UpdateLatest:         "You are running the latest version (v" + AppVersion + ").",
			UpdateAvailable:      "New version available: ",
			UpdateFailed:         "Update check failed: ",
			BtnSaveClose:         "Save & Apply",
			SavedToast:           "Settings saved and applied to taskbar",
			HistoryTitle:         "Usage History & Statistics — AI Models Usage Monitor",
			PeriodByDate:         "By Date (24h Slots)",
			PeriodLast24H:        "Last 24 Hours",
			PeriodLast7D:         "Last 7 Days",
			PeriodLast30D:        "Last 30 Days",
			FilterAllModels:      "All Models",
			BtnPrevDay:           "◀ Prev Day",
			BtnNextDay:           "Next Day ▶",
			BtnToday:             "Today",
			BtnExportCSV:         "Export CSV",
			BtnClearHistory:      "Reset History",
			StatTotalDelta:       "Total Period Usage",
			StatPeakFiveHour:     "Peak 5 Hours %",
			StatPeakWeekly:       "Peak Weekly %",
			StatActiveSlots:      "Active Time Slots",
			ChartHourlyTitle:     "Hourly AI Quota Usage Distribution",
			ChartDailyTitle:      "Daily AI Quota Usage Trend",
			TableTimeSlot:        "Date / Time Slot",
			TableModel:           "AI Model",
			TableFiveHourPeak:    "5 Hours Peak",
			TableWeeklyPeak:      "Weekly Level",
			TableUsageDelta:      "Usage Delta",
			ExportSuccessMsg:     "Historical usage CSV exported successfully.",
			ClearConfirmMsg:      "Clear all stored historical usage statistics?",
			AboutMessage:         "AI Models Usage Monitor v" + AppVersion + "\n\nMonitor AI coding tools usage limits, weekly quotas, and rolling five-hour limits directly from your Windows taskbar.\n\nGitHub: " + GitHubRepoURL,
			SetupTitle:           "AI Models Usage Monitor v" + AppVersion + " Setup",
			SetupSubtitle:        "Lightweight Windows 10/11 Taskbar AI Coding Quota Monitor",
			SetupLangLabel:       "Language:",
			SetupDirLabel:        "Destination Folder:",
			SetupBrowseBtn:       "Browse...",
			SetupOptDesktop:      "Create a desktop quick-launch icon (Desktop Shortcut)",
			SetupOptStartMenu:    "Create a Start Menu quick-launch icon (Start Menu Shortcut)",
			SetupOptAutoStart:    "Launch automatically at Windows startup",
			SetupOptLaunchNow:    "Run AI Models Usage Monitor now",
			SetupBtnInstall:      "Install Now",
			SetupBtnCancel:       "Cancel",
			SetupInstalling:      "Installing application files and registering uninstaller...",
			SetupSuccessTitle:    "Setup Complete",
			SetupSuccessMsg:      "AI Models Usage Monitor v" + AppVersion + " has been installed!\nYou can uninstall it anytime from Windows Control Panel -> Programs and Features.",
			UninstallTitle:       "Uninstall AI Models Usage Monitor",
			UninstallConfirm:     "Are you sure you want to uninstall AI Models Usage Monitor v" + AppVersion + "?",
			UninstallKeepData:    "Also remove local settings and historical usage statistics?",
			UninstallDone:        "AI Models Usage Monitor has been uninstalled successfully.",
		}
	}
}

func FormatRefreshSentence(lang string, rem time.Duration) string {
	if rem <= 0 {
		return T(lang).RefreshedNow
	}
	totalMins := int(rem.Minutes())
	days := totalMins / (60 * 24)
	hours := (totalMins % (60 * 24)) / 60
	mins := totalMins % 60

	switch NormalizeLang(lang) {
	case LangZhCN:
		if days > 0 {
			return fmt.Sprintf("将在 %d 天 %d 小时后完全刷新 (it will fully refresh in %d days, %d hours.)", days, hours, days, hours)
		}
		return fmt.Sprintf("将在 %d 小时 %d 分钟后完全刷新", hours, mins)
	case LangZhTW:
		if days > 0 {
			return fmt.Sprintf("將在 %d 天 %d 小時後完全重置", days, hours)
		}
		return fmt.Sprintf("將在 %d 小時 %d 分鐘後完全重置", hours, mins)
	case LangJaJP:
		if days > 0 {
			return fmt.Sprintf("%d日 %d時間後に完全にリセットされます", days, hours)
		}
		return fmt.Sprintf("%d時間 %d分後に完全にリセットされます", hours, mins)
	case LangKoKR:
		if days > 0 {
			return fmt.Sprintf("%d일 %d시간 후에 완전히 초기화됩니다", days, hours)
		}
		return fmt.Sprintf("%d시간 %d분 후에 완전히 초기화됩니다", hours, mins)
	default:
		if days > 0 {
			dWord := "days"
			if days == 1 {
				dWord = "day"
			}
			hWord := "hours"
			if hours == 1 {
				hWord = "hour"
			}
			return fmt.Sprintf("it will fully refresh in %d %s, %d %s.", days, dWord, hours, hWord)
		}
		hWord := "hours"
		if hours == 1 {
			hWord = "hour"
		}
		mWord := "minutes"
		if mins == 1 {
			mWord = "minute"
		}
		if hours > 0 {
			return fmt.Sprintf("it will fully refresh in %d %s, %d %s.", hours, hWord, mins, mWord)
		}
		return fmt.Sprintf("it will fully refresh in %d %s.", mins, mWord)
	}
}

func FormatRefreshEnglishExact(rem time.Duration) string {
	return FormatRefreshSentence(LangEnUS, rem)
}

func FormatRefreshCompact(lang string, rem time.Duration) string {
	if rem <= 0 {
		return "0m"
	}
	// Use floor to whole minutes (matching Antigravity's JS UI Math.floor calculation)
	totalMins := int(rem.Minutes())
	days := totalMins / (60 * 24)
	hours := (totalMins % (60 * 24)) / 60
	mins := totalMins % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm", mins)
}

func FormatBucketRefreshSentence(lang string, hasReset bool, rem time.Duration) string {
	if !hasReset || rem <= 0 {
		switch NormalizeLang(lang) {
		case LangZhCN:
			return "当前满额（暂无重置倒计时）"
		case LangZhTW:
			return "目前滿額（暫無重置倒數）"
		case LangJaJP:
			return "現在フル枠（リセット待機なし）"
		case LangKoKR:
			return "현재 최대 할당량 (초기화 대기 없음)"
		default:
			return "Full quota (no reset pending)."
		}
	}
	return FormatRefreshSentence(lang, rem)
}

// NotConnectedText 未连接真实数据源时的简短状态
func NotConnectedText(lang string) string {
	switch NormalizeLang(lang) {
	case LangZhCN:
		return "未连接数据源"
	case LangZhTW:
		return "未連接資料來源"
	case LangJaJP:
		return "データ未接続"
	case LangKoKR:
		return "데이터 미연결"
	default:
		return "Not connected"
	}
}

// NotConnectedHint 未连接时的操作指引
func NotConnectedHint(lang string) string {
	switch NormalizeLang(lang) {
	case LangZhCN:
		return "请在 设置 → 数据源与校准 中安装并登录官方 Antigravity CLI (agy)，或切换为手动校准。"
	case LangZhTW:
		return "請於 設定 → 資料來源與校準 安裝並登入官方 Antigravity CLI (agy)，或切換為手動校準。"
	case LangJaJP:
		return "設定 → データ取得・補正 で公式 Antigravity CLI (agy) をインストール・ログインするか、手動補正に切り替えてください。"
	case LangKoKR:
		return "설정 → 데이터 및 보정에서 공식 Antigravity CLI (agy)를 설치·로그인하거나 수동 보정으로 전환하세요."
	default:
		return "Install & sign in to the official Antigravity CLI (agy) in Settings → Data & Interval, or switch to manual calibration."
	}
}

// InstallAgyButtonText 一键安装官方 CLI 按钮文本
func InstallAgyButtonText(lang string) string {
	switch NormalizeLang(lang) {
	case LangZhCN:
		return "安装 / 登录官方 Antigravity CLI"
	case LangZhTW:
		return "安裝 / 登入官方 Antigravity CLI"
	case LangJaJP:
		return "公式 Antigravity CLI をインストール / ログイン"
	case LangKoKR:
		return "공식 Antigravity CLI 설치 / 로그인"
	default:
		return "Install / Sign in Antigravity CLI"
	}
}

func FormatBucketRefreshCompact(lang string, hasReset bool, rem time.Duration) string {
	if !hasReset || rem <= 0 {
		return ""
	}
	return FormatRefreshCompact(lang, rem)
}
