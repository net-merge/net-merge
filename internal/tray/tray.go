// Package tray is the notification-area icon: green/grey for on/off, live speeds on hover, and
// a menu to pause, change the IPv6 mode, start at sign-in or quit.
package tray

import (
	"fmt"
	"math"
	"net"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"

	"fyne.io/systray"

	"net-merge/internal/engine"
	"net-merge/internal/i18n"
	"net-merge/internal/icon"
	"net-merge/internal/logx"
	"net-merge/internal/nics"
	"net-merge/internal/platform"
	"net-merge/internal/provider"
	"net-merge/internal/state"
	"net-merge/internal/tun"
)

const trayRows = 4 // adapters shown in the menu; extra rows stay hidden

// Run shows the tray icon and blocks until Quit, and closes ready once the icon exists. With
// startOn it merges as soon as it can (at once, or, with autoPause, once two connections work).
func Run(t *tun.Tun, sched *engine.Scheduler, bal *engine.Balancer, stateDir, version string, startOn, autoPause bool, ready chan struct{}) {
	ui := &trayUI{tun: t, sched: sched, bal: bal, stateDir: stateDir, version: version, startOn: startOn,
		iconOn: icon.Tray(true), iconOff: icon.Tray(false), ready: ready}
	ui.ap.enabled = autoPause
	ui.providers = provider.New()
	defer ui.providers.Close()
	exit := func() { removeTraySpeed(); t.Close(); state.Clear(stateDir) }
	systray.Run(ui.onReady, exit)
	exit() // macOS's Run returns on Quit without calling onExit; both are idempotent
}

type trayUI struct {
	tun      *tun.Tun
	bal      *engine.Balancer
	sched    *engine.Scheduler
	stateDir string
	version  string
	startOn  bool
	iconOn   []byte
	iconOff  []byte
	ready    chan struct{} // closed once the tray icon exists

	ap autoPauser

	limitClicks chan limitClick
	rowMu       sync.Mutex // guards rowNames: the submenu click handlers read it from their own goroutines
	rowNames    [trayRows]string
	limitUnlim  [trayRows]*menuItem
	limitPreset [trayRows][]*menuItem
	limitCustom [trayRows]*menuItem // asks for any other speed; nil where no dialog can be shown
	customTitle [trayRows]string    // what limitCustom shows: GNOME reloads the menu on every SetTitle

	header, toggleItem, v6Item, autoItem, signInItem *menuItem
	coolItem, gameItem                               *menuItem
	checkItem                                        *menuItem   // Internet Check, a submenu of checkChoices
	checkChoice                                      []*menuItem // in checkChoices order
	checkClicks                                      chan string
	versionItem                                      *menuItem
	updatesItem                                      *menuItem
	quitItem                                         *menuItem
	langItem                                         *menuItem
	dash                                             dashboardRows
	langItems                                        map[i18n.Lang]*menuItem
	langClicks                                       chan i18n.Lang
	speedItem                                        *menuItem // macOS and Windows, else nil
	megabytesItem                                    *menuItem
	menuSpeedItem                                    *menuItem // GNOME, else nil
	menuSpeeds                                       bool      // live speeds in the menu on GNOME
	showSpeed                                        bool
	lastSpeed                                        string
	checkUpdates, updateShown                        atomic.Bool
	recheck                                          chan struct{}
	newRelease                                       chan string // from watchUpdates to the menu loop
	latestRelease                                    string      // the newer release GitHub reported, if any
	rows                                             []*menuItem
	lastOn                                           *bool
	lastHeader                                       string
	lastTip                                          string
	lastRows                                         [trayRows]string
	lastErr                                          string
	busyUntil                                        time.Time
	ispItem                                          *menuItem
	prefs                                            state.TrayPreferences
	providers                                        *provider.Resolver
	adaptersKey                                      string
	adapters                                         []nics.Nic
	kinds                                            map[string]nics.Kind
	lastKinds                                        [trayRows]nics.Kind
}

func (u *trayUI) setupMenu() *menuItem {
	var err error
	u.prefs, err = state.LoadTrayPreferences(u.stateDir)
	if err != nil {
		logx.Printf("warning: tray preferences: %v\n", err)
	}
	if u.ready != nil {
		close(u.ready)
	}
	systray.SetIcon(u.iconOff)
	systray.SetTooltip("net-merge")
	settings, _ := state.LoadSettings(u.stateDir) // a bad file was already reported at start
	i18n.Init(settings.Language)
	SetMegabytes(settings.Megabytes)
	startMenu(settings.PlainMenu)
	d := i18n.S()
	u.header = addMenuItem(d.Header, "")
	u.header.Disable()
	addSeparator()
	u.limitClicks = make(chan limitClick, trayRows)
	u.langClicks = make(chan i18n.Lang, 1)
	for i := 0; i < trayRows; i++ {
		r := addMenuItem("", d.RowCapTip)
		setAdapterIcon(r, nics.Unknown)
		u.rows = append(u.rows, r)
		addLimit := func(mbitPerSec float64, title string) *menuItem {
			it := r.AddSubMenuItemCheckbox(title, limitTip(mbitPerSec), false)
			go func() {
				for range it.ClickedCh {
					u.limitClicks <- u.limitClickFor(i, mbitPerSec)
				}
			}()
			return it
		}
		u.limitUnlim[i] = addLimit(0, d.Unlimited)
		for _, mbitPerSec := range limitPresets {
			u.limitPreset[i] = append(u.limitPreset[i], addLimit(mbitPerSec, limitText(mbitPerSec)))
		}
		if canAskLimit() {
			it := r.AddSubMenuItemCheckbox(d.CustomCap, d.CustomCapTip, false)
			u.limitCustom[i], u.customTitle[i] = it, d.CustomCap
			go func() { // asks here, not on the menu goroutine, which a dialog would freeze
				for range it.ClickedCh {
					name := u.rowName(i)
					if mbitPerSec, ok := customLimit(name, askLimit); ok {
						u.limitClicks <- limitClick{name: name, mbitPerSec: mbitPerSec}
					}
				}
			}()
		}
		// Add the children while the row is still in the menu: on Windows a hidden item is
		// removed from the menu, so converting it to a submenu afterwards fails and only the
		// entries added later (when they are first checked) would appear.
		r.Hide()
	}
	addSeparator()
	u.ispItem = addMenuItemCheckbox(d.ShowISPNames, d.ShowISPNamesTip, u.prefs.LookupISP)
	u.v6Item = addMenuItemCheckbox(d.UseAllAdapters, d.UseAllAdaptersTip, u.bal.V6Mode() == engine.V6Auto)
	u.gameItem = addMenuItemCheckbox(d.GameMode, d.GameModeTip, u.sched.GameMode())
	u.autoItem = addMenuItemCheckbox(d.AutoPause, d.AutoPauseTip, u.ap.enabled)
	u.checkItem = addMenuItem(d.InternetCheck, d.InternetCheckTip)
	u.checkClicks = make(chan string, 1)
	for _, mode := range checkChoices {
		it := u.checkItem.AddSubMenuItemCheckbox(i18n.CheckTitle(mode), i18n.CheckTip(mode), false)
		u.checkChoice = append(u.checkChoice, it)
		go func(mode string) {
			for range it.ClickedCh {
				u.checkClicks <- mode
			}
		}(mode)
	}
	u.showCheck(settings)
	u.coolItem = addMenuItemCheckbox(d.CoolDownPhone, coolTip(u.sched.CoolRate()), u.sched.PhoneCooling())
	u.signInItem = addMenuItemCheckbox(d.StartAtSignIn, d.StartAtSignInTip, platform.AutostartEnabled())
	u.checkUpdates.Store(!settings.NoUpdateCheck)
	u.recheck = make(chan struct{}, 1)
	u.newRelease = make(chan string)
	u.updatesItem = addMenuItemCheckbox(d.CheckForUpdates, d.CheckForUpdatesTip, !settings.NoUpdateCheck)
	u.showSpeed = !settings.HideSpeed
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" { // Linux panels: net-merge status -waybar
		u.speedItem = addMenuItemCheckbox(d.ShowSpeed, d.ShowSpeedTip, u.showSpeed)
		setSymbol(u.speedItem, "speed")
	}
	u.megabytesItem = addMenuItemCheckbox(d.Megabytes, d.MegabytesTip, settings.Megabytes)
	u.menuSpeeds = settings.MenuSpeeds
	if gnomeMenu {
		u.menuSpeedItem = addMenuItemCheckbox(d.MenuSpeeds, "", u.menuSpeeds)
	}
	u.addDashboard()
	u.langItem = addMenuItem(d.Language, "")
	u.langItems = map[i18n.Lang]*menuItem{}
	for _, l := range i18n.All() {
		it := u.langItem.AddSubMenuItemCheckbox(i18n.LangName(l), "", i18n.Current() == l)
		u.langItems[l] = it
		go func(l i18n.Lang) {
			for range it.ClickedCh {
				u.langClicks <- l
			}
		}(l)
	}
	u.toggleItem = addMenuItem(d.StartMerging, "")
	u.versionItem = addMenuItem(versionLabel(u.version), versionTipText())
	u.quitItem = addMenuItem(d.Quit, d.QuitTip)
	for it, name := range map[*menuItem]string{
		u.header: "speed", u.ispItem: "isp", u.v6Item: "globe", u.gameItem: "game",
		u.autoItem: "link", u.checkItem: "check", u.coolItem: "cool", u.signInItem: "person", u.updatesItem: "sync", u.toggleItem: "play",
		u.versionItem: "info", u.quitItem: "power", u.langItem: "globe", u.megabytesItem: "speed",
	} {
		setSymbol(it, name)
	}
	setHeaderSymbol(u.header, "network") // until the first refresh says merging or paused
	u.localizeStatic()
	return u.quitItem
}

// localizeStatic rewrites every menu row whose text does not change with the connection state, so a
// language switch takes effect at once. State-driven text (the header, adapter rows and tooltip) is
// rewritten by refresh, which applyLanguage forces.
func (u *trayUI) localizeStatic() {
	d := i18n.S()
	u.ispItem.SetTitle(d.ShowISPNames)
	u.ispItem.SetTooltip(d.ShowISPNamesTip)
	u.v6Item.SetTitle(d.UseAllAdapters)
	u.v6Item.SetTooltip(d.UseAllAdaptersTip)
	u.gameItem.SetTitle(d.GameMode)
	u.gameItem.SetTooltip(d.GameModeTip)
	u.autoItem.SetTitle(d.AutoPause)
	u.autoItem.SetTooltip(d.AutoPauseTip)
	u.checkItem.SetTitle(d.InternetCheck)
	u.checkItem.SetTooltip(d.InternetCheckTip)
	for i, mode := range checkChoices {
		u.checkChoice[i].SetTitle(i18n.CheckTitle(mode))
		u.checkChoice[i].SetTooltip(i18n.CheckTip(mode))
	}
	if s, err := state.LoadSettings(u.stateDir); err == nil {
		u.showCheck(s) // restores "Custom DNS (…)" and the tick
	}
	u.coolItem.SetTitle(d.CoolDownPhone)
	u.coolItem.SetTooltip(coolTip(u.sched.CoolRate()))
	u.signInItem.SetTitle(d.StartAtSignIn)
	u.signInItem.SetTooltip(d.StartAtSignInTip)
	u.updatesItem.SetTitle(d.CheckForUpdates)
	u.updatesItem.SetTooltip(d.CheckForUpdatesTip)
	if u.speedItem != nil {
		u.speedItem.SetTitle(d.ShowSpeed)
		u.speedItem.SetTooltip(d.ShowSpeedTip)
	}
	u.megabytesItem.SetTitle(d.Megabytes)
	u.megabytesItem.SetTooltip(d.MegabytesTip)
	if u.menuSpeedItem != nil {
		u.menuSpeedItem.SetTitle(d.MenuSpeeds)
	}
	u.langItem.SetTitle(d.Language)
	for l, it := range u.langItems {
		it.SetTitle(i18n.LangName(l))
		if l == i18n.Current() {
			it.Check()
		} else {
			it.Uncheck()
		}
	}
	u.showDashboard()
	u.quitItem.SetTitle(d.Quit)
	u.quitItem.SetTooltip(d.QuitTip)
	for i := 0; i < trayRows; i++ {
		u.limitUnlim[i].SetTitle(d.Unlimited)
		u.limitUnlim[i].SetTooltip(limitTip(0))
		for j, mbitPerSec := range limitPresets {
			u.limitPreset[i][j].SetTitle(limitText(mbitPerSec))
			u.limitPreset[i][j].SetTooltip(limitTip(mbitPerSec))
		}
		if it := u.limitCustom[i]; it != nil {
			u.customTitle[i] = d.CustomCap // the next refresh adds the speed
			it.SetTitle(d.CustomCap)
			it.SetTooltip(d.CustomCapTip)
		}
	}
	u.refreshVersionText()
}

// switchLanguage is a click in the Language submenu. The choice is saved before the menu redraws, so
// a crash mid-switch cannot show a language that is gone after a restart.
func (u *trayUI) switchLanguage(l i18n.Lang) {
	if l == i18n.Current() {
		return
	}
	if err := u.saveSetting(func(s *state.Settings) { s.Language = string(l) }); err != nil {
		u.lastErr = "language: " + err.Error()
		logx.Printf("error: %s\n", u.lastErr)
		return
	}
	u.applyLanguage(l)
}

// applyLanguage redraws the whole menu in language l.
func (u *trayUI) applyLanguage(l i18n.Lang) {
	i18n.Set(l)
	u.localizeStatic()
	// Force refresh to rewrite the state-driven rows, header and tooltip in the new language.
	u.lastOn = nil
	u.lastHeader = ""
	u.lastTip = ""
	u.lastRows = [trayRows]string{}
	u.refresh()
}

func (u *trayUI) onReady() {
	quit := u.setupMenu()
	go u.watchUpdates()

	go func() {
		u.ap.start(u.startOn)
		switch {
		case !u.startOn:
		case u.ap.enabled:
			// Merging starts when two connections work. The adapter is made now, before a phone is
			// plugged in, because on macOS making it later would drop that phone's link.
			if err := u.tun.Warm(); err != nil {
				logx.Printf("warning: %v\n", err)
			}
		default:
			u.turn(true)
		}
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			u.refresh()
			select {
			case <-u.ispItem.ClickedCh:
				u.toggleISP()
			case <-u.toggleItem.ClickedCh:
				u.manual(!u.tun.IsOn())
			case l := <-u.langClicks:
				u.switchLanguage(l)
			case remove := <-u.dash.clicks:
				u.dashboardClicked(remove)
			case err := <-u.dash.done:
				u.dashboardDone(err)
			case <-u.gameItem.ClickedCh:
				on := !u.gameItem.Checked()
				u.lastErr = ""
				if err := u.saveSetting(func(s *state.Settings) { s.GameMode = on }); err != nil {
					u.lastErr = "keep a connection free: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
				} else if on {
					u.gameItem.Check()
				} else {
					u.gameItem.Uncheck()
				}
				u.sched.SetGameMode(u.gameItem.Checked())
			case <-u.autoItem.ClickedCh:
				u.toggleAutoPause()
			case <-u.signInItem.ClickedCh:
				on := !u.signInItem.Checked()
				u.lastErr = ""
				if err := platform.SetAutostart(on); err != nil {
					u.lastErr = "start at sign-in: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
				} else if on {
					u.signInItem.Check()
				} else {
					u.signInItem.Uncheck()
				}
			case <-u.v6Item.ClickedCh:
				if u.v6Item.Checked() {
					u.v6Item.Uncheck()
					u.bal.SetV6Mode(engine.V6On)
				} else {
					u.v6Item.Check()
					u.bal.SetV6Mode(engine.V6Auto)
				}
			case <-u.coolItem.ClickedCh:
				on := !u.coolItem.Checked()
				u.lastErr = ""
				// Saved first, so the box never shows a choice that is gone after a restart.
				if err := u.saveSetting(func(s *state.Settings) { s.PhoneCooling = on }); err != nil {
					u.lastErr = "cool down phone hotspots: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
				} else if on {
					u.coolItem.Check()
				} else {
					u.coolItem.Uncheck()
				}
				u.sched.SetPhoneCooling(u.coolItem.Checked())
			case <-u.speedClicks():
				on := !u.speedItem.Checked()
				u.lastErr = ""
				if err := u.saveSetting(func(s *state.Settings) { s.HideSpeed = !on }); err != nil {
					u.lastErr = "show speed: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
					continue
				}
				if on {
					u.speedItem.Check()
				} else {
					u.speedItem.Uncheck()
				}
				u.showSpeed = on
			case <-u.megabytesItem.ClickedCh:
				on := !u.megabytesItem.Checked()
				u.lastErr = ""
				if err := u.saveSetting(func(s *state.Settings) { s.Megabytes = on }); err != nil {
					u.lastErr = "speeds in MB/s: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
					continue
				}
				if on {
					u.megabytesItem.Check()
				} else {
					u.megabytesItem.Uncheck()
				}
				SetMegabytes(on) // the refresh that follows rewrites every speed
			case <-u.menuSpeedClicks():
				on := !u.menuSpeedItem.Checked()
				u.lastErr = ""
				if err := u.saveSetting(func(s *state.Settings) { s.MenuSpeeds = on }); err != nil {
					u.lastErr = "live speeds in menu: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
					continue
				}
				if on {
					u.menuSpeedItem.Check()
				} else {
					u.menuSpeedItem.Uncheck()
				}
				u.menuSpeeds = on
			case latest := <-u.newRelease:
				if u.checkUpdates.Load() { // not unticked meanwhile
					u.showUpdate(latest)
				}
			case <-u.updatesItem.ClickedCh:
				on := !u.updatesItem.Checked()
				u.lastErr = ""
				if err := u.saveSetting(func(s *state.Settings) { s.NoUpdateCheck = !on }); err != nil {
					u.lastErr = "check for updates: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
					continue
				}
				if on {
					u.updatesItem.Check()
				} else {
					u.updatesItem.Uncheck()
				}
				u.setUpdateCheck(on)
			case <-u.versionItem.ClickedCh:
				if err := platform.OpenURL(u.versionURL()); err != nil {
					logx.Printf("error: opening the release page: %v\n", err)
				}
			case mode := <-u.checkClicks:
				u.setCheck(state.CheckRequest{Mode: mode})
			case c := <-u.limitClicks:
				u.applyLimit(c.name, c.mbitPerSec)
			case <-quit.ClickedCh:
				systray.Quit()
				return
			case <-tick.C:
				if req, ok := state.TakeAlias(u.stateDir); ok {
					if err := state.SetAlias(u.stateDir, req.Adapter, req.Alias); err != nil {
						u.lastErr = "alias: " + err.Error()
					} else if p, err := state.LoadTrayPreferences(u.stateDir); err == nil {
						u.applyPrefs(p)
					}
				}
				if req, ok := state.TakeCheck(u.stateDir); ok { // `net-merge internet-check ...`
					u.setCheck(req)
				}
				if req, ok := state.TakeLimit(u.stateDir); ok { // `net-merge limit ...` from a terminal
					u.applyLimit(req.Adapter, req.Mbps)
				}
				switch { // `net-merge on|off|quit` from a terminal
				case state.TakeMarker(u.stateDir, "quit"):
					systray.Quit()
					return
				case state.TakeMarker(u.stateDir, "off"):
					u.manual(false)
				case state.TakeMarker(u.stateDir, "on"):
					u.manual(true)
				}
				switch u.ap.tick(time.Now(), u.tun.IsOn(), u.usable(), u.movingFlows()) {
				case autoPause:
					u.turn(false)
				case autoResume:
					if u.turn(true); !u.tun.IsOn() {
						u.ap.resumeFailed()
					}
				}
			}
		}
	}()
}

// manual is a switch by the user (menu or `net-merge on|off`), which pausing by itself must respect.
func (u *trayUI) manual(on bool) {
	u.ap.userSet(on, u.usable())
	u.turn(on)
}

// usable counts connections that passed a check in a family the tunnel accepts.
func (u *trayUI) usable() (n int) {
	allowV6 := u.bal.V6Allowed()
	for _, s := range u.sched.Snapshot() {
		if s.Present && (s.State == "up" || (allowV6 && s.State6 == "up")) {
			n++
		}
	}
	return n
}

// movingFlows is how many connections net-merge is relaying while data is really moving. Idle
// keep-alive connections are always open, so they don't count and don't hold back a pause.
func (u *trayUI) movingFlows() (n int64) {
	var rate float64
	for _, s := range u.sched.Snapshot() {
		if s.Present {
			n += s.Active
			rate += s.RateIn + s.RateOut
		}
	}
	if rate < quietRate {
		return 0
	}
	return n
}

func (u *trayUI) turn(on bool) {
	u.lastErr = ""
	if !on {
		u.tun.Off()
		state.Clear(u.stateDir)
		return
	}
	u.setHeader(i18n.S().TurningOn, "sync")
	if err := u.tun.On(); err != nil {
		u.lastErr = err.Error()
		logx.Printf("error: %v\n", err)
	}
}

// setHeader shows the first row; symbol is its icon in the Windows menu ("speed", "pause", ...), which
// can no longer be told from the text once the menu is not in English.
func (u *trayUI) setHeader(s, symbol string) {
	if s != u.lastHeader {
		u.header.SetTitle(s)
		setHeaderSymbol(u.header, symbol)
		u.lastHeader = s
	}
}

func (u *trayUI) refresh() {
	on := u.tun.IsOn()
	var live []engine.SlotStats
	for _, s := range u.sched.Snapshot() {
		if s.Present {
			live = append(live, s)
		}
	}
	u.refreshMenu(on, live)
}

func (u *trayUI) refreshMenu(on bool, live []engine.SlotStats) {
	u.refreshMetadata(live)
	if u.lastOn == nil || *u.lastOn != on {
		if on {
			systray.SetIcon(u.iconOn)
			u.toggleItem.SetTitle(i18n.S().PauseMerging)
			setSymbol(u.toggleItem, "pause")
		} else {
			systray.SetIcon(u.iconOff)
			u.toggleItem.SetTitle(i18n.S().StartMerging)
			setSymbol(u.toggleItem, "play")
		}
		u.lastOn = &on
	}

	// Speeds are each adapter's real traffic from the OS's counters, i.e. every app (qBittorrent binds
	// to adapters directly and never passes through net-merge), and they are shown even when paused.
	var down, up float64
	for _, s := range live {
		down += s.LinkIn
		up += s.LinkOut
	}
	u.refreshSpeed(on, live)
	state := stateWord(on)
	if !on && u.ap.enabled && u.ap.waiting && !u.ap.manualOff {
		state = i18n.S().PausedOneConn
	}

	if u.lastErr != "" {
		u.setHeader(i18n.S().ErrorPrefix+shorten(u.lastErr, 70), "warning")
	} else {
		symbol := "pause"
		if on {
			symbol = "speed"
		}
		header := state
		if !u.quiet() {
			header = fmt.Sprintf(i18n.S().HeaderFormat, state, Rate(down), Rate(up), RateUnit())
		}
		u.setHeader(header, symbol)
	}

	for i, r := range u.rows {
		if i >= len(live) {
			if u.lastRows[i] != "" {
				r.Hide()
				u.lastRows[i] = ""
				u.setRowName(i, "")
				u.lastKinds[i] = ""
			}
			continue
		}
		s := live[i]
		u.setRowName(i, s.Name)
		isp := u.providers.Get(s.Name)
		txt := adapterRow(s, on, u.prefs.Aliases[s.Name], isp)
		if u.quiet() {
			txt = withoutSpeeds(s, on, u.prefs.Aliases[s.Name], isp)
		}
		txt = menuText(txt)
		if txt != u.lastRows[i] {
			r.SetTitle(txt)
			r.Show()
			u.lastRows[i] = txt
		}
		kind := rowKind(u.kinds, s)
		if kind != u.lastKinds[i] {
			setAdapterIcon(r, kind)
			u.lastKinds[i] = kind
		}
		u.showLimit(i, s.LimitMbps)
	}

	// Hover tooltip: one line per adapter, so speeds are visible without opening the menu.
	tipLive := append([]engine.SlotStats(nil), live...)
	for i := range tipLive {
		if alias := u.prefs.Aliases[tipLive[i].Name]; alias != "" {
			tipLive[i].Name = alias
		}
	}
	tip := trayTooltip(state, down, up, tipLive)
	if u.quiet() {
		tip = "net-merge: " + state
	}
	if tip != u.lastTip {
		systray.SetTooltip(tip)
		u.lastTip = tip
	}
}

// refreshMetadata only enumerates hardware when the adapter/address set changes.
// The resolver separately coalesces these UI refreshes into one lookup per address.
func (u *trayUI) refreshMetadata(live []engine.SlotStats) {
	var key strings.Builder
	for _, s := range live {
		fmt.Fprintf(&key, "%s/%s/%s\x00", s.Name, s.IP, s.IP6)
	}
	if key.String() != u.adaptersKey {
		u.adaptersKey = key.String()
		u.kinds = nics.AdapterKinds()
		u.adapters = nil
		for _, s := range live {
			ifc, err := net.InterfaceByName(s.Name)
			if err == nil {
				u.adapters = append(u.adapters, nics.Nic{Name: s.Name, Index: ifc.Index, IP: net.ParseIP(s.IP), IP6: net.ParseIP(s.IP6)})
			}
		}
	}
	u.providers.Refresh(u.adapters, u.prefs.LookupISP)
	info := map[string]state.AdapterInfo{}
	for _, s := range live {
		info[s.Name] = state.AdapterInfo{Kind: string(rowKind(u.kinds, s)), ISP: u.providers.Get(s.Name)}
	}
	state.SetAdapterInfo(info)
}

// rowKind is the icon of an adapter's row. The driver and description decide it, except for a link
// the scheduler treats as a phone: an iPhone hotspot joined over Wi-Fi (found by its address) or an
// adapter named with -phone, which its driver doesn't reveal.
func rowKind(kinds map[string]nics.Kind, s engine.SlotStats) nics.Kind {
	if s.Phone {
		return nics.Phone
	}
	if k := kinds[s.Name]; k != "" {
		return k
	}
	return nics.Unknown
}

func (u *trayUI) toggleISP() {
	want := !u.ispItem.Checked() // what the click asked for, whatever the file says by now
	p, err := state.UpdateTrayPreferences(u.stateDir, func(p *state.TrayPreferences) { p.LookupISP = want })
	if err != nil {
		u.lastErr = "ISP lookup preference: " + err.Error()
		logx.Printf("error: %s\n", u.lastErr)
		return
	}
	u.applyPrefs(p)
}

func (u *trayUI) toggleAutoPause() {
	want := !u.autoItem.Checked()
	if want {
		u.autoItem.Check()
	} else {
		u.autoItem.Uncheck()
	}
	u.ap.setEnabled(want, u.tun.IsOn())
	p, err := state.UpdateTrayPreferences(u.stateDir, func(p *state.TrayPreferences) {
		v := want
		p.AutoPause = &v
	})
	if err != nil {
		u.lastErr = "auto-pause preference: " + err.Error()
		logx.Printf("error: %s\n", u.lastErr)
		return
	}
	u.prefs = p
}

// applyPrefs puts preferences read from disk on screen: net-merge isp-names or alias may have
// changed them since the tray started.
func (u *trayUI) applyPrefs(p state.TrayPreferences) {
	u.prefs = p
	if p.LookupISP {
		u.ispItem.Check()
	} else {
		u.ispItem.Uncheck()
	}
	u.providers.Refresh(u.adapters, p.LookupISP) // turning off cancels pending requests now
}

// effectiveState returns the adapter state shown in tray labels, falling back
// to IPv6 when IPv4 is unset ("-").
func effectiveState(s engine.SlotStats) string {
	if s.State == "-" && s.State6 != "" {
		return s.State6
	}
	return s.State
}

func adapterRow(s engine.SlotStats, on bool, alias, isp string) string {
	name := s.Name
	if alias != "" {
		name = alias
	}
	if isp != "" && isp != name {
		name += " · " + shorten(isp, 45)
	}
	// Keep the numeric traffic suffix left-to-right after an Arabic/Hebrew alias.
	txt := fmt.Sprintf("%s\u200e  ↓%s ↑%s", name, Rate(s.LinkIn), Rate(s.LinkOut))
	d := i18n.S()
	capUnit := ""
	if megabytes.Load() { // caps stay in Mbit/s, so next to speeds in MB/s they say so
		capUnit = " " + d.MbitPerSec
	}
	if s.LimitMbps > 0 {
		txt += "  " + d.MaxLabel + strconv.FormatFloat(s.LimitMbps, 'f', -1, 64) + capUnit
	}
	if on && s.CoolMbps > 0 { // only traffic net-merge relays is held back, so say it only while merging
		txt += "  " + d.CoolingLabel + strconv.FormatFloat(s.CoolMbps, 'f', -1, 64) + capUnit
	}
	if s.State != "up" && s.State6 != "up" { // neither family verified yet, or no internet
		txt += d.RowStateSep + i18n.State(effectiveState(s))
	}
	return txt
}

// withoutSpeeds is an adapter's row without the numbers that change every second.
func withoutSpeeds(s engine.SlotStats, on bool, alias, isp string) string {
	s.LinkIn, s.LinkOut, s.CoolMbps = 0, 0, 0
	return strings.Replace(adapterRow(s, on, alias, isp), fmt.Sprintf("  ↓%s ↑%s", Rate(0), Rate(0)), "", 1)
}

// Windows 11 shows only the first 64 characters of a tray tooltip (measured: the text stopped mid-
// line at exactly 64), although the API accepts 128. So the hover text drops detail until it fits.
const tooltipMax = 63

// stateWord is how the tray names the two states.
func stateWord(on bool) string {
	if on {
		return i18n.S().StateMerging
	}
	return i18n.S().StatePaused
}

// versionLabel is the line above Quit, so a bug report has the version without a terminal.
// Release builds pass "0.3.3" and get "v0.3.3"; a build from source says "dev".
func versionLabel(v string) string {
	if v = strings.TrimSpace(v); v == "" {
		v = "dev"
	}
	return withV(v)
}

// updateLabel is the version line once GitHub has a newer release.
func updateLabel(running string) string {
	return versionLabel(running) + i18n.S().UpdateAvailableSuffix
}

// withV adds the "v" that releases are tagged with, unless the build says "dev" or has one already.
func withV(v string) string {
	if v == "" || v == "dev" || strings.HasPrefix(v, "v") {
		return v
	}
	return "v" + v
}

// trayTooltip lists each adapter's speed and a Total line, e.g.
//
//	Merging
//	Eth 3 ↓16 ↑0.2
//	Eth 4 ↓79 ↑7.0
//	Total ↓95 ↑7.2 Mbps
//
// It drops detail (the app name, then per-adapter upload, then the unit) until it fits; every
// adapter keeps its download speed and the total is always shown.
func trayTooltip(state string, down, up float64, live []engine.SlotStats) string {
	d := i18n.S()
	build := func(head string, withUp bool, unit string) string {
		lines := []string{head}
		for _, s := range live {
			l := shortName(s.Name) + " ↓" + Rate(s.LinkIn)
			if withUp {
				l += " ↑" + Rate(s.LinkOut)
			}
			if effectiveState(s) == "no internet" && s.State6 != "up" {
				l += " " + d.TooltipNoNet
			}
			lines = append(lines, l)
		}
		lines = append(lines, d.TooltipTotal+"↓"+Rate(down)+" ↑"+Rate(up)+unit)
		return strings.Join(lines, "\n")
	}
	leanest := build(state, false, "")
	for _, t := range []string{
		build(fmt.Sprintf(d.TooltipHeadFormat, state), true, RateUnit()),
		build(state, true, RateUnit()),
		build(state, false, RateUnit()),
		leanest,
	} {
		if utf16Len(t) <= tooltipMax {
			return t
		}
	}
	return shorten(leanest, tooltipMax)
}

// shortName keeps adapter names short enough for the tooltip ("Ethernet 3" -> "Eth 3").
var shortNamer = strings.NewReplacer("Ethernet", "Eth", "Wi-Fi", "WiFi", "Local Area Connection", "LAN", "Cellular", "Cell")

func shortName(n string) string { return shortNamer.Replace(n) }

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// megabytes is the "speeds in MB/s" box. Like the language, it is one choice for everything on screen.
var megabytes atomic.Bool

// SetMegabytes makes Rate write speeds in MB/s (on) or Mbps (off, the default).
func SetMegabytes(on bool) { megabytes.Store(on) }

// Rate writes a speed the way the tray does, in the unit RateUnit names, for other places that show one.
func Rate(bytesPerSec float64) string {
	if megabytes.Load() {
		return compact(bytesPerSec / 1e6)
	}
	return Mbps(bytesPerSec)
}

// RateUnit is what goes after a Rate: " Mbps" or " MB/s".
func RateUnit() string {
	if megabytes.Load() {
		return i18n.S().UnitMBps
	}
	return i18n.S().UnitMbps
}

// Mbps formats bytes/s as Mbit/s, compactly.
func Mbps(bytesPerSec float64) string { return compact(bytesPerSec * 8 / 1e6) }

// compact writes one decimal below 10 and whole numbers above.
func compact(v float64) string {
	if v < 9.95 {
		return fmt.Sprintf("%.1f", v)
	}
	return fmt.Sprintf("%.0f", v)
}

// shorten cuts s to at most n UTF-16 units (what Windows counts), ending in an ellipsis.
func shorten(s string, n int) string {
	if utf16Len(s) <= n {
		return s
	}
	units := 0
	for i, r := range s {
		w := utf16.RuneLen(r)
		if units+w > n-1 {
			return s[:i] + "…"
		}
		units += w
	}
	return s
}

// checkChoices are the Internet Check submenu (#128, #130), in menu order. Their text lives in i18n.
var checkChoices = []string{
	engine.CheckDefault,
	engine.CheckMicrosoftApple,
	engine.CheckAliDNS,
	engine.CheckNetworkDNS,
	engine.CheckCustomDNS,
}

// setCheck switches the internet check, from the menu (no servers: the saved ones) or a terminal.
func (u *trayUI) setCheck(req state.CheckRequest) {
	s, _ := state.LoadSettings(u.stateDir) // a broken file is replaced
	s.ApplyCheck(req)
	c, err := s.Check()
	if err != nil { // Custom DNS ticked before any server was given
		u.lastErr = i18n.S().CheckCustomNoServers
	} else if err = state.SaveSettings(u.stateDir, s); err != nil {
		u.lastErr = i18n.S().CheckSaveErrorPrefix + err.Error()
		logx.Printf("error: %s\n", u.lastErr)
	} else {
		u.lastErr = ""
		u.sched.SetInternetCheck(c)
	}
	s, _ = state.LoadSettings(u.stateDir)
	u.showCheck(s)
}

// showCheck ticks the check in use and names the custom servers.
func (u *trayUI) showCheck(s state.Settings) {
	mode := u.sched.InternetCheck().Mode
	for i, m := range checkChoices {
		if m == mode {
			u.checkChoice[i].Check()
		} else {
			u.checkChoice[i].Uncheck()
		}
		if m == engine.CheckCustomDNS && len(s.CustomDNS) > 0 {
			u.checkChoice[i].SetTitle(fmt.Sprintf(i18n.S().CustomDNSFormat, strings.Join(s.CustomDNS, ", ")))
		}
	}
}

// menuSpeedClicks is nil, which never fires, where the box is not shown.
func (u *trayUI) menuSpeedClicks() <-chan struct{} {
	if u.menuSpeedItem == nil {
		return nil
	}
	return u.menuSpeedItem.ClickedCh
}

// quiet is whether live numbers stay out of the menu and tooltip.
func (u *trayUI) quiet() bool { return gnomeMenu && !u.menuSpeeds }

// saveSetting changes one saved tray choice and leaves the others as they are.
func (u *trayUI) saveSetting(set func(*state.Settings)) error {
	s, _ := state.LoadSettings(u.stateDir) // a broken file is replaced
	set(&s)
	return state.SaveSettings(u.stateDir, s)
}

// coolTip explains the opt-in. A phone is always checked for internet gently and kept off light
// traffic when another link is as fast; this box only adds the slowdown, which costs speed.
func coolTip(mbitPerSec float64) string {
	return fmt.Sprintf(i18n.S().CoolTipFormat, limitText(mbitPerSec))
}

// limitPresets are the caps offered in each adapter's submenu, in Mbit/s.
var limitPresets = []float64{1, 2, 5, 10, 20, 50, 100}

type limitClick struct {
	name       string // the adapter the row showed when the item was clicked
	mbitPerSec float64
}

// setRowName records the adapter row i shows.
func (u *trayUI) setRowName(i int, name string) {
	u.rowMu.Lock()
	u.rowNames[i] = name
	u.rowMu.Unlock()
}

// rowName is the adapter row i shows right now.
func (u *trayUI) rowName(i int) string {
	u.rowMu.Lock()
	defer u.rowMu.Unlock()
	return u.rowNames[i]
}

// limitClickFor is what a click on row i's submenu carries: the adapter the row shows at that moment,
// not a row number. Rows are filled from the adapters that are present, in order, and rewritten on
// every refresh, so an adapter unplugged while the menu is open puts another one in the same row and
// a row number would cap that one instead.
func (u *trayUI) limitClickFor(i int, mbitPerSec float64) limitClick {
	return limitClick{name: u.rowName(i), mbitPerSec: mbitPerSec}
}

func limitLabel(mbitPerSec float64) string {
	if mbitPerSec == math.Trunc(mbitPerSec) {
		return fmt.Sprintf("%.0f", mbitPerSec)
	}
	return fmt.Sprintf("%.1f", mbitPerSec)
}

// limitText is a cap as the menu and status line show it, e.g. "12.5 Mbit/s".
func limitText(mbitPerSec float64) string {
	return limitLabel(mbitPerSec) + " " + i18n.S().MbitPerSec
}

func limitTip(mbitPerSec float64) string {
	if mbitPerSec <= 0 {
		return i18n.S().NoCapTip
	}
	return fmt.Sprintf(i18n.S().CapTip, limitText(mbitPerSec))
}

// showLimit ticks the cap the adapter shown in row is using.
func (u *trayUI) showLimit(row int, mbitPerSec float64) {
	tick := func(it *menuItem, want bool) {
		if it != nil && it.Checked() != want {
			if want {
				it.Check()
			} else {
				it.Uncheck()
			}
		}
	}
	tick(u.limitUnlim[row], mbitPerSec <= 0)
	custom := mbitPerSec > 0
	for i, it := range u.limitPreset[row] {
		on := math.Abs(limitPresets[i]-mbitPerSec) < 0.01
		custom = custom && !on
		tick(it, on)
	}
	it := u.limitCustom[row]
	if it == nil {
		return
	}
	tick(it, custom)
	title := i18n.S().CustomCap
	if custom {
		title = customTitle(mbitPerSec)
	}
	if title != u.customTitle[row] {
		u.customTitle[row] = title
		it.SetTitle(title)
	}
}

// customTitle is the Custom... row while it is the cap in use, e.g. "Custom (80 Mbit/s)...".
func customTitle(mbitPerSec float64) string {
	return strings.TrimSuffix(i18n.S().CustomCap, "...") + " (" + limitText(mbitPerSec) + ")..."
}

// customLimit asks for a speed for this adapter until one is typed that `net-merge limit` would take too.
// ok is false when the question is cancelled.
func customLimit(name string, ask func(prompt string) (string, bool)) (mbitPerSec float64, ok bool) {
	question := fmt.Sprintf(i18n.S().CustomCapPrompt, name)
	for prompt := question; ; {
		text, ok := ask(prompt)
		if !ok {
			return 0, false
		}
		mbitPerSec, err := engine.ParseLimit(text)
		if err == nil {
			return mbitPerSec, true
		}
		prompt = err.Error() + "\n\n" + question
	}
}

// applyLimit caps the adapter with this name; 0 removes the cap. It runs on the menu goroutine,
// so the checkmarks can be updated right away instead of on the next refresh.
func (u *trayUI) applyLimit(name string, mbitPerSec float64) {
	if name == "" {
		return
	}
	u.sched.SetLimit(name, mbitPerSec)
	if err := state.SaveLimits(u.stateDir, u.sched.Limits()); err != nil {
		u.lastErr = "speed limit: " + err.Error()
		logx.Printf("error: %v\n", err)
	}
	for i := range u.rowNames {
		if u.rowName(i) == name {
			u.showLimit(i, mbitPerSec)
		}
	}
}

// refreshSpeed keeps the speed beside the icon current, if Show Speed is ticked.
func (u *trayUI) refreshSpeed(on bool, live []engine.SlotStats) {
	down, up := "", ""
	if u.speedItem != nil && u.showSpeed {
		if d, p, ok := speedNow(on, live, defaultAddr); ok {
			down, up = Rate(d), Rate(p)
		}
	}
	if key := fmt.Sprint(on, down, " ", up, RateUnit()); key != u.lastSpeed {
		setTraySpeed(down, up, on)
		u.lastSpeed = key
	}
}

// speedNow is the traffic to show: every adapter together while merging, else the default adapter's.
func speedNow(on bool, live []engine.SlotStats, defaultAddr func() string) (down, up float64, ok bool) {
	if on {
		for _, s := range live {
			down, up = down+s.LinkIn, up+s.LinkOut
		}
		return down, up, true
	}
	if addr := defaultAddr(); addr != "" {
		for _, s := range live {
			if s.IP == addr || s.IP6 == addr {
				return s.LinkIn, s.LinkOut, true
			}
		}
	}
	return 0, 0, false
}

// defaultAddr is the local address the system would use for the internet, so the default adapter's.
// Connecting a UDP socket only picks the route: nothing is sent.
func defaultAddr() string {
	for _, target := range []string{"1.1.1.1:53", "[2606:4700:4700::1111]:53"} {
		if c, err := net.Dial("udp", target); err == nil {
			addr := c.LocalAddr().(*net.UDPAddr).IP.String()
			c.Close()
			return addr
		}
	}
	return ""
}

// speedClicks is nil, which never fires in a select, where there is no Show Speed box.
func (u *trayUI) speedClicks() <-chan struct{} {
	if u.speedItem == nil {
		return nil
	}
	return u.speedItem.ClickedCh
}
