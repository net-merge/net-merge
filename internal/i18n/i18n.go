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
