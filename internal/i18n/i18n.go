// Package i18n holds the tray's user-facing text in more than one language and lets the running
// process switch language at once. English is the source of truth: a missing translation falls back
// to it, so a half-finished language never shows a blank menu.
package i18n

import (
	"reflect"
	"strings"
	"sync/atomic"
)

// Lang is a language code net-merge ships a translation for.
type Lang string

const (
	LangEN  Lang = "en"  // English (the default and the fallback)
	LangZH  Lang = "zh"  // Simplified Chinese
	LangZHT Lang = "zht" // Traditional Chinese (Taiwan / Hong Kong)
	LangJA  Lang = "ja"  // Japanese
	LangFR  Lang = "fr"  // French
	LangDE  Lang = "de"  // German
	LangES  Lang = "es"  // Spanish
)

// All lists every translation currently shipped, in the order they show in the tray's Language
// submenu. English first, then Simplified Chinese, Traditional Chinese, Japanese, French,
// German, Spanish. Adding a language means appending one entry here and its Dict below.
func All() []Lang {
	return []Lang{LangEN, LangZH, LangZHT, LangJA, LangFR, LangDE, LangES}
}

// LangName returns how a language labels itself in its own script — e.g. LangEN → "English",
// LangZH → "中文", LangJA → "日本語". Unknown codes return the code itself, so nothing panics
// when a saved language is no longer shipped.
func LangName(l Lang) string {
	if d, ok := dicts[l]; ok {
		return d.LangName
	}
	return string(l)
}

// Dict is one language's text. Fields are read while the menu is drawn, so changing the language
// means swapping the whole Dict (see Set), never editing one in place.
type Dict struct {
	Lang     Lang
	LangName string // self-label, shown in the Language submenu in this language's script

	// Static menu rows.
	Header                string // the first, disabled row, before any adapter is known
	ShowISPNames          string
	ShowISPNamesTip       string
	UseAllAdapters        string
	UseAllAdaptersTip     string
	GameMode              string
	GameModeTip           string
	AutoPause             string
	AutoPauseTip          string
	CoolDownPhone         string
	CoolTipFormat         string // %s = the cap, e.g. "20 Mbit/s"
	StartAtSignIn         string
	StartAtSignInTip      string
	CheckForUpdates       string
	CheckForUpdatesTip    string
	ShowSpeed             string
	ShowSpeedTip          string
	Megabytes             string
	MegabytesTip          string
	MenuSpeeds            string
	StartMerging          string
	PauseMerging          string
	VersionTip            string
	UpdateAvailableSuffix string // appended to the version line, e.g. " (Update Available)"
	UpdateOutTipFormat    string // %s = the newer version, e.g. "v0.4.0 is out..."
	Quit                  string
	QuitTip               string
	Language              string // the Language submenu row

	// Web Dashboard submenu. The product's own name and "GitHub" stay as they are.
	Dashboard           string
	DashboardTip        string
	DashboardNote       string // above Install Dashboard, until it is installed
	DashboardInstall    string
	DashboardInstalling string // in its place during the download
	DashboardOpen       string
	DashboardRemove     string

	// Internet Check submenu (engine.Check* modes).
	InternetCheck        string
	InternetCheckTip     string
	CheckDefault         string
	CheckDefaultTip      string
	CheckMsApple         string
	CheckMsAppleTip      string
	CheckAliDNS          string
	CheckAliDNSTip       string
	CheckNetDNS          string
	CheckNetDNSTip       string
	CheckCustomDNS       string
	CheckCustomDNSTip    string
	CustomDNSFormat      string // %s = the DNS servers, e.g. "1.1.1.1, 8.8.8.8"
	CheckCustomNoServers string
	CheckSaveErrorPrefix string

	// Per-adapter speed cap submenu.
	RowCapTip    string // tooltip of the adapter row itself
	Unlimited    string
	CapTip       string // %s = "12.5 Mbit/s"
	NoCapTip     string
	MbitPerSec   string // unit, e.g. "Mbit/s"
	CustomCap    string // the row that asks for a speed that is not one of the presets
	CustomCapTip string // tooltip of that row
	// CustomCapPrompt is the question a click on CustomCap asks. %s is the adapter name.
	CustomCapPrompt string

	// Header and state words.
	TurningOn     string
	ErrorPrefix   string // "Error: "
	HeaderFormat  string // "%s  ·  ↓%s ↑%s%s": state, down, up, unit (UnitMbps or UnitMBps)
	StateMerging  string
	StatePaused   string
	PausedOneConn string

	// Adapter row suffixes.
	MaxLabel     string // "max "
	CoolingLabel string // "cooling "
	RowStateSep  string // "  - " before the state word

	// Units after a speed.
	UnitMbps string // " Mbps"
	UnitMBps string // " MB/s"

	// Hover tooltip.
	TooltipHeadFormat string // "net-merge · %s": state
	TooltipTotal      string // "Total "
	TooltipNoNet      string // "(no net)"

	// Connection state words from the scheduler.
	StUp, StNoInternet, StChecking string
}

// State translates a connection state word from the scheduler ("up", "no internet", ...) into the
// current language. Unknown words are returned as-is, so a new state still shows something.
func State(s string) string {
	return S().state(s)
}

// CheckTitle is the Internet Check row of a mode (engine.Check*), in the current language.
func CheckTitle(mode string) string { return S().CheckTitle(mode) }

// CheckTip is the tooltip of that row.
func CheckTip(mode string) string { return S().CheckTip(mode) }

// CheckTitle names a check mode; an unknown mode is returned as-is.
func (d *Dict) CheckTitle(mode string) string {
	switch mode {
	case "":
		return d.CheckDefault
	case "microsoft-apple":
		return d.CheckMsApple
	case "alidns":
		return d.CheckAliDNS
	case "network":
		return d.CheckNetDNS
	case "custom":
		return d.CheckCustomDNS
	}
	return mode
}

// CheckTip explains a check mode; an unknown mode gets no tooltip.
func (d *Dict) CheckTip(mode string) string {
	switch mode {
	case "":
		return d.CheckDefaultTip
	case "microsoft-apple":
		return d.CheckMsAppleTip
	case "alidns":
		return d.CheckAliDNSTip
	case "network":
		return d.CheckNetDNSTip
	case "custom":
		return d.CheckCustomDNSTip
	}
	return ""
}

func (d *Dict) state(s string) string {
	switch s {
	case "up":
		return d.StUp
	case "no internet":
		return d.StNoInternet
	case "checking":
		return d.StChecking
	case "-":
		return "-"
	default:
		return s
	}
}

// ---------------------------------------------------------------------------
// English (the source of truth; every string here is the canonical value other
// languages translate from)
// ---------------------------------------------------------------------------

var en = Dict{
	Lang:     LangEN,
	LangName: "English",

	Header:                "net-merge",
	ShowISPNames:          "Show ISP Names",
	ShowISPNamesTip:       "Asks isp-api.net-merge.org, our own lookup with no logs, through each adapter; it sees that adapter's public IP. On until you untick it.",
	UseAllAdapters:        "Use All Adapters",
	UseAllAdaptersTip:     "Ticked: apps are pushed to IPv4 so every adapter is used. Unticked: IPv6 is allowed and funnels onto the adapters that have it.",
	GameMode:              "Game Mode",
	GameModeTip:           "Detects active game or voice UDP streams and keeps new downloads off that connection.",
	AutoPause:             "Auto-Pause",
	AutoPauseTip:          "Pauses merging by itself when fewer than two connections have internet, and starts it again when a second one works. Pausing or starting by hand always wins.",
	CoolDownPhone:         "Cool Down Phone",
	CoolTipFormat:         "Off: a phone hotspot keeps its full speed. Ticked: after 3 minutes of heavy use a phone hotspot is held at %s until it has had a rest, so it stays cooler. Remembered after a restart.",
	StartAtSignIn:         "Start at Sign-In",
	StartAtSignInTip:      "Starts net-merge when you sign in, with no password or admin prompt.",
	CheckForUpdates:       "Check For Updates",
	CheckForUpdatesTip:    "Asks GitHub for the newest release number at start and every 6 hours.",
	ShowSpeed:             "Show Speed",
	ShowSpeedTip:          "Shows download and upload beside the icon: all connections while merging, the default one while paused.",
	Megabytes:             "Speeds In MB/s",
	MegabytesTip:          "Ticked: speeds show in megabytes per second (MB/s), like most download windows. Unticked: megabits per second (Mbps). 1 MB/s is 8 Mbps. Speed caps stay in Mbit/s.",
	MenuSpeeds:            "Live Speeds In Menu (May Cause Lag)",
	StartMerging:          "Start Merging",
	PauseMerging:          "Pause Merging",
	VersionTip:            "The version of net-merge that is running (the same as net-merge version). Click to open the release page on GitHub.",
	UpdateAvailableSuffix: " (Update Available)",
	UpdateOutTipFormat:    "%s is out. Click to see what changed and update.",
	Quit:                  "Quit",
	QuitTip:               "Turns system-wide mode off and exits",
	Language:              "Language",
	Dashboard:             "Web Dashboard",
	DashboardTip:          "A page with live speeds that only this computer can open. It can't change anything. Installing downloads it from net-merge's GitHub and checks that it is exactly the file this version expects.",
	DashboardNote:         "Optional, at your own risk",
	DashboardInstall:      "Install Dashboard",
	DashboardInstalling:   "Installing...",
	DashboardOpen:         "Open Dashboard",
	DashboardRemove:       "Remove Dashboard",

	InternetCheck:        "Internet Check",
	InternetCheckTip:     "How net-merge tells that a connection reaches the internet. Pick another if a connection shows no internet while websites work on it.",
	CheckDefault:         "Cloudflare + Google",
	CheckDefaultTip:      "Connects to 1.1.1.1 and 8.8.8.8 through each connection.",
	CheckMsApple:         "Microsoft + Apple",
	CheckMsAppleTip:      "For networks that block public DNS addresses like 1.1.1.1.",
	CheckAliDNS:          "AliDNS (China)",
	CheckAliDNSTip:       "Connects to 223.5.5.5 and 223.6.6.6, which work in mainland China.",
	CheckNetDNS:          "Network's Own DNS",
	CheckNetDNSTip:       "Asks the DNS server each connection got from its router, ISP or phone.",
	CheckCustomDNS:       "Custom DNS",
	CheckCustomDNSTip:    "Asks DNS servers you pick: net-merge internet-check 223.5.5.5 119.29.29.29",
	CustomDNSFormat:      "Custom DNS (%s)",
	CheckCustomNoServers: "Custom DNS: run net-merge internet-check followed by your DNS servers",
	CheckSaveErrorPrefix: "internet check: ",

	RowCapTip:       "Click to cap this adapter's speed (download and upload)",
	Unlimited:       "Unlimited",
	CapTip:          "Cap this adapter at %s for downloads and uploads, across all of its flows. Takes effect immediately.",
	NoCapTip:        "No cap: the adapter may use its full speed.",
	MbitPerSec:      "Mbit/s",
	CustomCap:       "Custom...",
	CustomCapTip:    "Type a speed in Mbit/s, for example 80. 0, off or unlimited removes the cap.",
	CustomCapPrompt: "Speed cap for %s, in Mbit/s (0 for unlimited):",

	TurningOn:     "Turning On...",
	ErrorPrefix:   "Error: ",
	HeaderFormat:  "%s  ·  ↓%s ↑%s%s",
	StateMerging:  "Merging",
	StatePaused:   "Paused",
	PausedOneConn: "Paused: One Connection",

	MaxLabel:     "max ",
	CoolingLabel: "cooling ",
	RowStateSep:  "  - ",

	UnitMbps: " Mbps",
	UnitMBps: " MB/s",

	TooltipHeadFormat: "net-merge · %s",
	TooltipTotal:      "Total ",
	TooltipNoNet:      "(no net)",

	StUp:         "up",
	StNoInternet: "no internet",
	StChecking:   "checking",
}

// ---------------------------------------------------------------------------
// Simplified Chinese
// ---------------------------------------------------------------------------

var zh = Dict{
	Lang:     LangZH,
	LangName: "中文",

	Header:                "net-merge",
	ShowISPNames:          "显示运营商名称",
	ShowISPNamesTip:       "通过每个网卡询问 isp-api.net-merge.org（我们自己的查询服务，不记录日志）；它看到的是该网卡的公网 IP。取消勾选后关闭。",
	UseAllAdapters:        "使用全部网卡",
	UseAllAdaptersTip:     "勾选：应用被引导到 IPv4，从而用上每一块网卡。取消：允许 IPv6，流量只走有 IPv6 的网卡。",
	GameMode:              "游戏模式",
	GameModeTip:           "识别正在进行的游戏或语音 UDP 流，让新的下载避开该连接。",
	AutoPause:             "自动暂停",
	AutoPauseTip:          "当可用连接少于两条时自动暂停，再次出现第二条可用连接时自动恢复。手动暂停或启动始终优先。",
	CoolDownPhone:         "给手机降温",
	CoolTipFormat:         "关闭：手机热点保持全速。勾选：重度使用 3 分钟后将手机热点限制在 %s，直到它得到休息，从而降低温度。重启后保留设置。",
	StartAtSignIn:         "开机自启",
	StartAtSignInTip:      "登录时自动启动 net-merge，无需输入密码或管理员授权。",
	CheckForUpdates:       "检查更新",
	CheckForUpdatesTip:    "启动时以及每 6 小时向 GitHub 查询最新版本号。",
	ShowSpeed:             "显示速度",
	ShowSpeedTip:          "在图标旁显示下载和上传速度：融合时为全部连接之和，暂停时为默认连接。",
	Megabytes:             "以 MB/s 显示速度",
	MegabytesTip:          "勾选：速度以兆字节每秒（MB/s）显示，与多数下载窗口一致。不勾选：以兆比特每秒（Mbps）显示。1 MB/s 等于 8 Mbps。限速仍以 Mbit/s 为单位。",
	MenuSpeeds:            "菜单中实时显示速度（可能导致桌面卡顿）",
	StartMerging:          "开始融合",
	PauseMerging:          "暂停融合",
	VersionTip:            "当前运行的 net-merge 版本（与 net-merge version 相同）。点击打开 GitHub 发布页。",
	UpdateAvailableSuffix: "（有更新）",
	UpdateOutTipFormat:    "%s 已发布。点击查看更新内容并升级。",
	Quit:                  "退出",
	QuitTip:               "关闭系统级模式并退出",
	Language:              "语言",
	Dashboard:             "网页仪表盘",
	DashboardTip:          "显示实时速度的网页，只有这台电脑能打开，不能更改任何设置。安装时从 net-merge 的 GitHub 下载，并核对是否正是此版本所需的文件。",
	DashboardNote:         "可选，风险自负",
	DashboardInstall:      "安装仪表盘",
	DashboardInstalling:   "正在安装...",
	DashboardOpen:         "打开仪表盘",
	DashboardRemove:       "移除仪表盘",

	InternetCheck:        "联网检测",
	InternetCheckTip:     "net-merge 判断一条连接能否上网的方式。如果某条连接显示无法上网、但网站能打开，就换一种。",
	CheckDefault:         "Cloudflare + Google",
	CheckDefaultTip:      "通过每条连接访问 1.1.1.1 和 8.8.8.8。",
	CheckMsApple:         "Microsoft + Apple",
	CheckMsAppleTip:      "适用于封锁 1.1.1.1 等公共 DNS 地址的网络。",
	CheckAliDNS:          "阿里 DNS（中国）",
	CheckAliDNSTip:       "访问 223.5.5.5 和 223.6.6.6，在中国大陆可用。",
	CheckNetDNS:          "网络自带 DNS",
	CheckNetDNSTip:       "询问每条连接从路由器、运营商或手机拿到的 DNS 服务器。",
	CheckCustomDNS:       "自定义 DNS",
	CheckCustomDNSTip:    "询问你指定的 DNS 服务器：net-merge internet-check 223.5.5.5 119.29.29.29",
	CustomDNSFormat:      "自定义 DNS（%s）",
	CheckCustomNoServers: "自定义 DNS：请运行 net-merge internet-check，后面跟你的 DNS 服务器",
	CheckSaveErrorPrefix: "联网检测：",

	RowCapTip:       "点击限制此网卡的速度（下载和上传）",
	Unlimited:       "不限制",
	CapTip:          "将此网卡的下载和上传速度限制为 %s，对其所有连接生效。立即生效。",
	NoCapTip:        "不限制：网卡可使用全部速度。",
	MbitPerSec:      "Mbit/s",
	CustomCap:       "自定义...",
	CustomCapTip:    "输入速度，单位为 Mbit/s，例如 80。输入 0、off 或 unlimited 则取消限制。",
	CustomCapPrompt: "%s 的速度限制，单位为 Mbit/s（0 表示不限制）：",

	TurningOn:     "正在开启…",
	ErrorPrefix:   "错误：",
	HeaderFormat:  "%s  ·  ↓%s ↑%s%s",
	StateMerging:  "融合中",
	StatePaused:   "已暂停",
	PausedOneConn: "已暂停：仅一条连接",

	MaxLabel:     "上限 ",
	CoolingLabel: "降温中 ",
	RowStateSep:  "  - ",

	UnitMbps: " Mbps",
	UnitMBps: " MB/s",

	TooltipHeadFormat: "net-merge · %s",
	TooltipTotal:      "总计 ",
	TooltipNoNet:      "（无网络）",

	StUp:         "正常",
	StNoInternet: "无网络",
	StChecking:   "检测中",
}

// ---------------------------------------------------------------------------
// Traditional Chinese (zh-TW / zh-HK)
// ---------------------------------------------------------------------------

var zht = Dict{
	Lang:     LangZHT,
	LangName: "繁體中文",

	Header:                "net-merge",
	ShowISPNames:          "顯示電信業者名稱",
	ShowISPNamesTip:       "透過每張網卡詢問 isp-api.net-merge.org（我們自己的查詢服務，不記錄日誌）；它看到的是該網卡的公網 IP。取消勾選後關閉。",
	UseAllAdapters:        "使用全部網卡",
	UseAllAdaptersTip:     "勾選：應用被引導到 IPv4，從而用上每一張網卡。取消：允許 IPv6，流量只走有 IPv6 的網卡。",
	GameMode:              "遊戲模式",
	GameModeTip:           "辨識正在進行的遊戲或語音 UDP 串流，讓新的下載避開該連線。",
	AutoPause:             "自動暫停",
	AutoPauseTip:          "當可用連線少於兩條時自動暫停，再次出現第二條可用連線時自動恢復。手動暫停或啟動永遠優先。",
	CoolDownPhone:         "手機降溫",
	CoolTipFormat:         "關閉：手機熱點保持全速。勾選：重度使用 3 分鐘後將手機熱點限制在 %s，直到它得到休息，從而降低溫度。重啟後保留設定。",
	StartAtSignIn:         "開機自動啟動",
	StartAtSignInTip:      "登入時自動啟動 net-merge，無需密碼或系統管理員授權。",
	CheckForUpdates:       "檢查更新",
	CheckForUpdatesTip:    "啟動時以及每 6 小時向 GitHub 查詢最新版本號。",
	ShowSpeed:             "顯示速度",
	ShowSpeedTip:          "在圖示旁顯示下載和上傳速度：融合時為全部連線之和，暫停時為預設連線。",
	Megabytes:             "以 MB/s 顯示速度",
	MegabytesTip:          "勾選：速度以每秒百萬位元組（MB/s）顯示，與多數下載視窗一致。不勾選：以每秒百萬位元（Mbps）顯示。1 MB/s 等於 8 Mbps。限速仍以 Mbit/s 為單位。",
	MenuSpeeds:            "選單中即時顯示速度（可能導致桌面卡頓）",
	StartMerging:          "開始融合",
	PauseMerging:          "暫停融合",
	VersionTip:            "目前執行的 net-merge 版本（與 net-merge version 相同）。點擊開啟 GitHub 發布頁。",
	UpdateAvailableSuffix: "（有更新）",
	UpdateOutTipFormat:    "%s 已發布。點擊查看更新內容並升級。",
	Quit:                  "結束",
	QuitTip:               "關閉系統級模式並結束程式",
	Language:              "語言",
	Dashboard:             "網頁儀表板",
	DashboardTip:          "顯示即時速度的網頁，只有這台電腦能開啟，不能變更任何設定。安裝時從 net-merge 的 GitHub 下載，並核對是否正是此版本所需的檔案。",
	DashboardNote:         "可選，風險自負",
	DashboardInstall:      "安裝儀表板",
	DashboardInstalling:   "正在安裝...",
	DashboardOpen:         "開啟儀表板",
	DashboardRemove:       "移除儀表板",

	InternetCheck:        "連線偵測",
	InternetCheckTip:     "net-merge 判斷一條連線能否上網的方式。若某條連線顯示無法上網、但網站打得開，就換一種。",
	CheckDefault:         "Cloudflare + Google",
	CheckDefaultTip:      "透過每條連線連上 1.1.1.1 與 8.8.8.8。",
	CheckMsApple:         "Microsoft + Apple",
	CheckMsAppleTip:      "適用於封鎖 1.1.1.1 等公共 DNS 位址的網路。",
	CheckAliDNS:          "阿里 DNS（中國）",
	CheckAliDNSTip:       "連上 223.5.5.5 與 223.6.6.6，在中國大陸可用。",
	CheckNetDNS:          "網路自帶 DNS",
	CheckNetDNSTip:       "詢問每條連線從路由器、電信業者或手機取得的 DNS 伺服器。",
	CheckCustomDNS:       "自訂 DNS",
	CheckCustomDNSTip:    "詢問你指定的 DNS 伺服器：net-merge internet-check 223.5.5.5 119.29.29.29",
	CustomDNSFormat:      "自訂 DNS（%s）",
	CheckCustomNoServers: "自訂 DNS：請執行 net-merge internet-check，後面接你的 DNS 伺服器",
	CheckSaveErrorPrefix: "連線偵測：",

	RowCapTip:       "點擊限制此網卡的速度（下載和上傳）",
	Unlimited:       "不限制",
	CapTip:          "將此網卡的下載和上傳速度限制為 %s，對其所有連線生效。立即生效。",
	NoCapTip:        "不限制：網卡可使用全部速度。",
	MbitPerSec:      "Mbit/s",
	CustomCap:       "自訂...",
	CustomCapTip:    "輸入速度，單位為 Mbit/s，例如 80。輸入 0、off 或 unlimited 則取消限制。",
	CustomCapPrompt: "%s 的速度限制，單位為 Mbit/s（0 表示不限制）：",

	TurningOn:     "正在開啟…",
	ErrorPrefix:   "錯誤：",
	HeaderFormat:  "%s  ·  ↓%s ↑%s%s",
	StateMerging:  "融合中",
	StatePaused:   "已暫停",
	PausedOneConn: "已暫停：僅一條連線",

	MaxLabel:     "上限 ",
	CoolingLabel: "降溫中 ",
	RowStateSep:  "  - ",

	UnitMbps: " Mbps",
	UnitMBps: " MB/s",

	TooltipHeadFormat: "net-merge · %s",
	TooltipTotal:      "總計 ",
	TooltipNoNet:      "（無網路）",

	StUp:         "正常",
	StNoInternet: "無網路",
	StChecking:   "偵測中",
}

// ---------------------------------------------------------------------------
// Japanese
// ---------------------------------------------------------------------------

var ja = Dict{
	Lang:     LangJA,
	LangName: "日本語",

	Header:                "net-merge",
	ShowISPNames:          "プロバイダ名を表示",
	ShowISPNamesTip:       "各アダプタ経由で isp-api.net-merge.org（独自の照会サービス、ログなし）に問い合わせます。相手にはそのアダプタのグローバル IP が見えます。チェックを外すと無効になります。",
	UseAllAdapters:        "すべてのアダプタを使用",
	UseAllAdaptersTip:     "チェックあり：アプリを IPv4 に誘導してすべてのアダプタを使います。チェックなし：IPv6 を許可し、IPv6 のあるアダプタにトラフィックが流れます。",
	GameMode:              "ゲームモード",
	GameModeTip:           "ゲームや音声通話の UDP ストリームを検出し、新しいダウンロードがその回線を使わないようにします。",
	AutoPause:             "自動一時停止",
	AutoPauseTip:          "インターネットにつながる回線が 2 本未満になると自動で一時停止し、2 本目が復旧すると自動で再開します。手動での停止/開始は常に優先されます。",
	CoolDownPhone:         "スマホの発熱を抑える",
	CoolTipFormat:         "オフ：スマホのテザリングは全速のまま。オン：3 分以上の高負荷後、スマホのテザリングを %s に制限して冷えるまで休ませます。再起動後も設定は保持されます。",
	StartAtSignIn:         "サインイン時に起動",
	StartAtSignInTip:      "サインインすると自動で net-merge を起動します。パスワードや管理者プロンプトは出ません。",
	CheckForUpdates:       "アップデートを確認",
	CheckForUpdatesTip:    "起動時と 6 時間ごとに GitHub から最新リリース番号を確認します。",
	ShowSpeed:             "速度を表示",
	ShowSpeedTip:          "アイコンの横にダウンロード/アップロード速度を表示します。融合中は全回線の合計、一時停止中は既定回線の値です。",
	Megabytes:             "速度を MB/s で表示",
	MegabytesTip:          "オン：速度をメガバイト毎秒（MB/s）で表示します（多くのダウンロード画面と同じ）。オフ：メガビット毎秒（Mbps）で表示します。1 MB/s は 8 Mbps です。速度制限は Mbit/s のままです。",
	MenuSpeeds:            "メニューに速度をリアルタイム表示（デスクトップが重くなる場合あり）",
	StartMerging:          "融合を開始",
	PauseMerging:          "融合を一時停止",
	VersionTip:            "現在実行中の net-merge のバージョン（net-merge version と同じ）。クリックすると GitHub のリリースページを開きます。",
	UpdateAvailableSuffix: "（アップデートあり）",
	UpdateOutTipFormat:    "%s がリリースされました。クリックして変更点を確認し、アップデートしてください。",
	Quit:                  "終了",
	QuitTip:               "システム全体モードをオフにして終了します",
	Language:              "言語",
	Dashboard:             "Web ダッシュボード",
	DashboardTip:          "リアルタイムの速度を表示するページです。このコンピューターからしか開けず、設定の変更はできません。net-merge の GitHub からダウンロードし、このバージョンが想定するファイルと完全に一致するか確認します。",
	DashboardNote:         "任意、自己責任でご利用ください",
	DashboardInstall:      "ダッシュボードをインストール",
	DashboardInstalling:   "インストール中...",
	DashboardOpen:         "ダッシュボードを開く",
	DashboardRemove:       "ダッシュボードを削除",

	InternetCheck:        "接続チェック",
	InternetCheckTip:     "net-merge がインターネットに届いているかを確かめる方法です。接続が「インターネットなし」でも実際に Web が見られる場合は、別の方法を選んでください。",
	CheckDefault:         "Cloudflare + Google",
	CheckDefaultTip:      "各接続から 1.1.1.1 と 8.8.8.8 に接続します。",
	CheckMsApple:         "Microsoft + Apple",
	CheckMsAppleTip:      "1.1.1.1 などの公開 DNS アドレスを遮断するネットワーク向けです。",
	CheckAliDNS:          "AliDNS（中国）",
	CheckAliDNSTip:       "中国本土で利用できる 223.5.5.5 と 223.6.6.6 に接続します。",
	CheckNetDNS:          "ネットワークの DNS",
	CheckNetDNSTip:       "各接続がルーター・プロバイダー・スマートフォンから受け取った DNS サーバーに問い合わせます。",
	CheckCustomDNS:       "カスタム DNS",
	CheckCustomDNSTip:    "指定した DNS サーバーに問い合わせます：net-merge internet-check 223.5.5.5 119.29.29.29",
	CustomDNSFormat:      "カスタム DNS（%s）",
	CheckCustomNoServers: "カスタム DNS：net-merge internet-check に続けて DNS サーバーを指定してください",
	CheckSaveErrorPrefix: "接続チェック：",

	RowCapTip:       "このアダプタの速度を制限します（ダウンロードとアップロード）",
	Unlimited:       "無制限",
	CapTip:          "このアダプタのダウンロード/アップロードを %s に制限します。すべてのフローに適用され、即時に反映されます。",
	NoCapTip:        "制限なし：アダプタは全速を使用できます。",
	MbitPerSec:      "Mbit/s",
	CustomCap:       "カスタム...",
	CustomCapTip:    "速度を Mbit/s で入力します（例: 80）。0、off、unlimited で制限を解除します。",
	CustomCapPrompt: "%s の速度制限（Mbit/s、0 で無制限）:",

	TurningOn:     "起動中...",
	ErrorPrefix:   "エラー：",
	HeaderFormat:  "%s  ·  ↓%s ↑%s%s",
	StateMerging:  "融合中",
	StatePaused:   "一時停止中",
	PausedOneConn: "一時停止中：回線が 1 本のみ",

	MaxLabel:     "上限 ",
	CoolingLabel: "冷却中 ",
	RowStateSep:  "  - ",

	UnitMbps: " Mbps",
	UnitMBps: " MB/s",

	TooltipHeadFormat: "net-merge · %s",
	TooltipTotal:      "合計 ",
	TooltipNoNet:      "（ネットなし）",

	StUp:         "接続中",
	StNoInternet: "インターネットなし",
	StChecking:   "確認中",
}

// ---------------------------------------------------------------------------
// French
// ---------------------------------------------------------------------------

var fr = Dict{
	Lang:     LangFR,
	LangName: "Français",

	Header:                "net-merge",
	ShowISPNames:          "Afficher les opérateurs",
	ShowISPNamesTip:       "Interroge isp-api.net-merge.org (notre propre service, sans journalisation) via chaque adaptateur ; il voit l'IP publique de cet adaptateur. Désactivez en décochant.",
	UseAllAdapters:        "Utiliser tous les adaptateurs",
	UseAllAdaptersTip:     "Coché : les applications sont dirigées en IPv4 pour utiliser tous les adaptateurs. Décoché : IPv6 est autorisé et le trafic ne passe que par les adaptateurs qui en ont.",
	GameMode:              "Mode jeu",
	GameModeTip:           "Détecte les flux UDP de jeu ou de voix en cours et évite de lancer de nouveaux téléchargements sur cette connexion.",
	AutoPause:             "Pause automatique",
	AutoPauseTip:          "Met en pause la fusion d'elle-même quand moins de deux connexions ont internet, et la relance quand une seconde fonctionne. Une pause ou un démarrage manuel prime toujours.",
	CoolDownPhone:         "Refroidir le téléphone",
	CoolTipFormat:         "Désactivé : un point d'accès mobile garde sa vitesse maximale. Activé : après 3 minutes d'utilisation intensive, le point d'accès mobile est plafonné à %s jusqu'à ce qu'il se repose, pour le garder plus frais. Mémorisé après redémarrage.",
	StartAtSignIn:         "Démarrer à la connexion",
	StartAtSignInTip:      "Démarre net-merge à la connexion, sans mot de passe ni invite d'administrateur.",
	CheckForUpdates:       "Vérifier les mises à jour",
	CheckForUpdatesTip:    "Interroge GitHub pour le dernier numéro de version au démarrage et toutes les 6 heures.",
	ShowSpeed:             "Afficher la vitesse",
	ShowSpeedTip:          "Affiche la vitesse de téléchargement et d'envoi à côté de l'icône : toutes les connexions en fusion, la connexion par défaut en pause.",
	Megabytes:             "Vitesses en Mo/s",
	MegabytesTip:          "Activé : les vitesses s'affichent en mégaoctets par seconde (Mo/s), comme dans la plupart des fenêtres de téléchargement. Désactivé : en mégabits par seconde (Mbps). 1 Mo/s = 8 Mbps. Les limites de vitesse restent en Mbit/s.",
	MenuSpeeds:            "Vitesses en direct dans le menu (peut ralentir le bureau)",
	StartMerging:          "Démarrer la fusion",
	PauseMerging:          "Suspendre la fusion",
	VersionTip:            "La version de net-merge en cours (identique à net-merge version). Cliquez pour ouvrir la page de release sur GitHub.",
	UpdateAvailableSuffix: " (mise à jour disponible)",
	UpdateOutTipFormat:    "%s est sorti. Cliquez pour voir les changements et mettre à jour.",
	Quit:                  "Quitter",
	QuitTip:               "Désactive le mode système et quitte",
	Language:              "Langue",
	Dashboard:             "Tableau de bord web",
	DashboardTip:          "Une page avec les débits en direct, que seul cet ordinateur peut ouvrir. Elle ne peut rien modifier. L'installation la télécharge depuis le GitHub de net-merge et vérifie que c'est exactement le fichier attendu par cette version.",
	DashboardNote:         "Facultatif, à vos risques",
	DashboardInstall:      "Installer le tableau de bord",
	DashboardInstalling:   "Installation...",
	DashboardOpen:         "Ouvrir le tableau de bord",
	DashboardRemove:       "Supprimer le tableau de bord",

	InternetCheck:        "Test de connexion",
	InternetCheckTip:     "Comment net-merge vérifie qu'une connexion atteint Internet. Choisissez-en un autre si une connexion indique « pas d'internet » alors que les sites s'ouvrent.",
	CheckDefault:         "Cloudflare + Google",
	CheckDefaultTip:      "Se connecte à 1.1.1.1 et 8.8.8.8 via chaque connexion.",
	CheckMsApple:         "Microsoft + Apple",
	CheckMsAppleTip:      "Pour les réseaux qui bloquent les adresses DNS publiques comme 1.1.1.1.",
	CheckAliDNS:          "AliDNS (Chine)",
	CheckAliDNSTip:       "Se connecte à 223.5.5.5 et 223.6.6.6, qui fonctionnent en Chine continentale.",
	CheckNetDNS:          "DNS du réseau",
	CheckNetDNSTip:       "Interroge le serveur DNS que chaque connexion a reçu de son routeur, de son FAI ou du téléphone.",
	CheckCustomDNS:       "DNS personnalisé",
	CheckCustomDNSTip:    "Interroge les serveurs DNS de votre choix : net-merge internet-check 223.5.5.5 119.29.29.29",
	CustomDNSFormat:      "DNS personnalisé (%s)",
	CheckCustomNoServers: "DNS personnalisé : lancez net-merge internet-check suivi de vos serveurs DNS",
	CheckSaveErrorPrefix: "test de connexion : ",

	RowCapTip:       "Cliquez pour plafonner la vitesse de cet adaptateur (réception et envoi)",
	Unlimited:       "Illimité",
	CapTip:          "Plafonne cet adaptateur à %s pour la réception et l'envoi, sur tous ses flux. Prend effet immédiatement.",
	NoCapTip:        "Pas de plafond : l'adaptateur peut utiliser toute sa vitesse.",
	MbitPerSec:      "Mbit/s",
	CustomCap:       "Personnalisé...",
	CustomCapTip:    "Saisissez une vitesse en Mbit/s, par exemple 80. 0, off ou unlimited retire le plafond.",
	CustomCapPrompt: "Plafond pour %s, en Mbit/s (0 pour illimité) :",

	TurningOn:     "Activation...",
	ErrorPrefix:   "Erreur : ",
	HeaderFormat:  "%s  ·  ↓%s ↑%s%s",
	StateMerging:  "Fusion",
	StatePaused:   "Suspendu",
	PausedOneConn: "Suspendu : une seule connexion",

	MaxLabel:     "max ",
	CoolingLabel: "refroidissement ",
	RowStateSep:  "  - ",

	UnitMbps: " Mbps",
	UnitMBps: " Mo/s",

	TooltipHeadFormat: "net-merge · %s",
	TooltipTotal:      "Total ",
	TooltipNoNet:      "(pas de net)",

	StUp:         "en ligne",
	StNoInternet: "pas d'internet",
	StChecking:   "vérification",
}

// ---------------------------------------------------------------------------
// German
// ---------------------------------------------------------------------------

var de = Dict{
	Lang:     LangDE,
	LangName: "Deutsch",

	Header:                "net-merge",
	ShowISPNames:          "Anbieternamen anzeigen",
	ShowISPNamesTip:       "Fragt isp-api.net-merge.org (unser eigener Dienst, ohne Protokolle) über jeden Adapter ab; er sieht die öffentliche IP dieses Adapters. Eingeschaltet, bis Sie das Häkchen entfernen.",
	UseAllAdapters:        "Alle Adapter verwenden",
	UseAllAdaptersTip:     "Ausgewählt: Apps werden nach IPv4 geschickt, damit jeder Adapter genutzt wird. Nicht ausgewählt: IPv6 ist erlaubt, Daten laufen nur über Adapter mit IPv6.",
	GameMode:              "Spielmodus",
	GameModeTip:           "Erkennt aktive Spiel- oder Sprach-UDP-Streams und hält neue Downloads von dieser Verbindung fern.",
	AutoPause:             "Automatische Pause",
	AutoPauseTip:          "Hält die Fusion automatisch an, wenn weniger als zwei Verbindungen Internet haben, und startet sie neu, wenn eine zweite funktioniert. Manuelles Pausieren/Starten hat immer Vorrang.",
	CoolDownPhone:         "Telefon kühlen",
	CoolTipFormat:         "Aus: Ein Handy-Hotspot behält volle Geschwindigkeit. Ein: Nach 3 Minuten starker Nutzung wird der Hotspot auf %s begrenzt, bis er sich ausruhen konnte — zur Kühlung. Nach Neustart gespeichert.",
	StartAtSignIn:         "Bei Anmeldung starten",
	StartAtSignInTip:      "Startet net-merge bei der Anmeldung, ohne Passwort oder Admin-Prompt.",
	CheckForUpdates:       "Auf Updates prüfen",
	CheckForUpdatesTip:    "Fragt GitHub nach der neuesten Release-Nummer beim Start und alle 6 Stunden.",
	ShowSpeed:             "Geschwindigkeit anzeigen",
	ShowSpeedTip:          "Zeigt Download- und Upload-Geschwindigkeit neben dem Icon: alle Verbindungen während der Fusion, die Standardverbindung bei Pause.",
	Megabytes:             "Geschwindigkeit in MB/s",
	MegabytesTip:          "Ein: Geschwindigkeiten in Megabyte pro Sekunde (MB/s), wie in den meisten Download-Fenstern. Aus: in Megabit pro Sekunde (Mbps). 1 MB/s sind 8 Mbps. Tempolimits bleiben in Mbit/s.",
	MenuSpeeds:            "Live-Geschwindigkeit im Menü (kann den Desktop verlangsamen)",
	StartMerging:          "Fusion starten",
	PauseMerging:          "Fusion pausieren",
	VersionTip:            "Die laufende net-merge-Version (gleich wie net-merge version). Klicken Sie, um die Release-Seite auf GitHub zu öffnen.",
	UpdateAvailableSuffix: " (Update verfügbar)",
	UpdateOutTipFormat:    "%s ist erschienen. Klicken Sie, um Änderungen zu sehen und zu aktualisieren.",
	Quit:                  "Beenden",
	QuitTip:               "Schaltet den systemweiten Modus aus und beendet",
	Language:              "Sprache",
	Dashboard:             "Web-Dashboard",
	DashboardTip:          "Eine Seite mit aktuellen Geschwindigkeiten, die nur dieser Computer öffnen kann. Sie kann nichts ändern. Beim Installieren wird sie von net-merges GitHub geladen und geprüft, ob es genau die Datei ist, die diese Version erwartet.",
	DashboardNote:         "Optional, auf eigenes Risiko",
	DashboardInstall:      "Dashboard installieren",
	DashboardInstalling:   "Wird installiert...",
	DashboardOpen:         "Dashboard öffnen",
	DashboardRemove:       "Dashboard entfernen",

	InternetCheck:        "Internet-Check",
	InternetCheckTip:     "Wie net-merge prüft, ob ein Adapter das Internet erreicht. Wählen Sie einen anderen, wenn ein Adapter „kein Internet“ zeigt, obwohl Webseiten darauf funktionieren.",
	CheckDefault:         "Cloudflare + Google",
	CheckDefaultTip:      "Verbindet sich über jeden Adapter mit 1.1.1.1 und 8.8.8.8.",
	CheckMsApple:         "Microsoft + Apple",
	CheckMsAppleTip:      "Für Netzwerke, die öffentliche DNS-Adressen wie 1.1.1.1 blockieren.",
	CheckAliDNS:          "AliDNS (China)",
	CheckAliDNSTip:       "Verbindet sich mit 223.5.5.5 und 223.6.6.6, die in Festlandchina funktionieren.",
	CheckNetDNS:          "DNS des Netzwerks",
	CheckNetDNSTip:       "Fragt den DNS-Server, den jeder Adapter von Router, Provider oder Telefon bekommen hat.",
	CheckCustomDNS:       "Eigener DNS",
	CheckCustomDNSTip:    "Fragt von Ihnen gewählte DNS-Server: net-merge internet-check 223.5.5.5 119.29.29.29",
	CustomDNSFormat:      "Eigener DNS (%s)",
	CheckCustomNoServers: "Eigener DNS: führen Sie net-merge internet-check aus, gefolgt von Ihren DNS-Servern",
	CheckSaveErrorPrefix: "Internet-Check: ",

	RowCapTip:       "Klicken, um die Geschwindigkeit dieses Adapters zu begrenzen (Download und Upload)",
	Unlimited:       "Unbegrenzt",
	CapTip:          "Begrenzt diesen Adapter auf %s für Downloads und Uploads, über alle Flows hinweg. Tritt sofort in Kraft.",
	NoCapTip:        "Keine Begrenzung: Der Adapter darf volle Geschwindigkeit nutzen.",
	MbitPerSec:      "Mbit/s",
	CustomCap:       "Eigene...",
	CustomCapTip:    "Geschwindigkeit in Mbit/s eingeben, zum Beispiel 80. 0, off oder unlimited hebt die Begrenzung auf.",
	CustomCapPrompt: "Begrenzung für %s, in Mbit/s (0 für unbegrenzt):",

	TurningOn:     "Wird aktiviert...",
	ErrorPrefix:   "Fehler: ",
	HeaderFormat:  "%s  ·  ↓%s ↑%s%s",
	StateMerging:  "Fusion",
	StatePaused:   "Pausiert",
	PausedOneConn: "Pausiert: Eine Verbindung",

	MaxLabel:     "max ",
	CoolingLabel: "Kühlung ",
	RowStateSep:  "  - ",

	UnitMbps: " Mbps",
	UnitMBps: " MB/s",

	TooltipHeadFormat: "net-merge · %s",
	TooltipTotal:      "Gesamt ",
	TooltipNoNet:      "(kein Netz)",

	StUp:         "verbunden",
	StNoInternet: "kein Internet",
	StChecking:   "Prüfung",
}

// ---------------------------------------------------------------------------
// Spanish
// ---------------------------------------------------------------------------

var es = Dict{
	Lang:     LangES,
	LangName: "Español",

	Header:                "net-merge",
	ShowISPNames:          "Mostrar nombres de operador",
	ShowISPNamesTip:       "Consulta isp-api.net-merge.org (nuestro propio servicio, sin registros) a través de cada adaptador; ve la IP pública de ese adaptador. Desactívalo desmarcando.",
	UseAllAdapters:        "Usar todos los adaptadores",
	UseAllAdaptersTip:     "Marcado: las apps se envían por IPv4 para usar cada adaptador. Desmarcado: IPv6 está permitido y el tráfico solo pasa por los adaptadores que lo tienen.",
	GameMode:              "Modo juego",
	GameModeTip:           "Detecta flujos UDP de juego o voz activos y evita que nuevas descargas usen esa conexión.",
	AutoPause:             "Pausa automática",
	AutoPauseTip:          "Pausa la fusión por sí sola cuando menos de dos conexiones tienen internet, y la reinicia cuando una segunda funciona. Pausar o iniciar manualmente siempre gana.",
	CoolDownPhone:         "Enfriar el teléfono",
	CoolTipFormat:         "Desactivado: un punto de acceso móvil mantiene su velocidad completa. Activado: después de 3 minutos de uso intenso, el punto de acceso móvil se limita a %s hasta que descanse, para que se enfríe. Se guarda tras reiniciar.",
	StartAtSignIn:         "Abrir al iniciar sesión",
	StartAtSignInTip:      "Inicia net-merge al iniciar sesión, sin contraseña ni aviso de administrador.",
	CheckForUpdates:       "Buscar actualizaciones",
	CheckForUpdatesTip:    "Pregunta a GitHub por el número de versión más reciente al inicio y cada 6 horas.",
	ShowSpeed:             "Mostrar velocidad",
	ShowSpeedTip:          "Muestra la velocidad de descarga y carga junto al icono: todas las conexiones mientras fusiona, la predeterminada mientras está pausado.",
	Megabytes:             "Velocidad en MB/s",
	MegabytesTip:          "Activado: las velocidades se muestran en megabytes por segundo (MB/s), como en la mayoría de las ventanas de descarga. Desactivado: en megabits por segundo (Mbps). 1 MB/s son 8 Mbps. Los límites de velocidad siguen en Mbit/s.",
	MenuSpeeds:            "Velocidad en vivo en el menú (puede ralentizar el escritorio)",
	StartMerging:          "Iniciar fusión",
	PauseMerging:          "Pausar fusión",
	VersionTip:            "La versión de net-merge en ejecución (igual que net-merge version). Haz clic para abrir la página de release en GitHub.",
	UpdateAvailableSuffix: " (Actualización disponible)",
	UpdateOutTipFormat:    "%s ha salido. Haz clic para ver qué cambió y actualizar.",
	Quit:                  "Salir",
	QuitTip:               "Apaga el modo a nivel del sistema y sale",
	Language:              "Idioma",
	Dashboard:             "Panel web",
	DashboardTip:          "Una página con velocidades en directo que solo este equipo puede abrir. No puede cambiar nada. Al instalarla se descarga del GitHub de net-merge y se comprueba que es exactamente el archivo que espera esta versión.",
	DashboardNote:         "Opcional, bajo tu responsabilidad",
	DashboardInstall:      "Instalar el panel",
	DashboardInstalling:   "Instalando...",
	DashboardOpen:         "Abrir el panel",
	DashboardRemove:       "Quitar el panel",

	InternetCheck:        "Comprobación de internet",
	InternetCheckTip:     "Cómo determina net-merge que una conexión llega a internet. Elige otra si una conexión muestra «sin internet» mientras los sitios web funcionan en ella.",
	CheckDefault:         "Cloudflare + Google",
	CheckDefaultTip:      "Se conecta a 1.1.1.1 y 8.8.8.8 a través de cada conexión.",
	CheckMsApple:         "Microsoft + Apple",
	CheckMsAppleTip:      "Para redes que bloquean direcciones DNS públicas como 1.1.1.1.",
	CheckAliDNS:          "AliDNS (China)",
	CheckAliDNSTip:       "Se conecta a 223.5.5.5 y 223.6.6.6, que funcionan en China continental.",
	CheckNetDNS:          "DNS de la red",
	CheckNetDNSTip:       "Consulta el servidor DNS que cada conexión recibió de su router, operador o teléfono.",
	CheckCustomDNS:       "DNS personalizado",
	CheckCustomDNSTip:    "Consulta los servidores DNS que elijas: net-merge internet-check 223.5.5.5 119.29.29.29",
	CustomDNSFormat:      "DNS personalizado (%s)",
	CheckCustomNoServers: "DNS personalizado: ejecuta net-merge internet-check seguido de tus servidores DNS",
	CheckSaveErrorPrefix: "comprobación de internet: ",

	RowCapTip:       "Haz clic para limitar la velocidad de este adaptador (descarga y carga)",
	Unlimited:       "Sin límite",
	CapTip:          "Limita este adaptador a %s para descargas y cargas, en todos sus flujos. Surte efecto de inmediato.",
	NoCapTip:        "Sin límite: el adaptador puede usar toda su velocidad.",
	MbitPerSec:      "Mbit/s",
	CustomCap:       "Personalizado...",
	CustomCapTip:    "Escribe una velocidad en Mbit/s, por ejemplo 80. 0, off o unlimited quita el límite.",
	CustomCapPrompt: "Límite para %s, en Mbit/s (0 para sin límite):",

	TurningOn:     "Activando...",
	ErrorPrefix:   "Error: ",
	HeaderFormat:  "%s  ·  ↓%s ↑%s%s",
	StateMerging:  "Fusionando",
	StatePaused:   "Pausado",
	PausedOneConn: "Pausado: una conexión",

	MaxLabel:     "máx ",
	CoolingLabel: "enfriando ",
	RowStateSep:  "  - ",

	UnitMbps: " Mbps",
	UnitMBps: " MB/s",

	TooltipHeadFormat: "net-merge · %s",
	TooltipTotal:      "Total ",
	TooltipNoNet:      "(sin red)",

	StUp:         "activa",
	StNoInternet: "sin internet",
	StChecking:   "comprobando",
}

// ---------------------------------------------------------------------------
// Registry
// ---------------------------------------------------------------------------

// dicts lets Set look a translation up by code.
var dicts = map[Lang]*Dict{
	LangEN:  &en,
	LangZH:  &zh,
	LangZHT: &zht,
	LangJA:  &ja,
	LangFR:  &fr,
	LangDE:  &de,
	LangES:  &es,
}

var current atomic.Pointer[Dict]

func init() {
	fallback()
	current.Store(&en)
}

// fallback iterates every non-English Dict and copies any blank string fields from the
// corresponding English field, so a half-finished translation never shows a blank menu.
func fallback() {
	enVal := reflect.ValueOf(en)
	for _, d := range dicts {
		if d.Lang == LangEN {
			continue
		}
		dv := reflect.ValueOf(d).Elem()
		for i := 0; i < dv.NumField(); i++ {
			f := dv.Field(i)
			if f.Kind() != reflect.String {
				continue
			}
			if f.String() == "" {
				ef := enVal.Field(i)
				if ef.Kind() == reflect.String && ef.String() != "" {
					f.SetString(ef.String())
				}
			}
		}
	}
}

// S returns the dictionary for the active language. It is safe to call from any goroutine.
func S() *Dict { return current.Load() }

// Current returns the active language code.
func Current() Lang { return current.Load().Lang }

// Set switches the active language. An unknown code is ignored (the old language stays).
func Set(l Lang) {
	if d, ok := dicts[l]; ok {
		current.Store(d)
	}
}

// Init picks the language: a saved, known code wins; otherwise the system is detected; otherwise
// English. It is meant to be called once at startup.
func Init(saved string) {
	if l := Parse(saved); l != "" {
		Set(l)
		return
	}
	Set(Detect())
}

// Parse maps user input ("en", "zh-CN", "中文", ...) to a known Lang, or "" if it isn't one.
// It first tries the full input (so "zh-tw" and "zh-TW" both resolve to LangZHT), then falls back
// to just the language prefix. Non-empty / non-legacy codes like "en_US" or "zh-Hans-CN" work too.
func Parse(s string) Lang {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	// Strip encoding: "zh-TW.UTF-8" → "zh-tw"
	if i := strings.IndexByte(s, '.'); i >= 0 {
		s = s[:i]
	}
	// Normalize underscores to dashes so "zh_TW" and "zh-TW" both match the same case labels.
	s = strings.ReplaceAll(s, "_", "-")

	switch s {
	// --- full-match codes first (must come before prefix strips) ---
	case "zh-tw", "zh-hk", "zh-mo":
		return LangZHT

		// --- prefix strip for everything else ---
	}
	lang := s
	if i := strings.IndexByte(lang, '-'); i >= 0 {
		lang = lang[:i]
	}
	switch lang {
	case "en":
		return LangEN
	case "zh":
		return LangZH
	case "zht":
		return LangZHT
	case "ja":
		return LangJA
	case "fr":
		return LangFR
	case "de":
		return LangDE
	case "es":
		return LangES
	}
	// Finally try native-language aliases that don't map to a prefix.
	switch s {
	case "english", "inglés", "ingles":
		return LangEN
	case "chinese", "中文", "简体中文", "simplified", "simplified-chinese":
		return LangZH
	case "taiwan", "hongkong", "繁體", "繁體中文", "traditional", "traditional-chinese":
		return LangZHT
	case "japanese", "日本語", "nihongo":
		return LangJA
	case "french", "français", "frances":
		return LangFR
	case "german", "deutsch", "aleman":
		return LangDE
	case "spanish", "español", "espanol":
		return LangES
	}
	return ""
}
