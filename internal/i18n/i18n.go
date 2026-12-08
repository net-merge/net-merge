// Package i18n holds the tray's user-facing text in more than one language and lets the running
// process switch language at once. English is the source of truth: a missing translation falls back
// to it, so a half-finished language never shows a blank menu.
package i18n

import (
	"strings"
	"sync/atomic"
)

// Lang is a language code net-merge ships a translation for.
type Lang string

const (
	LangEN Lang = "en" // English (the default and the fallback)
	LangZH Lang = "zh" // Simplified Chinese
)

// Dict is one language's text. Fields are read while the menu is drawn, so changing the language
// means swapping the whole Dict (see Set), never editing one in place.
type Dict struct {
	Lang Lang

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

	// The Language submenu's choices.
	LangEnglish string
	LangChinese string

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

var en = Dict{
	Lang: LangEN,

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

	LangEnglish: "English",
	LangChinese: "中文",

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
}

var zh = Dict{
	Lang: LangZH,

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

	LangEnglish: "English",
	LangChinese: "中文",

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
}

// dicts lets Set look a translation up by code.
var dicts = map[Lang]*Dict{
	LangEN: &en,
	LangZH: &zh,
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
func Parse(s string) Lang {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexByte(s, '_'); i >= 0 {
		s = s[:i]
	}
	if i := strings.IndexByte(s, '-'); i >= 0 {
		s = s[:i]
	}
	switch s {
	case "en", "english":
		return LangEN
	case "zh", "chinese", "中文", "简体中文":
		return LangZH
	default:
		return ""
	}
}
