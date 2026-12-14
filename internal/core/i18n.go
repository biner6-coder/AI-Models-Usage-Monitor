package core

import (
	"fmt"
	"strings"
	"time"
)

const (
	LangZhCN = "zh-CN"
	LangZhTW = "zh-TW"
	LangEnUS = "en-US"
	LangJaJP = "ja-JP"
	LangKoKR = "ko-KR"
)

type LangOption struct {
	Code  string
	Label string
}

var SupportedLanguages = []LangOption{
	{Code: LangZhCN, Label: "简体中文"},
	{Code: LangZhTW, Label: "繁體中文"},
	{Code: LangEnUS, Label: "English"},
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
	WeeklyResetPrefix string
	FiveHrResetPrefix string
	SourceAuto       string
	SourceCustom     string
	SourceManual     string

	// Settings Window
	SettingsTitle          string
	TabModels              string
	TabTaskbar             string
	TabCalibration         string
	TabGeneral             string
	ModelsSectionDesc      string
	BtnMoveUp              string
	BtnMoveDown            string
	ColShow                string
	ColOrder               string
	ColModelName           string
	ColPlatform            string
	ColStatus              string
	EnabledText            string
	DisabledText           string
	TaskbarMetricsHeader   string
	OptShowWeekly          string
	OptShowFiveHours       string
	OptShowRefreshTime     string
	OptShowSingleLabel     string
	OptKeepEnglishLabels   string
	TaskbarLayoutHeader    string
	OptTrafficMonitorCoex  string
	LblHorizontalOffset    string
	LblModelGap            string
	LblWarnThreshold       string
	LblCritThreshold       string
	CalibSectionDesc       string
	LblSelectModel         string
	LblSourceMode          string
	LblWeeklyUsedPct       string
	LblFiveHourUsedPct     string
	LblWeeklyRemHours      string
	LblFiveHourRemMins     string
	LblCustomPath          string
	BtnApplyCalib          string
	BtnAutoScanNow         string
	GeneralHeader          string
	LblThemeMode           string
	ThemeSystem            string
	ThemeLight             string
	ThemeDark              string
	LblLanguage            string
	LblRefreshSec          string
	OptAutoStart           string
	BtnSaveClose           string
	SavedToast             string

	// History Window
	HistoryTitle       string
	PeriodByDate       string
	PeriodLast24H      string
	PeriodLast7D       string
	PeriodLast30D      string
	FilterAllModels    string
	BtnPrevDay         string
	BtnNextDay         string
	BtnToday           string
	BtnExportCSV       string
	BtnClearHistory    string
	StatTotalDelta     string
	StatPeakFiveHour   string
	StatPeakWeekly     string
	StatActiveSlots    string
	ChartHourlyTitle   string
	ChartDailyTitle    string
	TableTimeSlot      string
	TableModel         string
	TableFiveHourPeak  string
	TableWeeklyPeak    string
	TableUsageDelta    string
	ExportSuccessMsg   string
	ClearConfirmMsg    string

	// About
	AboutMessage string

	// Installer & Uninstaller
	SetupTitle           string
	SetupSubtitle        string
	SetupLangLabel       string
	SetupDirLabel        string
	SetupBrowseBtn       string
	SetupOptDesktop      string
	SetupOptStartMenu    string
	SetupOptLaunchNow    string
	SetupBtnInstall      string
	SetupBtnCancel       string
	SetupInstalling      string
	SetupSuccessTitle    string
	SetupSuccessMsg      string
	UninstallTitle       string
	UninstallConfirm     string
	UninstallKeepData    string
	UninstallDone        string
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
	case strings.HasPrefix(c, "en"):
		return LangEnUS
	default:
		return LangEnUS
	}
}

func T(lang string) Texts {
	switch NormalizeLang(lang) {
	case LangZhCN:
		return Texts{
			AppName:                "AI 模型用量监控 (AI Models Usage Monitor)",
			AppDesc:                "直接从你的 Windows 任务栏监控 AI 编程工具的使用限制、每周配额和连续五小时限制。",
			Weekly:                 "Weekly",
			FiveHours:              "5 Hours",
			WeeklyShort:            "每周",
			FiveHoursShort:         "5小时",
			RefreshedNow:           "即将刷新",
			MenuRefresh:            "立即刷新额度",
			MenuShowTaskbar:        "显示任务栏监控窗口",
			MenuShowRefreshTime:    "任务栏显示刷新剩余时间",
			MenuHistory:            "历史用量统计...",
			MenuSettings:           "设置...",
			MenuAbout:              "关于 AI Models Usage Monitor",
			MenuExit:               "退出",
			FlyoutTitle:            "AI 模型用量监控",
			FlyoutUpdatedAt:        "更新于",
			FlyoutRefreshBtn:       "刷新",
			FlyoutHistoryBtn:       "历史统计",
			FlyoutSettingBtn:       "设置",
			FlyoutNoModels:         "未勾选任何模型，请在“设置”中勾选要显示的 AI 模型。",
			WeeklyQuotaLabel:       "Weekly 每周配额",
			FiveHourLabel:          "5 Hours 连续五小时限制",
			WeeklyResetPrefix:      "每周配额：",
			FiveHrResetPrefix:      "5小时窗口：",
			SourceAuto:             "本地自动感知",
			SourceCustom:           "自定义数据源",
			SourceManual:           "手动校准倒计时",
			SettingsTitle:          "设置 — AI 模型用量监控",
			TabModels:              "模型与排序",
			TabTaskbar:             "任务栏显示",
			TabCalibration:         "数据源与校准",
			TabGeneral:             "外观与语言",
			ModelsSectionDesc:      "勾选要在任务栏监控的 AI 模型，选中一行可调整从左到右的并排显示顺序（固定直显，不轮播）：",
			BtnMoveUp:              "↑ 上移顺序",
			BtnMoveDown:            "↓ 下移顺序",
			ColShow:                "显示",
			ColOrder:               "顺序",
			ColModelName:           "模型名称",
			ColPlatform:            "所属平台",
			ColStatus:              "当前配额",
			EnabledText:            "已显示",
			DisabledText:           "已隐藏",
			TaskbarMetricsHeader:   "任务栏显示项勾选",
			OptShowWeekly:          "显示 Weekly（每周配额百分比）",
			OptShowFiveHours:       "显示 5 Hours（连续五小时限制百分比）",
			OptShowRefreshTime:     "显示配额刷新剩余时间（Refresh Countdown）",
			OptShowSingleLabel:     "仅显示单个模型时也展示模型简称",
			OptKeepEnglishLabels:   "任务栏指标保持英文标签 (Weekly / 5 Hours)",
			TaskbarLayoutHeader:    "任务栏位置与 TrafficMonitor 共存微调",
			OptTrafficMonitorCoex:  "自动探测 TrafficMonitor 任务栏窗口并停靠在其左侧",
			LblHorizontalOffset:    "水平偏移微调 (px)",
			LblModelGap:            "多模型并排间距 (px)",
			LblWarnThreshold:       "黄色预警阈值 (%)",
			LblCritThreshold:       "红色临界阈值 (%)",
			CalibSectionDesc:       "自动扫描本地 ChatGPT Codex (~/.codex) 与 Gemini Antigravity 会话日志；也可手动校准当前百分比与刷新倒计时：",
			LblSelectModel:         "当前配置模型",
			LblSourceMode:          "数据获取模式",
			LblWeeklyUsedPct:       "Weekly 当前百分比 (%)",
			LblFiveHourUsedPct:     "5 Hours 当前百分比 (%)",
			LblWeeklyRemHours:      "Weekly 刷新剩余小时数",
			LblFiveHourRemMins:     "5 Hours 刷新剩余分钟数",
			LblCustomPath:          "自定义日志/JSON路径",
			BtnApplyCalib:          "应用校准并记录快照",
			BtnAutoScanNow:         "立即重新扫描本地日志",
			GeneralHeader:          "主题、多语言与系统启动",
			LblThemeMode:           "Windows 11 主题适配",
			ThemeSystem:            "跟随 Windows 系统",
			ThemeLight:             "浅色主题 (Light)",
			ThemeDark:              "深色主题 (Dark)",
			LblLanguage:            "界面语言 (Language)",
			LblRefreshSec:          "自动刷新间隔 (秒)",
			OptAutoStart:           "开机自动启动 AI Models Usage Monitor",
			BtnSaveClose:           "保存并生效",
			SavedToast:             "设置已保存并实时更新至任务栏",
			HistoryTitle:           "历史用量统计 — AI Models Usage Monitor",
			PeriodByDate:           "按日期 (24小时时段)",
			PeriodLast24H:          "最近 24 小时",
			PeriodLast7D:           "最近 7 天",
			PeriodLast30D:          "最近 30 天",
			FilterAllModels:        "全部模型",
			BtnPrevDay:             "◀ 前一天",
			BtnNextDay:             "后一天 ▶",
			BtnToday:               "今天",
			BtnExportCSV:           "导出 CSV",
			BtnClearHistory:        "重置统计",
			StatTotalDelta:         "区间累计消耗点数",
			StatPeakFiveHour:       "5 Hours 最高峰值",
			StatPeakWeekly:         "Weekly 最高峰值",
			StatActiveSlots:        "活跃编程时段数",
			ChartHourlyTitle:       "分时段 AI 额度消耗趋势（按小时统计）",
			ChartDailyTitle:        "每日 AI 额度使用量统计趋势",
			TableTimeSlot:          "日期 / 时间段",
			TableModel:             "AI 模型",
			TableFiveHourPeak:      "5 Hours 峰值",
			TableWeeklyPeak:        "Weekly 进度",
			TableUsageDelta:        "时段消耗量",
			ExportSuccessMsg:       "历史用量 CSV 文件已导出至桌面或数据目录。",
			ClearConfirmMsg:        "确定要清空本地历史用量统计记录吗？",
			AboutMessage:           "AI Models Usage Monitor v0.1\nAI 模型用量监控\n\n直接从你的 Windows 任务栏监控 AI 编程工具的使用限制、每周配额和连续五小时限制。\n\n支持与 TrafficMonitor 无缝共存。\nGitHub: github.com/biner6-coder/AI-Models-Usage-Monitor",
			SetupTitle:             "安装 AI Models Usage Monitor v0.1",
			SetupSubtitle:          "AI 模型用量监控 — Windows 10/11 轻量任务栏监控工具",
			SetupLangLabel:         "安装与软件语言：",
			SetupDirLabel:          "目标安装目录：",
			SetupBrowseBtn:         "浏览...",
			SetupOptDesktop:        "在桌面生成快速启动图标（桌面快捷方式）",
			SetupOptStartMenu:      "在开始菜单建立快速启动图标（程序组快捷方式）",
			SetupOptLaunchNow:      "安装完成后立即启动 AI Models Usage Monitor",
			SetupBtnInstall:        "立即安装",
			SetupBtnCancel:         "取消",
			SetupInstalling:        "正在复制程序文件并注册系统卸载项...",
			SetupSuccessTitle:      "安装完成",
			SetupSuccessMsg:        "AI Models Usage Monitor v0.1 已成功安装！\n您随时可以在 Windows 控制面板 -> 卸载程序中卸载本软件。",
			UninstallTitle:         "卸载 AI Models Usage Monitor",
			UninstallConfirm:       "确定要从您的电脑卸载 AI Models Usage Monitor v0.1 吗？",
			UninstallKeepData:      "是否同时删除本地配置与历史用量统计数据？",
			UninstallDone:          "AI Models Usage Monitor 已成功卸载。",
		}
	case LangZhTW:
		return Texts{
			AppName:                "AI 模型用量監控 (AI Models Usage Monitor)",
			AppDesc:                "直接從你的 Windows 工作列監控 AI 程式設計工具的使用限制、每週配額與連續五小時限制。",
			Weekly:                 "Weekly",
			FiveHours:              "5 Hours",
			WeeklyShort:            "每週",
			FiveHoursShort:         "5小時",
			RefreshedNow:           "即將重置",
			MenuRefresh:            "立即重新整理額度",
			MenuShowTaskbar:        "顯示工作列監控視窗",
			MenuShowRefreshTime:    "工作列顯示重置剩餘時間",
			MenuHistory:            "歷史用量統計...",
			MenuSettings:           "設定...",
			MenuAbout:              "關於 AI Models Usage Monitor",
			MenuExit:               "結束",
			FlyoutTitle:            "AI 模型用量監控",
			FlyoutUpdatedAt:        "更新於",
			FlyoutRefreshBtn:       "重新整理",
			FlyoutHistoryBtn:       "歷史統計",
			FlyoutSettingBtn:       "設定",
			FlyoutNoModels:         "尚未勾選任何模型，請在「設定」中勾選要顯示的 AI 模型。",
			WeeklyQuotaLabel:       "Weekly 每週配額",
			FiveHourLabel:          "5 Hours 連續五小時限制",
			WeeklyResetPrefix:      "每週配額：",
			FiveHrResetPrefix:      "5小時視窗：",
			SourceAuto:             "本機自動偵測",
			SourceCustom:           "自訂資料來源",
			SourceManual:           "手動校準倒數",
			SettingsTitle:          "設定 — AI 模型用量監控",
			TabModels:              "模型與排序",
			TabTaskbar:             "工作列顯示",
			TabCalibration:         "資料來源與校準",
			TabGeneral:             "外觀與語言",
			ModelsSectionDesc:      "勾選要在工作列監控的 AI 模型，選取一列可調整由左至右並排顯示順序（固定直顯，不輪播）：",
			BtnMoveUp:              "↑ 上移順序",
			BtnMoveDown:            "↓ 下移順序",
			ColShow:                "顯示",
			ColOrder:               "順序",
			ColModelName:           "模型名稱",
			ColPlatform:            "所屬平台",
			ColStatus:              "目前配額",
			EnabledText:            "已顯示",
			DisabledText:           "已隱藏",
			TaskbarMetricsHeader:   "工作列顯示項目勾選",
			OptShowWeekly:          "顯示 Weekly（每週配額百分比）",
			OptShowFiveHours:       "顯示 5 Hours（連續五小時限制百分比）",
			OptShowRefreshTime:     "顯示配額重置剩餘時間（Refresh Countdown）",
			OptShowSingleLabel:     "僅顯示單一模型時亦顯示模型簡稱",
			OptKeepEnglishLabels:   "工作列指標保持英文標籤 (Weekly / 5 Hours)",
			TaskbarLayoutHeader:    "工作列位置與 TrafficMonitor 共存微調",
			OptTrafficMonitorCoex:  "自動偵測 TrafficMonitor 工作列視窗並停靠於其左側",
			LblHorizontalOffset:    "水平偏移微調 (px)",
			LblModelGap:            "多模型並排間距 (px)",
			LblWarnThreshold:       "黃色預警閾值 (%)",
			LblCritThreshold:       "紅色臨界閾值 (%)",
			CalibSectionDesc:       "自動掃描本機 ChatGPT Codex (~/.codex) 與 Gemini Antigravity 記錄；亦可手動校準百分比與倒數：",
			LblSelectModel:         "目前設定模型",
			LblSourceMode:          "資料取得模式",
			LblWeeklyUsedPct:       "Weekly 目前百分比 (%)",
			LblFiveHourUsedPct:     "5 Hours 目前百分比 (%)",
			LblWeeklyRemHours:      "Weekly 重置剩餘小時數",
			LblFiveHourRemMins:     "5 Hours 重置剩餘分鐘數",
			LblCustomPath:          "自訂記錄/JSON路徑",
			BtnApplyCalib:          "套用校準並記錄快照",
			BtnAutoScanNow:         "立即重新掃描本機記錄",
			GeneralHeader:          "主題、多語言與系統啟動",
			LblThemeMode:           "Windows 11 主題適配",
			ThemeSystem:            "跟隨 Windows 系統",
			ThemeLight:             "淺色主題 (Light)",
			ThemeDark:              "深色主題 (Dark)",
			LblLanguage:            "介面語言 (Language)",
			LblRefreshSec:          "自動重新整理間隔 (秒)",
			OptAutoStart:           "開機自動啟動 AI Models Usage Monitor",
			BtnSaveClose:           "儲存並套用",
			SavedToast:             "設定已儲存並即時更新至工作列",
			HistoryTitle:           "歷史用量統計 — AI Models Usage Monitor",
			PeriodByDate:           "依日期 (24小時時段)",
			PeriodLast24H:          "最近 24 小時",
			PeriodLast7D:           "最近 7 天",
			PeriodLast30D:          "最近 30 天",
			FilterAllModels:        "全部模型",
			BtnPrevDay:             "◀ 前一天",
			BtnNextDay:             "後一天 ▶",
			BtnToday:               "今天",
			BtnExportCSV:           "匯出 CSV",
			BtnClearHistory:        "重置統計",
			StatTotalDelta:         "區間累計消耗點數",
			StatPeakFiveHour:       "5 Hours 最高峰值",
			StatPeakWeekly:         "Weekly 最高峰值",
			StatActiveSlots:        "活躍開發時段數",
			ChartHourlyTitle:       "分時段 AI 額度消耗趨勢（依小時統計）",
			ChartDailyTitle:        "每日 AI 額度使用量統計趨勢",
			TableTimeSlot:          "日期 / 時間段",
			TableModel:             "AI 模型",
			TableFiveHourPeak:      "5 Hours 峰值",
			TableWeeklyPeak:        "Weekly 進度",
			TableUsageDelta:        "時段消耗量",
			ExportSuccessMsg:       "歷史用量 CSV 檔案已匯出。",
			ClearConfirmMsg:        "確定要清除本機歷史用量統計記錄嗎？",
			AboutMessage:           "AI Models Usage Monitor v0.1\nAI 模型用量監控\n\n直接從 Windows 工作列監控 AI 程式設計工具的使用限制、每週配額與連續五小時限制。\n\nGitHub: github.com/biner6-coder/AI-Models-Usage-Monitor",
			SetupTitle:             "安裝 AI Models Usage Monitor v0.1",
			SetupSubtitle:          "AI 模型用量監控 — Windows 10/11 輕量工作列監控工具",
			SetupLangLabel:         "安裝與軟體語言：",
			SetupDirLabel:          "目標安裝資料夾：",
			SetupBrowseBtn:         "瀏覽...",
			SetupOptDesktop:        "在桌面建立快速啟動圖示（桌面捷徑）",
			SetupOptStartMenu:      "在開始功能表建立快速啟動圖示（開始功能表捷徑）",
			SetupOptLaunchNow:      "安裝完成後立即啟動 AI Models Usage Monitor",
			SetupBtnInstall:        "立即安裝",
			SetupBtnCancel:         "取消",
			SetupInstalling:        "正在複製程式檔案並註冊系統解除安裝項目...",
			SetupSuccessTitle:      "安裝完成",
			SetupSuccessMsg:        "AI Models Usage Monitor v0.1 已成功安裝！\n您可隨時於 Windows 控制台 -> 解除安裝程式中移除本軟體。",
			UninstallTitle:         "解除安裝 AI Models Usage Monitor",
			UninstallConfirm:       "確定要從您的電腦解除安裝 AI Models Usage Monitor v0.1 嗎？",
			UninstallKeepData:      "是否同時刪除本機設定與歷史用量統計資料？",
			UninstallDone:          "AI Models Usage Monitor 已成功解除安裝。",
		}
	case LangJaJP:
		return Texts{
			AppName:                "AI Models Usage Monitor",
			AppDesc:                "Windows タスクバーから AI コーディングツールの使用制限、週間クォータ、連続5時間制限を直接監視します。",
			Weekly:                 "Weekly",
			FiveHours:              "5 Hours",
			WeeklyShort:            "週間",
			FiveHoursShort:         "5時間",
			RefreshedNow:           "まもなく更新",
			MenuRefresh:            "今すぐ更新",
			MenuShowTaskbar:        "タスクバーウィンドウを表示",
			MenuShowRefreshTime:    "更新までの残り時間を表示",
			MenuHistory:            "使用量履歴・統計...",
			MenuSettings:           "設定...",
			MenuAbout:              "バージョン情報",
			MenuExit:               "終了",
			FlyoutTitle:            "AI モデル使用量モニター",
			FlyoutUpdatedAt:        "最終更新",
			FlyoutRefreshBtn:       "更新",
			FlyoutHistoryBtn:       "履歴統計",
			FlyoutSettingBtn:       "設定",
			FlyoutNoModels:         "表示するモデルが選択されていません。「設定」から選択してください。",
			WeeklyQuotaLabel:       "Weekly (週間クォータ)",
			FiveHourLabel:          "5 Hours (5時間ローリング制限)",
			WeeklyResetPrefix:      "週間枠: ",
			FiveHrResetPrefix:      "5時間枠: ",
			SourceAuto:             "ローカル自動検出",
			SourceCustom:           "カスタムソース",
			SourceManual:           "手動キャリブレーション",
			SettingsTitle:          "設定 — AI Models Usage Monitor",
			TabModels:              "モデル選択と順序",
			TabTaskbar:             "タスクバー表示",
			TabCalibration:         "データソース・補正",
			TabGeneral:             "テーマと言語",
			ModelsSectionDesc:      "タスクバーに並べて表示する AI モデルを選択し、表示順序（左から右、固定表示）を調整します：",
			BtnMoveUp:              "↑ 上へ移動",
			BtnMoveDown:            "↓ 下へ移動",
			ColShow:                "表示",
			ColOrder:               "順序",
			ColModelName:           "モデル名",
			ColPlatform:            "プラットフォーム",
			ColStatus:              "現在の使用率",
			EnabledText:            "表示中",
			DisabledText:           "非表示",
			TaskbarMetricsHeader:   "タスクバー表示項目",
			OptShowWeekly:          "Weekly（週間クォータ %）を表示",
			OptShowFiveHours:       "5 Hours（連続5時間制限 %）を表示",
			OptShowRefreshTime:     "リセットまでの残り時間を表示",
			OptShowSingleLabel:     "単一モデル表示時もモデル略称を表示",
			OptKeepEnglishLabels:   "ラベルを英語表記 (Weekly / 5 Hours) に維持",
			TaskbarLayoutHeader:    "位置調整と TrafficMonitor 共存設定",
			OptTrafficMonitorCoex:  "TrafficMonitor を自動検出し、その左隣に整列する",
			LblHorizontalOffset:    "水平オフセット (px)",
			LblModelGap:            "複数モデルの間隔 (px)",
			LblWarnThreshold:       "警告しきい値 (%)",
			LblCritThreshold:       "危険しきい値 (%)",
			CalibSectionDesc:       "ローカルの ChatGPT Codex / Gemini Antigravity ログを自動検出、または現在の使用率を手動補正できます：",
			LblSelectModel:         "対象モデル",
			LblSourceMode:          "取得モード",
			LblWeeklyUsedPct:       "Weekly 使用率 (%)",
			LblFiveHourUsedPct:     "5 Hours 使用率 (%)",
			LblWeeklyRemHours:      "Weekly 残り時間 (時間)",
			LblFiveHourRemMins:     "5 Hours 残り時間 (分)",
			LblCustomPath:          "カスタムパス/JSON",
			BtnApplyCalib:          "補正を適用して記録",
			BtnAutoScanNow:         "ローカルログを再スキャン",
			GeneralHeader:          "外観テーマ・多言語・自動起動",
			LblThemeMode:           "Windows 11 テーマ設定",
			ThemeSystem:            "システム設定に従う",
			ThemeLight:             "ライトモード (Light)",
			ThemeDark:              "ダークモード (Dark)",
			LblLanguage:            "表示言語 (Language)",
			LblRefreshSec:          "更新間隔 (秒)",
			OptAutoStart:           "Windows 起動時に自動的に開始する",
			BtnSaveClose:           "保存して適用",
			SavedToast:             "設定を保存しタスクバーに反映しました",
			HistoryTitle:           "使用量履歴と統計 — AI Models Usage Monitor",
			PeriodByDate:           "日付別 (時間帯)",
			PeriodLast24H:          "過去 24 時間",
			PeriodLast7D:           "過去 7 日間",
			PeriodLast30D:          "過去 30 日間",
			FilterAllModels:        "すべてのモデル",
			BtnPrevDay:             "◀ 前日",
			BtnNextDay:             "翌日 ▶",
			BtnToday:               "今日",
			BtnExportCSV:           "CSV 出力",
			BtnClearHistory:        "履歴クリア",
			StatTotalDelta:         "期間合計消費ポイント",
			StatPeakFiveHour:       "5 Hours ピーク値",
			StatPeakWeekly:         "Weekly ピーク値",
			StatActiveSlots:        "アクティブ時間帯数",
			ChartHourlyTitle:       "時間帯別の AI クォータ消費推移（1時間単位）",
			ChartDailyTitle:        "日別の AI クォータ使用量推移",
			TableTimeSlot:          "日付 / 時間帯",
			TableModel:             "AI モデル",
			TableFiveHourPeak:      "5 Hours ピーク",
			TableWeeklyPeak:        "Weekly 推移",
			TableUsageDelta:        "消費増分",
			ExportSuccessMsg:       "CSV ファイルをエクスポートしました。",
			ClearConfirmMsg:        "使用量履歴データをすべて消去しますか？",
			AboutMessage:           "AI Models Usage Monitor v0.1\n\nWindows タスクバーから AI コーディングツールのクォータと5時間制限を監視します。\nGitHub: github.com/biner6-coder/AI-Models-Usage-Monitor",
			SetupTitle:             "AI Models Usage Monitor v0.1 セットアップ",
			SetupSubtitle:          "Windows 10/11 軽量タスクバー AI クォータ監視ツール",
			SetupLangLabel:         "インストーラーと言語：",
			SetupDirLabel:          "インストール先フォルダ：",
			SetupBrowseBtn:         "参照...",
			SetupOptDesktop:        "デスクトップにショートカットを作成する",
			SetupOptStartMenu:      "スタートメニューにショートカットを作成する",
			SetupOptLaunchNow:      "完了後に AI Models Usage Monitor を起動する",
			SetupBtnInstall:        "インストール",
			SetupBtnCancel:         "キャンセル",
			SetupInstalling:        "ファイルを展開しシステムに登録しています...",
			SetupSuccessTitle:      "インストール完了",
			SetupSuccessMsg:        "AI Models Usage Monitor v0.1 のインストールが完了しました！\nコントロールパネルの「プログラムのアンインストール」からいつでも削除できます。",
			UninstallTitle:         "AI Models Usage Monitor のアンインストール",
			UninstallConfirm:       "AI Models Usage Monitor v0.1 をアンインストールしますか？",
			UninstallKeepData:      "設定と使用量履歴データも削除しますか？",
			UninstallDone:          "アンインストールが完了しました。",
		}
	case LangKoKR:
		return Texts{
			AppName:                "AI Models Usage Monitor",
			AppDesc:                "Windows 작업 표시줄에서 AI 코딩 도구의 사용 제한, 주간 할당량 및 연속 5시간 제한을 직접 모니터링합니다.",
			Weekly:                 "Weekly",
			FiveHours:              "5 Hours",
			WeeklyShort:            "주간",
			FiveHoursShort:         "5시간",
			RefreshedNow:           "곧 초기화",
			MenuRefresh:            "지금 새로고침",
			MenuShowTaskbar:        "작업 표시줄 모니터 표시",
			MenuShowRefreshTime:    "초기화 남은 시간 표시",
			MenuHistory:            "사용량 기록 통계...",
			MenuSettings:           "설정...",
			MenuAbout:              "프로그램 정보",
			MenuExit:               "종료",
			FlyoutTitle:            "AI 모델 사용량 모니터",
			FlyoutUpdatedAt:        "업데이트",
			FlyoutRefreshBtn:       "새로고침",
			FlyoutHistoryBtn:       "사용 기록",
			FlyoutSettingBtn:       "설정",
			FlyoutNoModels:         "선택된 모델이 없습니다. '설정'에서 표시할 AI 모델을 선택하세요.",
			WeeklyQuotaLabel:       "Weekly (주간 할당량)",
			FiveHourLabel:          "5 Hours (연속 5시간 제한)",
			WeeklyResetPrefix:      "주간 할당량: ",
			FiveHrResetPrefix:      "5시간 제한: ",
			SourceAuto:             "로컬 자동 감지",
			SourceCustom:           "사용자 지정 소스",
			SourceManual:           "수동 보정 카운트다운",
			SettingsTitle:          "설정 — AI Models Usage Monitor",
			TabModels:              "모델 및 순서",
			TabTaskbar:             "작업 표시줄",
			TabCalibration:         "데이터 소스·보정",
			TabGeneral:             "테마 및 언어",
			ModelsSectionDesc:      "작업 표시줄에 나란히 표시할 AI 모델을 선택하고 왼쪽에서 오른쪽 표시 순서를 조정합니다 (회전 없음):",
			BtnMoveUp:              "↑ 위로 이동",
			BtnMoveDown:            "↓ 아래로 이동",
			ColShow:                "표시",
			ColOrder:               "순서",
			ColModelName:           "모델 이름",
			ColPlatform:            "플랫폼",
			ColStatus:              "현재 할당량",
			EnabledText:            "표시됨",
			DisabledText:           "숨김",
			TaskbarMetricsHeader:   "작업 표시줄 표시 항목",
			OptShowWeekly:          "Weekly (주간 할당량 %) 표시",
			OptShowFiveHours:       "5 Hours (연속 5시간 제한 %) 표시",
			OptShowRefreshTime:     "할당량 초기화 남은 시간 표시",
			OptShowSingleLabel:     "단일 모델 표시 시에도 모델 약칭 표시",
			OptKeepEnglishLabels:   "영문 레이블 유지 (Weekly / 5 Hours)",
			TaskbarLayoutHeader:    "위치 조정 및 TrafficMonitor 공존 설정",
			OptTrafficMonitorCoex:  "TrafficMonitor 작업 표시줄 창을 자동 감지하여 왼쪽에 나란히 배치",
			LblHorizontalOffset:    "수평 오프셋 (px)",
			LblModelGap:            "모델 간 간격 (px)",
			LblWarnThreshold:       "주의 임계값 (%)",
			LblCritThreshold:       "위험 임계값 (%)",
			CalibSectionDesc:       "로컬 ChatGPT Codex 및 Gemini Antigravity 로그를 자동 스캔하거나 현재 비율을 수동 보정합니다:",
			LblSelectModel:         "대상 모델",
			LblSourceMode:          "데이터 모드",
			LblWeeklyUsedPct:       "Weekly 비율 (%)",
			LblFiveHourUsedPct:     "5 Hours 비율 (%)",
			LblWeeklyRemHours:      "Weekly 남은 시간 (시간)",
			LblFiveHourRemMins:     "5 Hours 남은 시간 (분)",
			LblCustomPath:          "사용자 지정 경로/JSON",
			BtnApplyCalib:          "보정 적용 및 기록",
			BtnAutoScanNow:         "로컬 로그 다시 스캔",
			GeneralHeader:          "테마, 다국어 및 시작 설정",
			LblThemeMode:           "Windows 11 테마",
			ThemeSystem:            "Windows 시스템 설정 따름",
			ThemeLight:             "라이트 모드 (Light)",
			ThemeDark:              "다크 모드 (Dark)",
			LblLanguage:            "언어 (Language)",
			LblRefreshSec:          "새로고침 간격 (초)",
			OptAutoStart:           "Windows 시작 시 자동 실행",
			BtnSaveClose:           "저장 및 적용",
			SavedToast:             "설정이 저장되어 작업 표시줄에 적용되었습니다",
			HistoryTitle:           "사용량 기록 통계 — AI Models Usage Monitor",
			PeriodByDate:           "날짜별 (24시간 구간)",
			PeriodLast24H:          "최근 24시간",
			PeriodLast7D:           "최근 7일",
			PeriodLast30D:          "최근 30일",
			FilterAllModels:        "모든 모델",
			BtnPrevDay:             "◀ 이전 날",
			BtnNextDay:             "다음 날 ▶",
			BtnToday:               "오늘",
			BtnExportCSV:           "CSV 내보내기",
			BtnClearHistory:        "기록 초기화",
			StatTotalDelta:         "기간 누적 사용량",
			StatPeakFiveHour:       "5 Hours 최고치",
			StatPeakWeekly:         "Weekly 최고치",
			StatActiveSlots:        "활성 시간대 수",
			ChartHourlyTitle:       "시간대별 AI 할당량 사용 추이 (시간 단위)",
			ChartDailyTitle:        "일별 AI 할당량 사용 추이",
			TableTimeSlot:          "날짜 / 시간대",
			TableModel:             "AI 모델",
			TableFiveHourPeak:      "5 Hours 최고",
			TableWeeklyPeak:        "Weekly 진행률",
			TableUsageDelta:        "사용 증분",
			ExportSuccessMsg:       "사용량 기록 CSV 파일을 내보냈습니다.",
			ClearConfirmMsg:        "로컬 사용량 통계 기록을 모두 초기화하시겠습니까?",
			AboutMessage:           "AI Models Usage Monitor v0.1\n\nWindows 작업 표시줄에서 AI 코딩 도구 할당량을 직접 모니터링합니다.\nGitHub: github.com/biner6-coder/AI-Models-Usage-Monitor",
			SetupTitle:             "AI Models Usage Monitor v0.1 설치",
			SetupSubtitle:          "Windows 10/11 경량 작업 표시줄 AI 할당량 모니터",
			SetupLangLabel:         "설치 및 프로그램 언어:",
			SetupDirLabel:          "설치 폴더 위치:",
			SetupBrowseBtn:         "찾아보기...",
			SetupOptDesktop:        "바탕 화면에 빠른 실행 아이콘(바로 가기) 만들기",
			SetupOptStartMenu:      "시작 메뉴에 빠른 실행 아이콘(바로 가기) 만들기",
			SetupOptLaunchNow:      "설치 완료 후 AI Models Usage Monitor 실행",
			SetupBtnInstall:        "설치",
			SetupBtnCancel:         "취소",
			SetupInstalling:        "프로그램 파일을 복사하고 제거 정보를 등록하는 중...",
			SetupSuccessTitle:      "설치 완료",
			SetupSuccessMsg:        "AI Models Usage Monitor v0.1이 성공적으로 설치되었습니다!\n제어판 -> 프로그램 제거에서 언제든지 삭제할 수 있습니다.",
			UninstallTitle:         "AI Models Usage Monitor 제거",
			UninstallConfirm:       "컴퓨터에서 AI Models Usage Monitor v0.1을 제거하시겠습니까?",
			UninstallKeepData:      "로컬 설정 및 사용량 기록 데이터도 함께 삭제하시겠습니까?",
			UninstallDone:          "AI Models Usage Monitor가 성공적으로 제거되었습니다.",
		}
	default: // LangEnUS
		return Texts{
			AppName:                "AI Models Usage Monitor",
			AppDesc:                "Monitor AI coding tools usage limits, weekly quotas, and rolling five-hour limits directly from your Windows taskbar.",
			Weekly:                 "Weekly",
			FiveHours:              "5 Hours",
			WeeklyShort:            "Weekly",
			FiveHoursShort:         "5 Hours",
			RefreshedNow:           "Refreshing soon",
			MenuRefresh:            "Refresh Quotas Now",
			MenuShowTaskbar:        "Show Taskbar Monitor",
			MenuShowRefreshTime:    "Show Refresh Countdown on Taskbar",
			MenuHistory:            "Usage History & Statistics...",
			MenuSettings:           "Settings...",
			MenuAbout:              "About AI Models Usage Monitor",
			MenuExit:               "Exit",
			FlyoutTitle:            "AI Models Usage Monitor",
			FlyoutUpdatedAt:        "Updated",
			FlyoutRefreshBtn:       "Refresh",
			FlyoutHistoryBtn:       "History",
			FlyoutSettingBtn:       "Settings",
			FlyoutNoModels:         "No models selected. Enable at least one model in Settings.",
			WeeklyQuotaLabel:       "Weekly Quota",
			FiveHourLabel:          "5 Hours Rolling Limit",
			WeeklyResetPrefix:      "Weekly: ",
			FiveHrResetPrefix:      "5 Hours: ",
			SourceAuto:             "Auto Local Discovery",
			SourceCustom:           "Custom Source",
			SourceManual:           "Calibrated Countdown",
			SettingsTitle:          "Settings — AI Models Usage Monitor",
			TabModels:              "Models & Order",
			TabTaskbar:             "Taskbar Display",
			TabCalibration:         "Data & Calibration",
			TabGeneral:             "Theme & Language",
			ModelsSectionDesc:      "Select which AI models to display side-by-side on your taskbar and reorder them left-to-right (no carousel):",
			BtnMoveUp:              "↑ Move Up",
			BtnMoveDown:            "↓ Move Down",
			ColShow:                "Show",
			ColOrder:               "Order",
			ColModelName:           "Model Name",
			ColPlatform:            "Platform",
			ColStatus:              "Current Quota",
			EnabledText:            "Shown",
			DisabledText:           "Hidden",
			TaskbarMetricsHeader:   "Taskbar Visible Metrics",
			OptShowWeekly:          "Show Weekly quota percentage",
			OptShowFiveHours:       "Show 5 Hours rolling limit percentage",
			OptShowRefreshTime:     "Show refresh remaining time countdown",
			OptShowSingleLabel:     "Show short model label even when a single model is active",
			OptKeepEnglishLabels:   "Keep compact English labels (Weekly / 5 Hours)",
			TaskbarLayoutHeader:    "Taskbar Position & TrafficMonitor Coexistence",
			OptTrafficMonitorCoex:  "Auto-detect TrafficMonitor taskbar window and dock smoothly to its left",
			LblHorizontalOffset:    "Horizontal Offset (px)",
			LblModelGap:            "Side-by-Side Model Gap (px)",
			LblWarnThreshold:       "Warning Threshold (%)",
			LblCritThreshold:       "Critical Threshold (%)",
			CalibSectionDesc:       "Auto-scans local ChatGPT Codex (~/.codex) & Gemini Antigravity logs, or calibrate current percentage & reset timer:",
			LblSelectModel:         "Target Model",
			LblSourceMode:          "Source Mode",
			LblWeeklyUsedPct:       "Weekly Percentage (%)",
			LblFiveHourUsedPct:     "5 Hours Percentage (%)",
			LblWeeklyRemHours:      "Weekly Remaining Hours",
			LblFiveHourRemMins:     "5 Hours Remaining Minutes",
			LblCustomPath:          "Custom Log/JSON Path",
			BtnApplyCalib:          "Apply Calibration & Snapshot",
			BtnAutoScanNow:         "Rescan Local Logs Now",
			GeneralHeader:          "Windows 11 Theme, Language & Startup",
			LblThemeMode:           "App & Flyout Theme",
			ThemeSystem:            "Follow Windows System",
			ThemeLight:             "Light Theme",
			ThemeDark:              "Dark Theme",
			LblLanguage:            "Display Language",
			LblRefreshSec:          "Refresh Interval (sec)",
			OptAutoStart:           "Launch AI Models Usage Monitor at Windows sign-in",
			BtnSaveClose:           "Save & Apply",
			SavedToast:             "Settings saved and applied to taskbar",
			HistoryTitle:           "Usage History & Statistics — AI Models Usage Monitor",
			PeriodByDate:           "By Date (24h Slots)",
			PeriodLast24H:          "Last 24 Hours",
			PeriodLast7D:           "Last 7 Days",
			PeriodLast30D:          "Last 30 Days",
			FilterAllModels:        "All Models",
			BtnPrevDay:             "◀ Prev Day",
			BtnNextDay:             "Next Day ▶",
			BtnToday:               "Today",
			BtnExportCSV:           "Export CSV",
			BtnClearHistory:        "Reset History",
			StatTotalDelta:         "Total Period Usage",
			StatPeakFiveHour:       "Peak 5 Hours %",
			StatPeakWeekly:         "Peak Weekly %",
			StatActiveSlots:        "Active Time Slots",
			ChartHourlyTitle:       "Hourly AI Quota Usage Distribution",
			ChartDailyTitle:        "Daily AI Quota Usage Trend",
			TableTimeSlot:          "Date / Time Slot",
			TableModel:             "AI Model",
			TableFiveHourPeak:      "5 Hours Peak",
			TableWeeklyPeak:        "Weekly Level",
			TableUsageDelta:        "Usage Delta",
			ExportSuccessMsg:       "Historical usage CSV exported successfully.",
			ClearConfirmMsg:        "Clear all stored historical usage statistics?",
			AboutMessage:           "AI Models Usage Monitor v0.1\n\nMonitor AI coding tools usage limits, weekly quotas, and rolling five-hour limits directly from your Windows taskbar.\n\nCoexists seamlessly with TrafficMonitor.\nGitHub: github.com/biner6-coder/AI-Models-Usage-Monitor",
			SetupTitle:             "AI Models Usage Monitor v0.1 Setup",
			SetupSubtitle:          "Lightweight Windows 10/11 Taskbar AI Coding Quota Monitor",
			SetupLangLabel:         "Installer & App Language:",
			SetupDirLabel:          "Destination Folder:",
			SetupBrowseBtn:         "Browse...",
			SetupOptDesktop:        "Create a desktop quick-launch icon (Desktop Shortcut)",
			SetupOptStartMenu:      "Create a Start Menu quick-launch icon (Start Menu Shortcut)",
			SetupOptLaunchNow:      "Launch AI Models Usage Monitor when setup finishes",
			SetupBtnInstall:        "Install Now",
			SetupBtnCancel:         "Cancel",
			SetupInstalling:        "Installing application files and registering uninstaller...",
			SetupSuccessTitle:      "Setup Complete",
			SetupSuccessMsg:        "AI Models Usage Monitor v0.1 has been installed!\nYou can uninstall it anytime from Windows Control Panel -> Programs and Features.",
			UninstallTitle:         "Uninstall AI Models Usage Monitor",
			UninstallConfirm:       "Are you sure you want to uninstall AI Models Usage Monitor v0.1?",
			UninstallKeepData:      "Also remove local settings and historical usage statistics?",
			UninstallDone:          "AI Models Usage Monitor has been uninstalled successfully.",
		}
	}
}

// FormatRefreshSentence returns the exact localized refresh countdown sentence, e.g.:
// "it will fully refresh in 6 days, 2 hours."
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

// FormatRefreshEnglishExact returns the exact canonical phrase requested by PRD:
// "it will fully refresh in 6 days, 2 hours."
func FormatRefreshEnglishExact(rem time.Duration) string {
	return FormatRefreshSentence(LangEnUS, rem)
}

// FormatRefreshCompact returns compact taskbar badge e.g. "6d 2h" or "3h 15m"
func FormatRefreshCompact(lang string, rem time.Duration) string {
	if rem <= 0 {
		return "0m"
	}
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
