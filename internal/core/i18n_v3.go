package core

type V3Texts struct {
	ModelsTabTitle    string
	ModelsTabDesc     string
	LblLineGap        string
	BtnOpenConfig     string
	BtnRunWizard      string
	LblConfigFile     string
	WizardTitle       string
	WizardSubtitle    string
	WizardStep1Title  string
	WizardStep1Desc   string
	WizardStep2Title  string
	WizardStep2Desc   string
	WizardStep3Title  string
	WizardStep3Desc   string
	WizardBtnBack     string
	WizardBtnNext     string
	WizardBtnSkip     string
	WizardBtnFinish   string
	WizardIntervalTip string
}

func T3(lang string) V3Texts {
	switch NormalizeLang(lang) {
	case LangZhCN:
		return V3Texts{
			ModelsTabTitle:    "AI 模型选择",
			ModelsTabDesc:     "勾选要在 Windows 任务栏监控的 AI 编程模型（支持同时监控多个）：",
			LblLineGap:        "上下行距微调 (px)",
			BtnOpenConfig:     "打开 config.yaml",
			BtnRunWizard:      "重新打开引导向导",
			LblConfigFile:     "配置文件：",
			WizardTitle:       "欢迎使用 AI Models Usage Monitor — 初始配置向导",
			WizardSubtitle:    "只需 3 步，快速完成任务栏 AI 额度监控配置",
			WizardStep1Title:  "第 1 步：选择要监控的 AI 模型",
			WizardStep1Desc:   "请勾选您日常使用的 AI 编程工具或模型（稍后随时可在设置中调整）：",
			WizardStep2Title:  "第 2 步：数据源与校准方式",
			WizardStep2Desc:   "自动检测本地官方 CLI/日志，或选择手动校准当前百分比与刷新时间：",
			WizardStep3Title:  "第 3 步：设置自动获取间隔",
			WizardStep3Desc:   "选择后台自动刷新额度的频率与任务栏倒计时选项：",
			WizardBtnBack:     "上一步",
			WizardBtnNext:     "下一步",
			WizardBtnSkip:     "跳过",
			WizardBtnFinish:   "完成并开始监控",
			WizardIntervalTip: "所有配置将自动保存至外部 config.yaml 文件中，方便查看与备份。",
		}
	case LangZhTW:
		return V3Texts{
			ModelsTabTitle:    "AI 模型選擇",
			ModelsTabDesc:     "勾選要在 Windows 工作列監控的 AI 程式設計模型（支援同時監控多個）：",
			LblLineGap:        "上下行距微調 (px)",
			BtnOpenConfig:     "開啟 config.yaml",
			BtnRunWizard:      "重新開啟引導精靈",
			LblConfigFile:     "設定檔案：",
			WizardTitle:       "歡迎使用 AI Models Usage Monitor — 初始設定精靈",
			WizardSubtitle:    "只需 3 步驟，快速完成工作列 AI 額度監控設定",
			WizardStep1Title:  "第 1 步：選擇要監控的 AI 模型",
			WizardStep1Desc:   "請勾選您日常使用的 AI 程式設計工具或模型（稍後可隨時於設定修改）：",
			WizardStep2Title:  "第 2 步：資料來源與校準方式",
			WizardStep2Desc:   "自動偵測本機官方 CLI/記錄，或選擇手動校準目前百分比與重置時間：",
			WizardStep3Title:  "第 3 步：設定自動取得間隔",
			WizardStep3Desc:   "選擇背景自動重新整理額度的頻率與工作列倒數選項：",
			WizardBtnBack:     "上一步",
			WizardBtnNext:     "下一步",
			WizardBtnSkip:     "略過",
			WizardBtnFinish:   "完成並開始監控",
			WizardIntervalTip: "所有設定皆會自動儲存至外部 config.yaml 檔案中。",
		}
	case LangJaJP:
		return V3Texts{
			ModelsTabTitle:    "AI モデル選択",
			ModelsTabDesc:     "Windows タスクバーで監視する AI コーディングモデルを選択します：",
			LblLineGap:        "上下行間隔の微調整 (px)",
			BtnOpenConfig:     "config.yaml を開く",
			BtnRunWizard:      "初期ウィザードを再実行",
			LblConfigFile:     "設定ファイル：",
			WizardTitle:       "AI Models Usage Monitor — 初期セットアップウィザード",
			WizardSubtitle:    "3 ステップでタスクバー監視をすばやく設定します",
			WizardStep1Title:  "ステップ 1：監視する AI モデルを選択",
			WizardStep1Desc:   "普段利用している AI モデルにチェックを入れてください（後から設定で変更可能）：",
			WizardStep2Title:  "ステップ 2：データソースとキャリブレーション",
			WizardStep2Desc:   "公式 CLI / ローカルログの自動取得、または手動キャリブレーションを設定します：",
			WizardStep3Title:  "ステップ 3：自動取得間隔を設定",
			WizardStep3Desc:   "バックグラウンド更新間隔とカウントダウン表示を設定します：",
			WizardBtnBack:     "戻る",
			WizardBtnNext:     "次へ",
			WizardBtnSkip:     "スキップ",
			WizardBtnFinish:   "完了して監視を開始",
			WizardIntervalTip: "設定はすべて外部の config.yaml ファイルに保存されます。",
		}
	case LangKoKR:
		return V3Texts{
			ModelsTabTitle:    "AI 모델 선택",
			ModelsTabDesc:     "Windows 작업 표시줄에서 모니터링할 AI 코딩 모델을 선택하세요:",
			LblLineGap:        "상하 줄 간격 미세 조정 (px)",
			BtnOpenConfig:     "config.yaml 열기",
			BtnRunWizard:      "초기 설정 마법사 다시 실행",
			LblConfigFile:     "설정 파일:",
			WizardTitle:       "AI Models Usage Monitor — 초기 설정 마법사",
			WizardSubtitle:    "3단계로 작업 표시줄 AI 할당량 모니터를 빠르게 구성합니다",
			WizardStep1Title:  "1단계: 모니터링할 AI 모델 선택",
			WizardStep1Desc:   "사용 중인 AI 코딩 도구나 모델을 선택하세요(언제든 설정에서 변경 가능):",
			WizardStep2Title:  "2단계: 데이터 소스 및 보정",
			WizardStep2Desc:   "공식 CLI/로컬 로그 자동 감지 또는 수동 보정을 선택하세요:",
			WizardStep3Title:  "3단계: 자동 가져오기 간격 설정",
			WizardStep3Desc:   "백그라운드 새로고침 간격과 작업 표시줄 카운트다운을 설정하세요:",
			WizardBtnBack:     "이전",
			WizardBtnNext:     "다음",
			WizardBtnSkip:     "건너뛰기",
			WizardBtnFinish:   "완료 및 모니터링 시작",
			WizardIntervalTip: "모든 설정은 외부 config.yaml 파일에 저장됩니다.",
		}
	default: // English
		return V3Texts{
			ModelsTabTitle:    "AI Models",
			ModelsTabDesc:     "Select which AI coding models to monitor on your Windows taskbar:",
			LblLineGap:        "Vertical Line Gap (px)",
			BtnOpenConfig:     "Open config.yaml",
			BtnRunWizard:      "Run Setup Wizard",
			LblConfigFile:     "Config File:",
			WizardTitle:       "Welcome to AI Models Usage Monitor — Quick Setup",
			WizardSubtitle:    "Configure your taskbar AI quota monitor in 3 quick steps",
			WizardStep1Title:  "Step 1: Choose AI Models to Monitor",
			WizardStep1Desc:   "Select the AI coding tools/models you want to track (changeable anytime in Settings):",
			WizardStep2Title:  "Step 2: Data Source & Calibration",
			WizardStep2Desc:   "Use Auto Local Discovery (official CLI / session logs) or switch to Manual Calibration:",
			WizardStep3Title:  "Step 3: Auto-Fetch Interval",
			WizardStep3Desc:   "Set how often quotas refresh automatically and whether to display the refresh countdown:",
			WizardBtnBack:     "Back",
			WizardBtnNext:     "Next",
			WizardBtnSkip:     "Skip",
			WizardBtnFinish:   "Finish & Start Monitoring",
			WizardIntervalTip: "All preferences are saved to an external config.yaml file for easy editing and backup.",
		}
	}
}
