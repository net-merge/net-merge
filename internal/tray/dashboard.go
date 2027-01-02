package tray

import (
	"context"
	"time"

	"net-merge/internal/dashboard"
	"net-merge/internal/i18n"
	"net-merge/internal/logx"
	"net-merge/internal/platform"
)

// dashboardRows is the Web Dashboard submenu. Until the dashboard is installed it says that installing is
// at the user's own risk, in a row of its own: the Windows menu shows no tooltips. It stays zero, and its
// channels never fire, where there is no dashboard to install.
type dashboardRows struct {
	menu, note, open, remove *menuItem
	path                     string
	installed, busy          bool
	clicks                   chan bool // true: remove it; false: open it, installing it first if needed
	done                     chan error
}

func (u *trayUI) addDashboard() {
	if !dashboard.Available() {
		return
	}
	path, err := dashboard.Path(u.stateDir)
	if err != nil {
		logx.Printf("warning: web dashboard: %v\n", err)
		return
	}
	d, s := &u.dash, i18n.S()
	d.path, d.installed = path, dashboard.Installed(path)
	d.clicks, d.done = make(chan bool, 1), make(chan error, 1)
	d.menu = addMenuItem(s.Dashboard, s.DashboardTip)
	d.note = d.menu.AddSubMenuItemCheckbox(s.DashboardNote, "", false)
	d.note.Disable()
	d.open = d.menu.AddSubMenuItemCheckbox(s.DashboardInstall, s.DashboardTip, false)
	d.remove = d.menu.AddSubMenuItemCheckbox(s.DashboardRemove, "", false)
	setSymbol(d.menu, "dashboard")
	for it, remove := range map[*menuItem]bool{d.open: false, d.remove: true} {
		go func() {
			for range it.ClickedCh {
				d.clicks <- remove
			}
		}()
	}
}

// showDashboard writes the rows for the state they are in, in the current language.
func (u *trayUI) showDashboard() {
	d, s := &u.dash, i18n.S()
	if d.menu == nil {
		return
	}
	d.menu.SetTitle(s.Dashboard)
	d.menu.SetTooltip(s.DashboardTip)
	d.note.SetTitle(s.DashboardNote)
	d.remove.SetTitle(s.DashboardRemove)
	switch {
	case d.installed:
		d.open.SetTitle(s.DashboardOpen)
		d.note.Hide()
		d.remove.Show()
		return
	case d.busy:
		d.open.SetTitle(s.DashboardInstalling)
	default:
		d.open.SetTitle(s.DashboardInstall)
	}
	d.note.Show()
	d.remove.Hide()
}

// dashboardClicked works in the background: a download must not freeze the menu.
func (u *trayUI) dashboardClicked(remove bool) {
	d := &u.dash
	if d.busy {
		return
	}
	d.busy, u.lastErr = true, ""
	u.showDashboard()
	installed, path, stateDir := d.installed, d.path, u.stateDir
	go func() {
		if remove {
			d.done <- dashboard.Remove(path)
			return
		}
		if !installed {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			if err := dashboard.Install(ctx, path); err != nil {
				d.done <- err
				return
			}
			logx.Printf("web dashboard: installed %s\n", path)
		}
		url, err := dashboard.Start(path, stateDir)
		if err == nil {
			err = platform.OpenURL(url)
		}
		d.done <- err
	}()
}

func (u *trayUI) dashboardDone(err error) {
	d := &u.dash
	d.busy, d.installed = false, dashboard.Installed(d.path)
	if err != nil {
		u.lastErr = "web dashboard: " + err.Error()
		logx.Printf("error: %s\n", u.lastErr)
	}
	u.showDashboard()
}
