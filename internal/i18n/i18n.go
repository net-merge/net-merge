// Package i18n is the interface language: English, or Simplified Chinese.
//
// English is the source language, so an English string is also the key: callers pass the English
// text and T returns it in the language chosen now. A string with no translation falls back to
// English, so adding a language can never leave a menu row blank.
package i18n

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
)

// ErrUnknown is a language name Parse does not know.
var ErrUnknown = errors.New("language must be en or zh")

// Lang is an interface language.
type Lang string

const (
	EN Lang = "en"
	ZH Lang = "zh"
)

// current is read on every draw (a menu row, a tooltip line), so it is an atomic value rather than a
// plain variable: the tray changes it from the menu thread while the refresh loop reads it.
var current atomic.Value

func init() { current.Store(EN) }

// Current is the language in use.
func Current() Lang {
	if l, ok := current.Load().(Lang); ok {
		return l
	}
	return EN
}

// Set switches the language. Everything is looked up when it is drawn, so the change shows at once.
func Set(l Lang) { current.Store(l) }

// Parse reads a language the way settings.json or a command line writes it: en, en-US, English, zh,
// zh-CN, zh-Hans, cn, chs, Chinese, 简体中文.
func Parse(s string) (Lang, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "en", "en-us", "en-gb", "english", "eng":
		return EN, true
	case "zh", "zh-cn", "zh-hans", "zh-hans-cn", "zh-sg", "cn", "chs", "simplified", "chinese", "中文", "简体", "简体中文":
		return ZH, true
	}
	return "", false
}

// T is an English string in the language in use.
func T(en string) string {
	if Current() == EN {
		return en
	}
	if tr, ok := dictZH[en]; ok {
		return tr
	}
	return en
}

// F is T for a string with fmt verbs, e.g. F("Cap this adapter at %s.", limitText(m)).
func F(en string, args ...any) string { return fmt.Sprintf(T(en), args...) }

// Name is a language's own name, for the menu that picks it: never translated.
func Name(l Lang) string {
	switch l {
	case ZH:
		return "简体中文"
	default:
		return "English"
	}
}

// dictZH is the Simplified Chinese text. Keys are the English source strings, byte for byte: a typo
// in a key only costs a fallback to English, never a broken menu, but it does hide the translation.
var dictZH = map[string]string{
	// ---- the menu rows ----
	"Show ISP Names":    "显示运营商名称",
	"Use All Adapters":  "使用全部网卡",
	"Game Mode":         "游戏模式",
	"Auto-Pause":        "自动暂停",
	"Internet Check":    "联网检查",
	"Cool Down Phone":   "手机降温",
	"Start at Sign-In":  "登录时启动",
	"Check For Updates": "检查更新",
	"Show Speed":        "显示速度",
	"Start Merging":     "开始合并",
	"Pause Merging":     "暂停合并",
	"Quit":              "退出",
	"Unlimited":         "不限速",
	"Language":          "语言",

	// ---- what those rows explain, as a tooltip ----
	"Click to cap this adapter's speed (download and upload)":                                                                                                       "点击可为该网卡限速（下载和上传）",
	"Asks isp-api.net-merge.org, our own lookup with no logs, through each adapter; it sees that adapter's public IP. On until you untick it.":                      "通过每条网卡询问 isp-api.net-merge.org（我们自己的查询服务，不留日志），它看到的是该网卡的公网 IP。默认开启，取消勾选即停止。",
	"Ticked: apps are pushed to IPv4 so every adapter is used. Unticked: IPv6 is allowed and funnels onto the adapters that have it.":                               "勾选：应用流量走 IPv4，所有网卡都能用上。取消勾选：允许 IPv6，流量集中到支持 IPv6 的网卡上。",
	"Detects active game or voice UDP streams and keeps new downloads off that connection.":                                                                         "识别游戏或语音通话的 UDP 流，新的下载不再走那条连接。",
	"Pauses merging by itself when fewer than two connections have internet, and starts it again when a second one works. Pausing or starting by hand always wins.": "能上网的连接少于两条时自动暂停，等第二条恢复后自动重新开始。手动暂停或启动始终优先。",
	"How net-merge tells that a connection reaches the internet. Pick another if a connection shows no internet while websites work on it.":                         "net-merge 如何判断一条连接能否上网。如果连接显示无网络但网站能打开，换一种检查方式。",
	"Starts net-merge when you sign in, with no password or admin prompt.":                                                                                          "登录时自动启动 net-merge，不需要密码或管理员提示。",
	"Asks GitHub for the newest release number at start and every 6 hours.":                                                                                         "启动时以及每 6 小时向 GitHub 查询一次最新版本号。",
	"Shows download and upload beside the icon: all connections while merging, the default one while paused.":                                                       "在图标旁显示下载和上传速度：合并时是全部连接，暂停时是默认连接。",
	"Turns system-wide mode off and exits":             "关闭系统级合并并退出",
	"The language of this menu. Kept after a restart.": "菜单语言，重启后保留。",

	// ---- the Internet Check submenu ----
	"Cloudflare + Google": "Cloudflare + Google",
	"Microsoft + Apple":   "微软 + 苹果",
	"AliDNS (China)":      "阿里 DNS（中国）",
	"Network's Own DNS":   "网络自身的 DNS",
	"Custom DNS":          "自定义 DNS",
	"Connects to 1.1.1.1 and 8.8.8.8 through each connection.":                   "通过每条连接访问 1.1.1.1 和 8.8.8.8。",
	"For networks that block public DNS addresses like 1.1.1.1.":                 "适用于封锁 1.1.1.1 等公共 DNS 地址的网络。",
	"Connects to 223.5.5.5 and 223.6.6.6, which work in mainland China.":         "访问 223.5.5.5 和 223.6.6.6，在中国大陆可用。",
	"Asks the DNS server each connection got from its router, ISP or phone.":     "询问每条连接从路由器、运营商或手机得到的 DNS 服务器。",
	"Asks DNS servers you pick: net-merge internet-check 223.5.5.5 119.29.29.29": "询问你指定的 DNS 服务器：net-merge internet-check 223.5.5.5 119.29.29.29",
	"Custom DNS (%s)": "自定义 DNS（%s）",

	// ---- the header line and the tooltip ----
	"Merging":                "合并中",
	"Paused":                 "已暂停",
	"Paused: One Connection": "已暂停：仅一条连接",
	"Turning On...":          "正在启动…",
	"Error: ":                "错误：",
	" (Update Available)":    "（有可用更新）",
	"Total":                  "总计",
	" (no net)":              "（无网络）",

	// ---- an adapter's row ----
	"max ":        "限速 ",
	"cooling ":    "降温 ",
	"up":          "正常",
	"no internet": "无网络",
	"checking":    "检测中",

	// ---- cap and cool-down wording ----
	"No cap: the adapter may use its full speed.":                                                          "不限速：该网卡可以使用全部带宽。",
	"Cap this adapter at %s for downloads and uploads, across all of its flows. Takes effect immediately.": "把该网卡限速为 %s（下载和上传，作用于它所有的连接），立即生效。",
	"Off: a phone hotspot keeps its full speed. Ticked: after 3 minutes of heavy use a phone hotspot is held at %s until it has had a rest, so it stays cooler. Remembered after a restart.": "关闭：手机热点保持全速。勾选：热点重度使用 3 分钟后被限制在 %s，直到它休息过，这样不容易发烫。重启后保留。",

	// ---- the version line ----
	"The version of net-merge that is running (the same as net-merge version). Click to open the release page on GitHub.": "正在运行的 net-merge 版本（与 net-merge version 相同）。点击打开 GitHub 发布页。",
	"%s is out. Click to see what changed and update.":                                                                    "%s 已发布。点击查看更新内容并升级。",

	// ---- an error in the header ----
	"start at sign-in: ":         "登录时启动：",
	"show speed: ":               "显示速度：",
	"cool down phone hotspots: ": "手机降温：",
	"keep a connection free: ":   "保留一条空闲连接：",
	"check for updates: ":        "检查更新：",
	"alias: ":                    "别名：",
	"ISP lookup preference: ":    "运营商查询设置：",
	"internet check: ":           "联网检查：",
	"language: ":                 "语言：",
	"Custom DNS: run net-merge internet-check followed by your DNS servers": "自定义 DNS：请运行 net-merge internet-check 并在后面跟上你的 DNS 服务器",
}
