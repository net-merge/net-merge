// Package i18n holds the tray's user-facing text in more than one language and lets the running
// process switch language at once. English is the source of truth: a missing translation falls back
// to it, so a half-finished language never shows a blank menu.
package i18n

import (
	"sort"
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
	StartMerging          string
	PauseMerging          string
	VersionTip            string
	UpdateAvailableSuffix string // appended to the version line, e.g. " (Update Available)"
	UpdateOutTipFormat    string // %s = the newer version, e.g. "v0.4.0 is out..."
	Quit                  string
	QuitTip               string
	Language              string // the Language submenu row

	// Per-adapter speed cap submenu.
	RowCapTip  string // tooltip of the adapter row itself
	Unlimited  string
	CapTip     string // %s = "12.5 Mbit/s"
	NoCapTip   string
	MbitPerSec string // unit, e.g. "Mbit/s"

	// Header and state words.
	TurningOn     string
	ErrorPrefix   string // "Error: "
	HeaderFormat  string // "%s  ·  ↓%s ↑%s Mbps": state, down, up
	StateMerging  string
	StatePaused   string
	PausedOneConn string

	// Adapter row suffixes.
	MaxLabel     string // "max "
	CoolingLabel string // "cooling "
	RowStateSep  string // "  - " before the state word

	// Hover tooltip.
	TooltipHeadFormat string // "net-merge · %s": state
	TooltipMbps       string // " Mbps"
	TooltipTotal      string // "Total "
	TooltipNoNet      string // "(no net)"

	// Connection state words from the scheduler.
	StUp, StNoInternet, StChecking string

	// CLI command output (cmd/net-merge).
	CLI CLIDict
}

// CLIDict is the text the command-line interface prints. English values are kept byte-for-byte
// identical to the original literals, so the default English output and its tests do not change.
type CLIDict struct {
	Usage          string // the top-level help block
	UsageAutostart string
	UsageLimit     string
	ErrorPrefix    string // "error:" (lowercase, for die)

	ListNoAdapters string
	ListUse        string // "USE   %s  (index %d)\n"
	ListSkip       string // "skip  %s: %s\n"

	RunApproveUAC      string
	RunAlreadyRunning  string
	RunOn              string // logx: the banner while merging
	RunOff             string // logx: printed on stop
	RunCouldNotElevate string // "could not start elevated: %w"

	SocksListening string // logx: "net-merge SOCKS5 listening on %s\n"

	ControlNotRunningOff   string
	ControlNotRunningStart string // error
	ControlOn              string
	ControlOff             string
	ControlNoEffect        string // "sent %q but it did not take effect..."

	StatusOff string
	StatusOn  string // "net-merge is ON (%s, pid %d, up %s)\nIPv6: %s\n%s"

	LimitNone       string
	LimitApplied    string // "%s: %s.\n"
	LimitPending    string // "%s: %s. It takes effect the next time net-merge starts.\n"
	LimitUnlimited  string // "unlimited" (lowercase, in the limit list)
	LimitNotApplied string // "sent the limit, but the running instance did not apply it"

	Done string // "done."

	ErrMtu          string
	ErrNoIPv4       string
	ErrPhoneCool    string
	ErrIPv6         string
	ErrWeightFormat string // `want "Name=3", got %q`
	ErrWeightPos    string // "weight must be > 0 in %q"

	DescribePhoneHotspot string // "  (phone hotspot)"
	StatsGone            string // " (gone)"
	StatsLimit           string // "  limit "
	StatsPhone           string // "  phone"
	StatsCoolingAt       string // "  cooling at "

	AliasUsage    string
	AliasRemoved  string // "%s: display name removed.\n"
	AliasSet      string // "%s: display name is %s.\n"
	AliasNotSaved string // error: alias not applied by a running tray

	ISPNamesUsage  string
	ISPNamesResult string // "Show ISP Names is %s from the tray's next start.\n"

	TrayApproveAdmin   string
	TrayAlreadyRunning string
}

// State translates a connection state word from the scheduler ("up", "no internet", ...) into the
// current language. Unknown words are returned as-is, so a new state still shows something.
func State(s string) string {
	return S().state(s)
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
	ShowISPNamesTip:       "Asks ipwho.is (ipinfo.io as fallback) through each adapter; each service receives that adapter's public IP. On until you untick it.",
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
	StartMerging:          "Start Merging",
	PauseMerging:          "Pause Merging",
	VersionTip:            "The version of net-merge that is running (the same as net-merge version). Click to open the release page on GitHub.",
	UpdateAvailableSuffix: " (Update Available)",
	UpdateOutTipFormat:    "%s is out. Click to see what changed and update.",
	Quit:                  "Quit",
	QuitTip:               "Turns system-wide mode off and exits",
	Language:              "Language",

	RowCapTip:  "Click to cap this adapter's speed (download and upload)",
	Unlimited:  "Unlimited",
	CapTip:     "Cap this adapter at %s for downloads and uploads, across all of its flows. Takes effect immediately.",
	NoCapTip:   "No cap: the adapter may use its full speed.",
	MbitPerSec: "Mbit/s",

	TurningOn:     "Turning On...",
	ErrorPrefix:   "Error: ",
	HeaderFormat:  "%s  ·  ↓%s ↑%s Mbps",
	StateMerging:  "Merging",
	StatePaused:   "Paused",
	PausedOneConn: "Paused: One Connection",

	MaxLabel:     "max ",
	CoolingLabel: "cooling ",
	RowStateSep:  "  - ",

	TooltipHeadFormat: "net-merge · %s",
	TooltipMbps:       " Mbps",
	TooltipTotal:      "Total ",
	TooltipNoNet:      "(no net)",

	StUp:         "up",
	StNoInternet: "no internet",
	StChecking:   "checking",

	CLI: CLIDict{
		Usage: `net-merge: use all your network adapters at once.

  net-merge tray       tray icon: its menu turns system-wide ON/OFF and shows speeds
  net-merge run        system-wide ON in a console window (asks for admin/root); Ctrl+C or "off" turns it OFF
  net-merge on|off     turn system-wide mode on/off in a running tray (off also works for run)
  net-merge quit       turn it off and exit the tray
  net-merge status     show whether it is on, and per-adapter load (-waybar: for a waybar module)
  net-merge limit <adapter> <Mbit/s>   cap an adapter (0 or unlimited removes the cap)
  net-merge limit      list the saved speed limits
  net-merge alias <adapter> [name]   set a display name (omit name to remove it)
  net-merge isp-names on|off   show each connection's provider in the tray (on by default)
  net-merge socks      plain SOCKS5 proxy on 127.0.0.1:1080 (no admin, per-app)
  net-merge list       show detected adapters
  net-merge autostart on|off|status   start the tray at sign-in (Windows: no UAC prompt)
  net-merge cleanup    remove leftover routes after a crash (admin/root)
  net-merge install    macOS: sudo net-merge install lets the tray start without a password
  net-merge version

Flags for run/socks: -include "WiFi,Ethernet 3"  -weight "Name=3"  -auto-weight=false  -stats 5s
Phone hotspots: -phone-cooling (slow a phone down after long heavy use)  -phone-cool 20  -phone "Name"
`,
		UsageAutostart: "usage: net-merge autostart on|off|status",
		UsageLimit:     "usage: net-merge limit <adapter> <Mbit/s>   (0, off or unlimited removes the cap)",
		ErrorPrefix:    "error:",

		ListNoAdapters: "No usable adapters found.",
		ListUse:        "USE   %s  (index %d)\n",
		ListSkip:       "skip  %s: %s\n",

		RunApproveUAC:      "Approve the UAC prompt. System-wide mode runs in the new window; `net-merge off` turns it off.",
		RunAlreadyRunning:  "net-merge is already running (check the system tray, or run `net-merge off`).",
		RunOn:              "net-merge is ON: all IPv4 traffic is balanced across the adapters above. Ctrl+C or `net-merge off` to stop.\n",
		RunOff:             "net-merge is OFF.\n",
		RunCouldNotElevate: "could not start elevated: %w",

		SocksListening: "net-merge SOCKS5 listening on %s\n",

		ControlNotRunningOff:   "net-merge is not running (already off).",
		ControlNotRunningStart: "net-merge is not running; start it with `net-merge tray`",
		ControlOn:              "net-merge is ON.",
		ControlOff:             "net-merge is OFF.",
		ControlNoEffect:        "sent %q but it did not take effect (does this instance support it? run: net-merge tray)",

		StatusOff: "net-merge is OFF.",
		StatusOn:  "net-merge is ON (%s, pid %d, up %s)\nIPv6: %s\n%s",

		LimitNone:       "No speed limits set.",
		LimitApplied:    "%s: %s.\n",
		LimitPending:    "%s: %s. It takes effect the next time net-merge starts.\n",
		LimitUnlimited:  "unlimited",
		LimitNotApplied: "sent the limit, but the running instance did not apply it",

		Done: "done.",

		ErrMtu:          "-mtu must be between 1280 and 65535, got %d",
		ErrNoIPv4:       "no usable IPv4 adapters found (try: net-merge list)",
		ErrPhoneCool:    "-phone-cool must be between 0 and %.0f Mbit/s, got %v",
		ErrIPv6:         "-ipv6 must be auto, on or off, got %q",
		ErrWeightFormat: `want "Name=3", got %q`,
		ErrWeightPos:    "weight must be > 0 in %q",

		DescribePhoneHotspot: "  (phone hotspot)",
		StatsGone:            " (gone)",
		StatsLimit:           "  limit ",
		StatsPhone:           "  phone",
		StatsCoolingAt:       "  cooling at ",

		AliasUsage:    "usage: net-merge alias <adapter> [display name]   (omit the display name to remove it)",
		AliasRemoved:  "%s: display name removed.\n",
		AliasSet:      "%s: display name is %s.\n",
		AliasNotSaved: "sent the alias, but the running instance did not save it (it may need updating)",

		ISPNamesUsage:  "usage: net-merge isp-names on|off",
		ISPNamesResult: "Show ISP Names is %s from the tray's next start.\n",

		TrayApproveAdmin:   "Approve the admin prompt. Look for the net-merge icon in the system tray (^ overflow arrow) or menu bar.",
		TrayAlreadyRunning: "net-merge is already running.",
	},
}

// ---------------------------------------------------------------------------
// Simplified Chinese
// ---------------------------------------------------------------------------

var zh = Dict{
	Lang:     LangZH,
	LangName: "中文",

	Header:                "net-merge",
	ShowISPNames:          "显示运营商名称",
	ShowISPNamesTip:       "通过每个网卡询问 ipwho.is（失败时回退到 ipinfo.io）；每个服务只看到该网卡的公网 IP。取消勾选后关闭。",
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
	StartMerging:          "开始融合",
	PauseMerging:          "暂停融合",
	VersionTip:            "当前运行的 net-merge 版本（与 net-merge version 相同）。点击打开 GitHub 发布页。",
	UpdateAvailableSuffix: "（有更新）",
	UpdateOutTipFormat:    "%s 已发布。点击查看更新内容并升级。",
	Quit:                  "退出",
	QuitTip:               "关闭系统级模式并退出",
	Language:              "语言",

	RowCapTip:  "点击限制此网卡的速度（下载和上传）",
	Unlimited:  "不限制",
	CapTip:     "将此网卡的下载和上传速度限制为 %s，对其所有连接生效。立即生效。",
	NoCapTip:   "不限制：网卡可使用全部速度。",
	MbitPerSec: "Mbit/s",

	TurningOn:     "正在开启…",
	ErrorPrefix:   "错误：",
	HeaderFormat:  "%s  ·  ↓%s ↑%s Mbps",
	StateMerging:  "融合中",
	StatePaused:   "已暂停",
	PausedOneConn: "已暂停：仅一条连接",

	MaxLabel:     "上限 ",
	CoolingLabel: "降温中 ",
	RowStateSep:  "  - ",

	TooltipHeadFormat: "net-merge · %s",
	TooltipMbps:       " Mbps",
	TooltipTotal:      "总计 ",
	TooltipNoNet:      "（无网络）",

	StUp:         "正常",
	StNoInternet: "无网络",
	StChecking:   "检测中",

	CLI: CLIDict{
		Usage: `net-merge：同时使用你所有的网卡。

  net-merge tray       托盘图标：菜单可开关系统级模式并显示速度
  net-merge run        在控制台窗口中开启系统级模式（需要管理员/root）；Ctrl+C 或 "off" 关闭
  net-merge on|off     在运行中的托盘里开关系统级模式（off 也适用于 run）
  net-merge quit       关闭并退出托盘
  net-merge status     显示是否开启，以及各网卡负载（-waybar：供 waybar 模块使用）
  net-merge limit <网卡> <Mbit/s>   限制某网卡（0 或 unlimited 取消限制）
  net-merge limit      列出已保存的速度限制
  net-merge alias <网卡> [名称]   设置显示名称（省略名称则移除）
  net-merge isp-names on|off   在托盘中显示每条连接的运营商（默认开启）
  net-merge socks      在 127.0.0.1:1080 上提供纯 SOCKS5 代理（无需管理员，按应用）
  net-merge list       显示检测到的网卡
  net-merge autostart on|off|status   登录时启动托盘（Windows：无 UAC 提示）
  net-merge cleanup    崩溃后清除残留路由（管理员/root）
  net-merge install    macOS：sudo net-merge install 让托盘无需密码即可启动
  net-merge version

run/socks 的参数：-include "WiFi,Ethernet 3"  -weight "Name=3"  -auto-weight=false  -stats 5s
手机热点：-phone-cooling（长时间重度使用后放慢手机）  -phone-cool 20  -phone "名称"
`,
		UsageAutostart: "用法：net-merge autostart on|off|status",
		UsageLimit:     "用法：net-merge limit <网卡> <Mbit/s>   （0、off 或 unlimited 取消限制）",
		ErrorPrefix:    "错误：",

		ListNoAdapters: "未找到可用的网卡。",
		ListUse:        "使用   %s  （索引 %d）\n",
		ListSkip:       "跳过  %s: %s\n",

		RunApproveUAC:      "请批准 UAC 提权提示。系统级模式在新窗口中运行；用 `net-merge off` 关闭。",
		RunAlreadyRunning:  "net-merge 已在运行（查看系统托盘，或运行 `net-merge off`）。",
		RunOn:              "net-merge 已开启：所有 IPv4 流量已在上述网卡间均衡。按 Ctrl+C 或 `net-merge off` 停止。\n",
		RunOff:             "net-merge 已关闭。\n",
		RunCouldNotElevate: "无法以提权方式启动：%w",

		SocksListening: "net-merge SOCKS5 正在监听 %s\n",

		ControlNotRunningOff:   "net-merge 未运行（已关闭）。",
		ControlNotRunningStart: "net-merge 未运行；请用 `net-merge tray` 启动",
		ControlOn:              "net-merge 已开启。",
		ControlOff:             "net-merge 已关闭。",
		ControlNoEffect:        "已发送 %q，但未生效（该实例是否支持？运行：net-merge tray）",

		StatusOff: "net-merge 已关闭。",
		StatusOn:  "net-merge 已开启（%s，pid %d，运行 %s）\nIPv6：%s\n%s",

		LimitNone:       "未设置速度限制。",
		LimitApplied:    "%s：%s。\n",
		LimitPending:    "%s：%s。将在下次 net-merge 启动时生效。\n",
		LimitUnlimited:  "不限速",
		LimitNotApplied: "已发送限速，但运行中的实例未应用",

		Done: "完成。",

		ErrMtu:          "-mtu 必须在 1280 到 65535 之间，当前为 %d",
		ErrNoIPv4:       "未找到可用的 IPv4 网卡（试试：net-merge list）",
		ErrPhoneCool:    "-phone-cool 必须在 0 到 %.0f Mbit/s 之间，当前为 %v",
		ErrIPv6:         "-ipv6 必须为 auto、on 或 off，当前为 %q",
		ErrWeightFormat: `期望 "Name=3"，得到 %q`,
		ErrWeightPos:    "权重必须 > 0，位于 %q",

		DescribePhoneHotspot: "  （手机热点）",
		StatsGone:            " （已移除）",
		StatsLimit:           "  限速 ",
		StatsPhone:           "  手机",
		StatsCoolingAt:       "  降温至 ",

		AliasUsage:    "用法：net-merge alias <网卡> [显示名]   （省略显示名则移除）",
		AliasRemoved:  "%s：显示名已移除。\n",
		AliasSet:      "%s：显示名为 %s。\n",
		AliasNotSaved: "已发送别名，但运行中的实例未保存（可能需要更新）",

		ISPNamesUsage:  "用法：net-merge isp-names on|off",
		ISPNamesResult: "将从托盘下次启动起 %s 显示运营商名称。\n",

		TrayApproveAdmin:   "请批准管理员提权提示。在系统托盘（^ 溢出箭头）或菜单栏中查找 net-merge 图标。",
		TrayAlreadyRunning: "net-merge 已在运行。",
	},
}

// ---------------------------------------------------------------------------
// Traditional Chinese (zh-TW / zh-HK)
// ---------------------------------------------------------------------------

var zht = Dict{
	Lang:     LangZHT,
	LangName: "繁體中文",

	Header:                "net-merge",
	ShowISPNames:          "顯示電信業者名稱",
	ShowISPNamesTip:       "透過每張網卡詢問 ipwho.is（失敗時回退到 ipinfo.io）；每個服務只會看到該網卡的公網 IP。取消勾選後關閉。",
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
	StartMerging:          "開始融合",
	PauseMerging:          "暫停融合",
	VersionTip:            "目前執行的 net-merge 版本（與 net-merge version 相同）。點擊開啟 GitHub 發布頁。",
	UpdateAvailableSuffix: "（有更新）",
	UpdateOutTipFormat:    "%s 已發布。點擊查看更新內容並升級。",
	Quit:                  "結束",
	QuitTip:               "關閉系統級模式並結束程式",
	Language:              "語言",

	RowCapTip:  "點擊限制此網卡的速度（下載和上傳）",
	Unlimited:  "不限制",
	CapTip:     "將此網卡的下載和上傳速度限制為 %s，對其所有連線生效。立即生效。",
	NoCapTip:   "不限制：網卡可使用全部速度。",
	MbitPerSec: "Mbit/s",

	TurningOn:     "正在開啟…",
	ErrorPrefix:   "錯誤：",
	HeaderFormat:  "%s  ·  ↓%s ↑%s Mbps",
	StateMerging:  "融合中",
	StatePaused:   "已暫停",
	PausedOneConn: "已暫停：僅一條連線",

	MaxLabel:     "上限 ",
	CoolingLabel: "降溫中 ",
	RowStateSep:  "  - ",

	TooltipHeadFormat: "net-merge · %s",
	TooltipMbps:       " Mbps",
	TooltipTotal:      "總計 ",
	TooltipNoNet:      "（無網路）",

	StUp:         "正常",
	StNoInternet: "無網路",
	StChecking:   "偵測中",

	CLI: CLIDict{
		Usage: `net-merge：同時使用你所有的網卡。

  net-merge tray       系統列圖示：選單可開關系統級模式並顯示速度
  net-merge run        在主控台視窗中開啟系統級模式（需要管理員/root）；Ctrl+C 或 "off" 關閉
  net-merge on|off     在執行中的系統列裡開關系統級模式（off 也適用於 run）
  net-merge quit       關閉並結束系統列
  net-merge status     顯示是否開啟，以及各網卡負載（-waybar：供 waybar 模組使用）
  net-merge limit <網卡> <Mbit/s>   限制某網卡（0 或 unlimited 取消限制）
  net-merge limit      列出已儲存的速度限制
  net-merge alias <網卡> [名稱]   設定顯示名稱（省略名稱則移除）
  net-merge isp-names on|off   在系統列中顯示每條連線的電信業者（預設開啟）
  net-merge socks      在 127.0.0.1:1080 上提供純 SOCKS5 代理（無需管理員，按應用程式）
  net-merge list       顯示偵測到的網卡
  net-merge autostart on|off|status   登入時啟動系統列（Windows：無 UAC 提示）
  net-merge cleanup    崩潰後清除殘留路由（管理員/root）
  net-merge install    macOS：sudo net-merge install 讓系統列無需密碼即可啟動
  net-merge version

run/socks 的參數：-include "WiFi,Ethernet 3"  -weight "Name=3"  -auto-weight=false  -stats 5s
手機熱點：-phone-cooling（長時間重度使用後放慢手機）  -phone-cool 20  -phone "名稱"
`,
		UsageAutostart: "用法：net-merge autostart on|off|status",
		UsageLimit:     "用法：net-merge limit <網卡> <Mbit/s>   （0、off 或 unlimited 取消限制）",
		ErrorPrefix:    "錯誤：",

		ListNoAdapters: "未找到可用的網卡。",
		ListUse:        "使用   %s  （索引 %d）\n",
		ListSkip:       "跳過  %s: %s\n",

		RunApproveUAC:      "請核准 UAC 提權提示。系統級模式在新視窗中執行；用 `net-merge off` 關閉。",
		RunAlreadyRunning:  "net-merge 已在執行（查看系統列，或執行 `net-merge off`）。",
		RunOn:              "net-merge 已開啟：所有 IPv4 流量已在上述網卡間均衡。按 Ctrl+C 或 `net-merge off` 停止。\n",
		RunOff:             "net-merge 已關閉。\n",
		RunCouldNotElevate: "無法以提權方式啟動：%w",

		SocksListening: "net-merge SOCKS5 正在監聽 %s\n",

		ControlNotRunningOff:   "net-merge 未執行（已關閉）。",
		ControlNotRunningStart: "net-merge 未執行；請用 `net-merge tray` 啟動",
		ControlOn:              "net-merge 已開啟。",
		ControlOff:             "net-merge 已關閉。",
		ControlNoEffect:        "已傳送 %q，但未生效（該實例是否支援？執行：net-merge tray）",

		StatusOff: "net-merge 已關閉。",
		StatusOn:  "net-merge 已開啟（%s，pid %d，執行 %s）\nIPv6：%s\n%s",

		LimitNone:       "未設定速度限制。",
		LimitApplied:    "%s：%s。\n",
		LimitPending:    "%s：%s。將在下次 net-merge 啟動時生效。\n",
		LimitUnlimited:  "不限速",
		LimitNotApplied: "已傳送限速，但執行中的實例未套用",

		Done: "完成。",

		ErrMtu:          "-mtu 必須在 1280 到 65535 之間，目前為 %d",
		ErrNoIPv4:       "未找到可用的 IPv4 網卡（試試：net-merge list）",
		ErrPhoneCool:    "-phone-cool 必須在 0 到 %.0f Mbit/s 之間，目前為 %v",
		ErrIPv6:         "-ipv6 必須為 auto、on 或 off，目前為 %q",
		ErrWeightFormat: `期望 "Name=3"，得到 %q`,
		ErrWeightPos:    "權重必須 > 0，位於 %q",

		DescribePhoneHotspot: "  （手機熱點）",
		StatsGone:            " （已移除）",
		StatsLimit:           "  限速 ",
		StatsPhone:           "  手機",
		StatsCoolingAt:       "  降溫至 ",

		AliasUsage:    "用法：net-merge alias <網卡> [顯示名稱]   （省略顯示名稱則移除）",
		AliasRemoved:  "%s：顯示名稱已移除。\n",
		AliasSet:      "%s：顯示名稱為 %s。\n",
		AliasNotSaved: "已傳送別名，但執行中的實例未儲存（可能需要更新）",

		ISPNamesUsage:  "用法：net-merge isp-names on|off",
		ISPNamesResult: "將從系統列下次啟動起 %s 顯示電信業者名稱。\n",

		TrayApproveAdmin:   "請核准管理員提權提示。在系統列（^ 溢出箭頭）或功能表列中尋找 net-merge 圖示。",
		TrayAlreadyRunning: "net-merge 已在執行。",
	},
}

// ---------------------------------------------------------------------------
// Japanese
// ---------------------------------------------------------------------------

var ja = Dict{
	Lang:     LangJA,
	LangName: "日本語",

	Header:                "net-merge",
	ShowISPNames:          "プロバイダ名を表示",
	ShowISPNamesTip:       "各アダプタ経由で ipwho.is（失敗時は ipinfo.io）に問い合わせます。各サービスにはそのアダプタのグローバル IP が見えます。チェックを外すと無効になります。",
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
	StartMerging:          "融合を開始",
	PauseMerging:          "融合を一時停止",
	VersionTip:            "現在実行中の net-merge のバージョン（`net-merge version` と同じ）。クリックすると GitHub のリリースページを開きます。",
	UpdateAvailableSuffix: "（アップデートあり）",
	UpdateOutTipFormat:    "%s がリリースされました。クリックして変更点を確認し、アップデートしてください。",
	Quit:                  "終了",
	QuitTip:               "システム全体モードをオフにして終了します",
	Language:              "言語",

	RowCapTip:  "このアダプタの速度を制限します（ダウンロードとアップロード）",
	Unlimited:  "無制限",
	CapTip:     "このアダプタのダウンロード/アップロードを %s に制限します。すべてのフローに適用され、即時に反映されます。",
	NoCapTip:   "制限なし：アダプタは全速を使用できます。",
	MbitPerSec: "Mbit/s",

	TurningOn:     "起動中...",
	ErrorPrefix:   "エラー：",
	HeaderFormat:  "%s  ·  ↓%s ↑%s Mbps",
	StateMerging:  "融合中",
	StatePaused:   "一時停止中",
	PausedOneConn: "一時停止中：回線が 1 本のみ",

	MaxLabel:     "上限 ",
	CoolingLabel: "冷却中 ",
	RowStateSep:  "  - ",

	TooltipHeadFormat: "net-merge · %s",
	TooltipMbps:       " Mbps",
	TooltipTotal:      "合計 ",
	TooltipNoNet:      "（ネットなし）",

	StUp:         "接続中",
	StNoInternet: "インターネットなし",
	StChecking:   "確認中",

	CLI: CLIDict{
		Usage: `net-merge：すべてのネットワークアダプタを同時に使います。

  net-merge tray       システムトレイアイコン：メニューからシステム全体モードを ON/OFF し速度を表示
  net-merge run        コンソールウィンドウでシステム全体 ON（管理者/root が必要）；Ctrl+C または "off" で停止
  net-merge on|off     実行中のトレイからシステム全体モードを ON/OFF（off は run にも対応）
  net-merge quit       停止してトレイを終了
  net-merge status     ON/OFF と各アダプタの負荷を表示（-waybar：waybar モジュール用）
  net-merge limit <アダプタ> <Mbit/s>   アダプタを制限（0 または unlimited で解除）
  net-merge limit      保存済みの速度制限を一覧表示
  net-merge alias <アダプタ> [名前]   表示名を設定（名前を省略すると削除）
  net-merge isp-names on|off   トレイに各接続のプロバイダを表示（デフォルト ON）
  net-merge socks      127.0.0.1:1080 で素の SOCKS5 プロキシ（管理者不要、アプリ単位）
  net-merge list       検出されたアダプタを表示
  net-merge autostart on|off|status   サインイン時にトレイを起動（Windows：UAC プロンプトなし）
  net-merge cleanup    クラッシュ後の残留ルートを削除（管理者/root）
  net-merge install    macOS：sudo net-merge install でパスワードなし起動を許可
  net-merge version

run/socks のフラグ：-include "WiFi,Ethernet 3"  -weight "Name=3"  -auto-weight=false  -stats 5s
スマホテザリング：-phone-cooling（長時間の高負荷後にスマホを遅くする）  -phone-cool 20  -phone "名前"
`,
		UsageAutostart: "使い方：net-merge autostart on|off|status",
		UsageLimit:     "使い方：net-merge limit <アダプタ> <Mbit/s>   （0、off または unlimited で制限解除）",
		ErrorPrefix:    "エラー：",

		ListNoAdapters: "使用可能なアダプタが見つかりません。",
		ListUse:        "使用   %s  （index %d）\n",
		ListSkip:       "スキップ  %s: %s\n",

		RunApproveUAC:      "UAC プロンプトを許可してください。システム全体モードは新しいウィンドウで実行されます。`net-merge off` で停止できます。",
		RunAlreadyRunning:  "net-merge は既に実行中です（システムトレイを確認するか、`net-merge off` を実行）。",
		RunOn:              "net-merge は ON：すべての IPv4 トラフィックが上記アダプタ間で分散されています。Ctrl+C または `net-merge off` で停止。\n",
		RunOff:             "net-merge は OFF です。\n",
		RunCouldNotElevate: "管理者権限で起動できませんでした：%w",

		SocksListening: "net-merge SOCKS5 が %s でリッスン中\n",

		ControlNotRunningOff:   "net-merge は実行中ではありません（既に OFF）。",
		ControlNotRunningStart: "net-merge は実行中ではありません。`net-merge tray` で起動してください",
		ControlOn:              "net-merge は ON です。",
		ControlOff:             "net-merge は OFF です。",
		ControlNoEffect:        "`%s` を送信しましたが、反映されませんでした（このインスタンスは対応していますか？実行：net-merge tray）",

		StatusOff: "net-merge は OFF です。",
		StatusOn:  "net-merge は ON（%s、pid %d、起動 %s）\nIPv6：%s\n%s",

		LimitNone:       "速度制限は設定されていません。",
		LimitApplied:    "%s：%s。\n",
		LimitPending:    "%s：%s。次回 net-merge 起動時に適用されます。\n",
		LimitUnlimited:  "無制限",
		LimitNotApplied: "制限を送信しましたが、実行中のインスタンスが適用しませんでした",

		Done: "完了。",

		ErrMtu:          "-mtu は 1280～65535 の間である必要があります。現在値：%d",
		ErrNoIPv4:       "使用可能な IPv4 アダプタが見つかりません（試してください：net-merge list）",
		ErrPhoneCool:    "-phone-cool は 0～%.0f Mbit/s の間である必要があります。現在値：%v",
		ErrIPv6:         "-ipv6 は auto、on または off である必要があります。現在値：%q",
		ErrWeightFormat: `Name=3 のような形式が必要です。値：%q`,
		ErrWeightPos:    "%q のウェイトは 0 より大きい必要があります",

		DescribePhoneHotspot: "  （スマホテザリング）",
		StatsGone:            " （削除済み）",
		StatsLimit:           "  制限 ",
		StatsPhone:           "  スマホ",
		StatsCoolingAt:       "  冷却中 ",

		AliasUsage:    "使い方：net-merge alias <アダプタ> [表示名]   （表示名を省略すると削除）",
		AliasRemoved:  "%s：表示名を削除しました。\n",
		AliasSet:      "%s：表示名は %s です。\n",
		AliasNotSaved: "エイリアスを送信しましたが、実行中のインスタンスが保存しませんでした（更新が必要かもしれません）",

		ISPNamesUsage:  "使い方：net-merge isp-names on|off",
		ISPNamesResult: "プロバイダ名表示は次回トレイ起動時から %s になります。\n",

		TrayApproveAdmin:   "管理者プロンプトを許可してください。システムトレイ（^ 展開矢印）またはメニューバーで net-merge アイコンを探してください。",
		TrayAlreadyRunning: "net-merge は既に実行中です。",
	},
}

// ---------------------------------------------------------------------------
// French
// ---------------------------------------------------------------------------

var fr = Dict{
	Lang:     LangFR,
	LangName: "Français",

	Header:                "net-merge",
	ShowISPNames:          "Afficher les opérateurs",
	ShowISPNamesTip:       "Interroge ipwho.is (ipinfo.io si indisponible) via chaque adaptateur ; chaque service ne voit que l'IP publique de cet adaptateur. Désactivez en décochant.",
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
	StartMerging:          "Démarrer la fusion",
	PauseMerging:          "Suspendre la fusion",
	VersionTip:            "La version de net-merge en cours (identique à `net-merge version`). Cliquez pour ouvrir la page de release sur GitHub.",
	UpdateAvailableSuffix: " (mise à jour disponible)",
	UpdateOutTipFormat:    "%s est sorti. Cliquez pour voir les changements et mettre à jour.",
	Quit:                  "Quitter",
	QuitTip:               "Désactive le mode système et sort",
	Language:              "Langue",

	RowCapTip:  "Cliquez pour plafonner la vitesse de cet adaptateur (réception et envoi)",
	Unlimited:  "Illimité",
	CapTip:     "Plafonne cet adaptateur à %s pour la réception et l'envoi, sur tous ses flux. Prend effet immédiatement.",
	NoCapTip:   "Pas de plafond : l'adaptateur peut utiliser toute sa vitesse.",
	MbitPerSec: "Mbit/s",

	TurningOn:     "Activation...",
	ErrorPrefix:   "Erreur : ",
	HeaderFormat:  "%s  ·  ↓%s ↑%s Mbps",
	StateMerging:  "Fusion",
	StatePaused:   "Suspendu",
	PausedOneConn: "Suspendu : une seule connexion",

	MaxLabel:     "max ",
	CoolingLabel: "refroidissement ",
	RowStateSep:  "  - ",

	TooltipHeadFormat: "net-merge · %s",
	TooltipMbps:       " Mbps",
	TooltipTotal:      "Total ",
	TooltipNoNet:      "(pas de net)",

	StUp:         "en ligne",
	StNoInternet: "pas d'internet",
	StChecking:   "vérification",

	CLI: CLIDict{
		Usage: `net-merge : utilise toutes vos cartes réseau en même temps.

  net-merge tray       icône de la barre système : le menu active/désactive le mode système et affiche les vitesses
  net-merge run        mode système activé dans une fenêtre console (demande administrateur/root) ; Ctrl+C ou "off" l'arrête
  net-merge on|off     active/désactive le mode système depuis un tray en cours (off fonctionne aussi pour run)
  net-merge quit       désactive et quitte le tray
  net-merge status     affiche l'état et la charge par adaptateur (-waybar : pour un module waybar)
  net-merge limit <adaptateur> <Mbit/s>   plafonne un adaptateur (0 ou unlimited supprime le plafond)
  net-merge limit      liste les plafonds enregistrés
  net-merge alias <adaptateur> [nom]   définit un nom d'affichage (omettre le nom pour le supprimer)
  net-merge isp-names on|off   affiche l'opérateur de chaque connexion dans le tray (activé par défaut)
  net-merge socks      proxy SOCKS5 brut sur 127.0.0.1:1080 (pas d'admin, par application)
  net-merge list       affiche les adaptateurs détectés
  net-merge autostart on|off|status   démarre le tray à la connexion (Windows : pas d'invite UAC)
  net-merge cleanup    supprime les routes laissées par un crash (administrateur/root)
  net-merge install    macOS : sudo net-merge install permet au tray de démarrer sans mot de passe
  net-merge version

Options pour run/socks : -include "WiFi,Ethernet 3"  -weight "Nom=3"  -auto-weight=false  -stats 5s
Points d'accès mobile : -phone-cooling (ralentit le téléphone après une longue utilisation intensive)  -phone-cool 20  -phone "Nom"
`,
		UsageAutostart: "usage : net-merge autostart on|off|status",
		UsageLimit:     "usage : net-merge limit <adaptateur> <Mbit/s>   (0, off ou unlimited supprime le plafond)",
		ErrorPrefix:    "erreur :",

		ListNoAdapters: "Aucun adaptateur exploitable trouvé.",
		ListUse:        "UTILISER  %s  (index %d)\n",
		ListSkip:       "ignorer  %s : %s\n",

		RunApproveUAC:      "Approuvez l'invite UAC. Le mode système tourne dans la nouvelle fenêtre ; `net-merge off` l'arrête.",
		RunAlreadyRunning:  "net-merge tourne déjà (regardez dans la barre système, ou lancez `net-merge off`).",
		RunOn:              "net-merge est ON : tout le trafic IPv4 est équilibré entre les adaptateurs ci-dessus. Ctrl+C ou `net-merge off` pour arrêter.\n",
		RunOff:             "net-merge est OFF.\n",
		RunCouldNotElevate: "impossible de démarrer avec élévation : %w",

		SocksListening: "net-merge SOCKS5 en écoute sur %s\n",

		ControlNotRunningOff:   "net-merge ne tourne pas (déjà arrêté).",
		ControlNotRunningStart: "net-merge ne tourne pas ; démarrez-le avec `net-merge tray`",
		ControlOn:              "net-merge est ON.",
		ControlOff:             "net-merge est OFF.",
		ControlNoEffect:        "`%q` envoyé mais ça n'a pas pris effet (cette instance le supporte-t-elle ? lancez : net-merge tray)",

		StatusOff: "net-merge est OFF.",
		StatusOn:  "net-merge est ON (%s, pid %d, démarré %s)\nIPv6 : %s\n%s",

		LimitNone:       "Aucun plafond de vitesse défini.",
		LimitApplied:    "%s : %s.\n",
		LimitPending:    "%s : %s. Prend effet au prochain démarrage de net-merge.\n",
		LimitUnlimited:  "illimité",
		LimitNotApplied: "plafond envoyé mais l'instance en cours ne l'a pas appliqué",

		Done: "terminé.",

		ErrMtu:          "-mtu doit être entre 1280 et 65535, valeur %d",
		ErrNoIPv4:       "aucun adaptateur IPv4 exploitable (essayez : net-merge list)",
		ErrPhoneCool:    "-phone-cool doit être entre 0 et %.0f Mbit/s, valeur %v",
		ErrIPv6:         "-ipv6 doit être auto, on ou off, valeur %q",
		ErrWeightFormat: `veut "Nom=3", reçu %q`,
		ErrWeightPos:    "le poids doit être > 0 dans %q",

		DescribePhoneHotspot: "  (point d'accès mobile)",
		StatsGone:            " (supprimé)",
		StatsLimit:           "  plafond ",
		StatsPhone:           "  mobile",
		StatsCoolingAt:       "  refroidissement à ",

		AliasUsage:    "usage : net-merge alias <adaptateur> [nom d'affichage]   (omettre le nom pour le supprimer)",
		AliasRemoved:  "%s : nom d'affichage supprimé.\n",
		AliasSet:      "%s : nom d'affichage est %s.\n",
		AliasNotSaved: "alias envoyé mais l'instance en cours ne l'a pas enregistré (peut-être besoin de mise à jour)",

		ISPNamesUsage:  "usage : net-merge isp-names on|off",
		ISPNamesResult: "L'affichage des opérateurs sera %s au prochain démarrage du tray.\n",

		TrayApproveAdmin:   "Approuvez l'invite administrateur. Cherchez l'icône net-merge dans la barre système (flèche ^) ou la barre des menus.",
		TrayAlreadyRunning: "net-merge tourne déjà.",
	},
}

// ---------------------------------------------------------------------------
// German
// ---------------------------------------------------------------------------

var de = Dict{
	Lang:     LangDE,
	LangName: "Deutsch",

	Header:                "net-merge",
	ShowISPNames:          "Anbieternamen anzeigen",
	ShowISPNamesTip:       "Fragt ipwho.is (ipinfo.io als Fallback) über jeden Adapter ab ; jeder Dienst sieht nur die öffentliche IP dieses Adapters. Deaktivieren Sie durch Abwählen.",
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
	StartMerging:          "Fusion starten",
	PauseMerging:          "Fusion pausieren",
	VersionTip:            "Die laufende net-merge-Version (gleich wie `net-merge version`). Klicken Sie, um die Release-Seite auf GitHub zu öffnen.",
	UpdateAvailableSuffix: " (Update verfügbar)",
	UpdateOutTipFormat:    "%s ist erschienen. Klicken Sie, um Änderungen zu sehen und zu aktualisieren.",
	Quit:                  "Beenden",
	QuitTip:               "Schaltet den systemweiten Modus aus und beendet",
	Language:              "Sprache",

	RowCapTip:  "Klicken, um die Geschwindigkeit dieses Adapters zu begrenzen (Download und Upload)",
	Unlimited:  "Unbegrenzt",
	CapTip:     "Begrenzt diesen Adapter auf %s für Downloads und Uploads, über alle Flows hinweg. Tritt sofort in Kraft.",
	NoCapTip:   "Keine Begrenzung: Der Adapter darf volle Geschwindigkeit nutzen.",
	MbitPerSec: "Mbit/s",

	TurningOn:     "Wird aktiviert...",
	ErrorPrefix:   "Fehler: ",
	HeaderFormat:  "%s  ·  ↓%s ↑%s Mbps",
	StateMerging:  "Fusion",
	StatePaused:   "Pausiert",
	PausedOneConn: "Pausiert: Eine Verbindung",

	MaxLabel:     "max ",
	CoolingLabel: "Kühlung ",
	RowStateSep:  "  - ",

	TooltipHeadFormat: "net-merge · %s",
	TooltipMbps:       " Mbps",
	TooltipTotal:      "Gesamt ",
	TooltipNoNet:      "(kein Net)",

	StUp:         "verbunden",
	StNoInternet: "kein Internet",
	StChecking:   "Prüfung",

	CLI: CLIDict{
		Usage: `net-merge: nutze alle deine Netzwerkadapter gleichzeitig.

  net-merge tray       Tray-Icon: Das Menü schaltet den systemweiten Modus ein/aus und zeigt Geschwindigkeiten
  net-merge run        systemweit EIN in einem Konsolenfenster (fragt nach Admin/root); Ctrl+C oder "off" schaltet AUS
  net-merge on|off     schaltet den systemweiten Modus in einem laufenden Tray ein/aus (off funktioniert auch für run)
  net-merge quit       schaltet aus und beendet den Tray
  net-merge status     zeigt den Status und die Last pro Adapter (-waybar: für ein Waybar-Modul)
  net-merge limit <adapter> <Mbit/s>   begrenzt einen Adapter (0 oder unlimited hebt die Begrenzung auf)
  net-merge limit      listet gespeicherte Geschwindigkeitsgrenzen auf
  net-merge alias <adapter> [Name]   setzt einen Anzeigenamen (weglassen, um ihn zu entfernen)
  net-merge isp-names on|off   zeigt den Anbieter jeder Verbindung im Tray (standardmäßig ein)
  net-merge socks      einfacher SOCKS5-Proxy auf 127.0.0.1:1080 (kein Admin, pro App)
  net-merge list       zeigt erkannte Adapter
  net-merge autostart on|off|status   startet den Tray bei Anmeldung (Windows: kein UAC-Prompt)
  net-merge cleanup    entfernt übrig gebliebene Routen nach einem Absturz (Admin/root)
  net-merge install    macOS: sudo net-merge install erlaubt dem Tray passwortlosen Start
  net-merge version

Flags für run/socks: -include "WiFi,Ethernet 3"  -weight "Name=3"  -auto-weight=false  -stats 5s
Handy-Hotspots: -phone-cooling (Telefon nach langer starker Nutzung langsamer machen)  -phone-cool 20  -phone "Name"
`,
		UsageAutostart: "Verwendung: net-merge autostart on|off|status",
		UsageLimit:     "Verwendung: net-merge limit <adapter> <Mbit/s>   (0, off oder unlimited hebt die Begrenzung auf)",
		ErrorPrefix:    "Fehler:",

		ListNoAdapters: "Keine nutzbaren Adapter gefunden.",
		ListUse:        "NUTZEN %s  (Index %d)\n",
		ListSkip:       "überspr. %s: %s\n",

		RunApproveUAC:      "Bestätigen Sie den UAC-Prompt. Der systemweite Modus läuft im neuen Fenster; `net-merge off` schaltet ihn aus.",
		RunAlreadyRunning:  "net-merge läuft bereits (schauen Sie in den System-Tray, oder führen Sie `net-merge off` aus).",
		RunOn:              "net-merge ist EIN: gesamter IPv4-Verkehr ist über die obigen Adapter verteilt. Ctrl+C oder `net-merge off` zum Stoppen.\n",
		RunOff:             "net-merge ist AUS.\n",
		RunCouldNotElevate: "starten mit Erhöhung nicht möglich: %w",

		SocksListening: "net-merge SOCKS5 lauscht auf %s\n",

		ControlNotRunningOff:   "net-merge läuft nicht (bereits aus).",
		ControlNotRunningStart: "net-merge läuft nicht; starten Sie mit `net-merge tray`",
		ControlOn:              "net-merge ist EIN.",
		ControlOff:             "net-merge ist AUS.",
		ControlNoEffect:        "`%q` gesendet, aber es hat keine Wirkung gezeigt (unterstützt diese Instanz das? ausführen: net-merge tray)",

		StatusOff: "net-merge ist AUS.",
		StatusOn:  "net-merge ist EIN (%s, PID %d, hochgefahren %s)\nIPv6: %s\n%s",

		LimitNone:       "Keine Geschwindigkeitsgrenzen gesetzt.",
		LimitApplied:    "%s: %s.\n",
		LimitPending:    "%s: %s. Tritt beim nächsten Start von net-merge in Kraft.\n",
		LimitUnlimited:  "unbegrenzt",
		LimitNotApplied: "Begrenzung gesendet, aber die laufende Instanz hat sie nicht angewendet",

		Done: "fertig.",

		ErrMtu:          "-mtu muss zwischen 1280 und 65535 liegen, Wert %d",
		ErrNoIPv4:       "keine nutzbaren IPv4-Adapter gefunden (versuchen Sie: net-merge list)",
		ErrPhoneCool:    "-phone-cool muss zwischen 0 und %.0f Mbit/s liegen, Wert %v",
		ErrIPv6:         "-ipv6 muss auto, on oder off sein, Wert %q",
		ErrWeightFormat: `erwartet "Name=3", erhalten %q`,
		ErrWeightPos:    "Gewicht in %q muss > 0 sein",

		DescribePhoneHotspot: "  (Handy-Hotspot)",
		StatsGone:            " (entfernt)",
		StatsLimit:           "  Grenze ",
		StatsPhone:           "  Handy",
		StatsCoolingAt:       "  Kühlen bei ",

		AliasUsage:    "Verwendung: net-merge alias <adapter> [Anzeigename]   (weglassen, um ihn zu entfernen)",
		AliasRemoved:  "%s: Anzeigename entfernt.\n",
		AliasSet:      "%s: Anzeigename ist %s.\n",
		AliasNotSaved: "Alias gesendet, aber die laufende Instanz hat ihn nicht gespeichert (möglicherweise Update nötig)",

		ISPNamesUsage:  "Verwendung: net-merge isp-names on|off",
		ISPNamesResult: "Anbieteranzeige wird ab dem nächsten Tray-Start %s sein.\n",

		TrayApproveAdmin:   "Bestätigen Sie den Admin-Prompt. Suchen Sie das net-merge-Icon im System-Tray (^ Auswärtspfeil) oder in der Menüleiste.",
		TrayAlreadyRunning: "net-merge läuft bereits.",
	},
}

// ---------------------------------------------------------------------------
// Spanish
// ---------------------------------------------------------------------------

var es = Dict{
	Lang:     LangES,
	LangName: "Español",

	Header:                "net-merge",
	ShowISPNames:          "Mostrar nombres de operador",
	ShowISPNamesTip:       "Consulta ipwho.is (ipinfo.io como alternativa) a través de cada adaptador; cada servicio ve solo la IP pública de ese adaptador. Desactívalo desmarcando.",
	UseAllAdapters:        "Usar todos los adaptadores",
	UseAllAdaptersTip:     "Marcado: las apps se envían por IPv4 para usar cada adaptador. Desmarcado: IPv6 está permitido y el tráfico solo pasa por los adaptadores que lo tienen.",
	GameMode:              "Modo juego",
	GameModeTip:           "Detecta flujos UDP de juego o voz activos y evita que nuevas descargas usen esa conexión.",
	AutoPause:             "Pausa automática",
	AutoPauseTip:          "Pausa la fusión por sí sola cuando menos de dos conexiones tienen internet, y la reinicia cuando una segunda funciona. Pausar o iniciar manualmente siempre gana.",
	CoolDownPhone:         "Enfriar el teléfono",
	CoolTipFormat:         "Desactivado: un punto de acceso móvil mantiene su velocidad completa. Activado: después de 3 minutos de uso intenso, el punto de acceso móvil se limita a %s hasta que descanse, para que se enfríe. Se guarda tras reiniciar.",
	StartAtSignIn:         "Iniciar al iniciar sesión",
	StartAtSignInTip:      "Inicia net-merge al iniciar sesión, sin contraseña ni aviso de administrador.",
	CheckForUpdates:       "Buscar actualizaciones",
	CheckForUpdatesTip:    "Pregunta a GitHub por el número de versión más reciente al inicio y cada 6 horas.",
	ShowSpeed:             "Mostrar velocidad",
	ShowSpeedTip:          "Muestra la velocidad de descarga y carga junto al icono: todas las conexiones mientras fusiona, la predeterminada mientras está pausado.",
	StartMerging:          "Iniciar fusión",
	PauseMerging:          "Pausar fusión",
	VersionTip:            "La versión de net-merge en ejecución (igual que `net-merge version`). Haz clic para abrir la página de release en GitHub.",
	UpdateAvailableSuffix: " (Actualización disponible)",
	UpdateOutTipFormat:    "%s ha salido. Haz clic para ver qué cambió y actualizar.",
	Quit:                  "Salir",
	QuitTip:               "Apaga el modo a nivel del sistema y sale",
	Language:              "Idioma",

	RowCapTip:  "Haz clic para limitar la velocidad de este adaptador (descarga y carga)",
	Unlimited:  "Sin límite",
	CapTip:     "Limita este adaptador a %s para descargas y cargas, en todos sus flujos. Surte efecto de inmediato.",
	NoCapTip:   "Sin límite: el adaptador puede usar toda su velocidad.",
	MbitPerSec: "Mbit/s",

	TurningOn:     "Activando...",
	ErrorPrefix:   "Error: ",
	HeaderFormat:  "%s  ·  ↓%s ↑%s Mbps",
	StateMerging:  "Fusionando",
	StatePaused:   "Pausado",
	PausedOneConn: "Pausado: una conexión",

	MaxLabel:     "máx ",
	CoolingLabel: "enfriando ",
	RowStateSep:  "  - ",

	TooltipHeadFormat: "net-merge · %s",
	TooltipMbps:       " Mbps",
	TooltipTotal:      "Total ",
	TooltipNoNet:      "(sin red)",

	StUp:         "activa",
	StNoInternet: "sin internet",
	StChecking:   "comprobando",

	CLI: CLIDict{
		Usage: `net-merge: usa todas tus tarjetas de red a la vez.

  net-merge tray       icono de la bandeja: su menú activa/desactiva el modo a nivel del sistema y muestra velocidades
  net-merge run        modo a nivel del sistema activado en una ventana de consola (pide admin/root); Ctrl+C o "off" lo apaga
  net-merge on|off     activa/desactiva el modo a nivel del sistema desde un tray en ejecución (off también funciona para run)
  net-merge quit       lo apaga y sale del tray
  net-merge status     muestra si está activo y la carga por adaptador (-waybar: para un módulo waybar)
  net-merge limit <adaptador> <Mbit/s>   limita un adaptador (0 o unlimited quita el límite)
  net-merge limit      lista los límites de velocidad guardados
  net-merge alias <adaptador> [nombre]   define un nombre visible (omite el nombre para quitarlo)
  net-merge isp-names on|off   muestra el proveedor de cada conexión en la bandeja (activado por defecto)
  net-merge socks      proxy SOCKS5 básico en 127.0.0.1:1080 (sin admin, por aplicación)
  net-merge list       muestra los adaptadores detectados
  net-merge autostart on|off|status   inicia la bandeja al iniciar sesión (Windows: sin aviso UAC)
  net-merge cleanup    elimina rutas sobrantes tras un fallo (admin/root)
  net-merge install    macOS: sudo net-merge install permite que la bandeja arranque sin contraseña
  net-merge version

Flags para run/socks: -include "WiFi,Ethernet 3"  -weight "Nombre=3"  -auto-weight=false  -stats 5s
Puntos de acceso móvil: -phone-cooling (ralentiza el teléfono tras uso intensivo prolongado)  -phone-cool 20  -phone "Nombre"
`,
		UsageAutostart: "uso: net-merge autostart on|off|status",
		UsageLimit:     "uso: net-merge limit <adaptador> <Mbit/s>   (0, off o unlimited quita el límite)",
		ErrorPrefix:    "error:",

		ListNoAdapters: "No se encontraron adaptadores utilizables.",
		ListUse:        "USAR  %s  (índice %d)\n",
		ListSkip:       "saltar  %s: %s\n",

		RunApproveUAC:      "Acepta el aviso UAC. El modo a nivel del sistema corre en la nueva ventana; `net-merge off` lo apaga.",
		RunAlreadyRunning:  "net-merge ya está corriendo (mira en la bandeja del sistema, o ejecuta `net-merge off`).",
		RunOn:              "net-merge está ENCENDIDO: todo el tráfico IPv4 se equilibra entre los adaptadores anteriores. Ctrl+C o `net-merge off` para detener.\n",
		RunOff:             "net-merge está APAGADO.\n",
		RunCouldNotElevate: "no se pudo iniciar con elevación: %w",

		SocksListening: "net-merge SOCKS5 escuchando en %s\n",

		ControlNotRunningOff:   "net-merge no está corriendo (ya apagado).",
		ControlNotRunningStart: "net-merge no está corriendo; inícialo con `net-merge tray`",
		ControlOn:              "net-merge está ENCENDIDO.",
		ControlOff:             "net-merge está APAGADO.",
		ControlNoEffect:        "`%q` enviado pero no tuvo efecto (¿esta instancia lo soporta? ejecuta: net-merge tray)",

		StatusOff: "net-merge está APAGADO.",
		StatusOn:  "net-merge está ENCENDIDO (%s, pid %d, encendido %s)\nIPv6: %s\n%s",

		LimitNone:       "No hay límites de velocidad definidos.",
		LimitApplied:    "%s: %s.\n",
		LimitPending:    "%s: %s. Surte efecto la próxima vez que se inicie net-merge.\n",
		LimitUnlimited:  "sin límite",
		LimitNotApplied: "límite enviado pero la instancia en ejecución no lo aplicó",

		Done: "listo.",

		ErrMtu:          "-mtu debe estar entre 1280 y 65535, valor %d",
		ErrNoIPv4:       "no se encontraron adaptadores IPv4 utilizables (prueba: net-merge list)",
		ErrPhoneCool:    "-phone-cool debe estar entre 0 y %.0f Mbit/s, valor %v",
		ErrIPv6:         "-ipv6 debe ser auto, on o off, valor %q",
		ErrWeightFormat: `quiere "Nombre=3", recibió %q`,
		ErrWeightPos:    "el peso en %q debe ser > 0",

		DescribePhoneHotspot: "  (punto de acceso móvil)",
		StatsGone:            " (eliminado)",
		StatsLimit:           "  límite ",
		StatsPhone:           "  móvil",
		StatsCoolingAt:       "  enfriando a ",

		AliasUsage:    "uso: net-merge alias <adaptador> [nombre visible]   (omite el nombre para quitarlo)",
		AliasRemoved:  "%s: nombre visible eliminado.\n",
		AliasSet:      "%s: nombre visible es %s.\n",
		AliasNotSaved: "alias enviado pero la instancia en ejecución no lo guardó (podría necesitar actualización)",

		ISPNamesUsage:  "uso: net-merge isp-names on|off",
		ISPNamesResult: "El nombre de operador se %s a partir del próximo inicio de la bandeja.\n",

		TrayApproveAdmin:   "Acepta el aviso de administrador. Busca el icono de net-merge en la bandeja del sistema (flecha ^) o en la barra de menús.",
		TrayAlreadyRunning: "net-merge ya está corriendo.",
	},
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

// sortedLang is a small helper used to sort the values of dicts deterministically in tests.
func sortedLang[V any](m map[Lang]V) []Lang {
	out := make([]Lang, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

var current atomic.Pointer[Dict]

func init() { current.Store(&en) }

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
