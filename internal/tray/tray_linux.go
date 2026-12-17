//go:build linux

package tray

import (
	"fmt"
	"image/color"
	"os"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

const (
	sniPath        = dbus.ObjectPath("/StatusNotifierItem")
	sniMenuPath    = dbus.ObjectPath("/MenuBar")
	sniIface       = "org.kde.StatusNotifierItem"
	sniMenuIface   = "com.canonical.dbusmenu"
	watcherService = "org.kde.StatusNotifierWatcher"
	watcherPath    = dbus.ObjectPath("/StatusNotifierWatcher")
)

type sniPixmap struct {
	Width  int32
	Height int32
	Pixels []byte
}

type sniToolTip struct {
	IconName    string
	IconPixmap  []sniPixmap
	Title       string
	Description string
}

type dbusMenuLayout struct {
	ID         int32
	Properties map[string]dbus.Variant
	Children   []dbus.Variant
}

// Tray manages a Linux StatusNotifierItem D-Bus tray icon (KDE, Waybar, XFCE, GNOME AppIndicator).
type Tray struct {
	mu            sync.Mutex
	conn          *dbus.Conn
	props         *prop.Properties
	menuProps     *prop.Properties
	busName       string
	connected     bool
	lang          string
	tooltip       string
	revision      uint32
	active        bool
	closed        bool
	iconIdle      []sniPixmap
	iconConnected []sniPixmap
	cb            Callbacks
}

type sniObject struct {
	t *Tray
}

func (s *sniObject) Activate(_, _ int32) *dbus.Error {
	if s.t.cb.OnShow != nil {
		go s.t.cb.OnShow()
	}
	return nil
}

func (s *sniObject) SecondaryActivate(_, _ int32) *dbus.Error {
	if s.t.cb.OnToggle != nil {
		go s.t.cb.OnToggle()
	}
	return nil
}

func (s *sniObject) ContextMenu(_, _ int32) *dbus.Error {
	if s.t.cb.OnShow != nil {
		go s.t.cb.OnShow()
	}
	return nil
}

func (s *sniObject) Scroll(_ int32, _ string) *dbus.Error {
	return nil
}

type dbusMenuObject struct {
	t *Tray
}

func (m *dbusMenuObject) AboutToShow(_ int32) (bool, *dbus.Error) {
	return false, nil
}

func (m *dbusMenuObject) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	return nil, nil, nil
}

func (m *dbusMenuObject) GetLayout(parentID int32, recursionDepth int32, propertyNames []string) (uint32, dbusMenuLayout, *dbus.Error) {
	m.t.mu.Lock()
	rev := m.t.revision
	lang := m.t.lang
	connected := m.t.connected
	m.t.mu.Unlock()
	return rev, buildMenuLayout(lang, connected), nil
}

func (m *dbusMenuObject) GetGroupProperties(ids []int32, propertyNames []string) ([]struct {
	ID         int32
	Properties map[string]dbus.Variant
}, *dbus.Error) {
	m.t.mu.Lock()
	lang := m.t.lang
	connected := m.t.connected
	m.t.mu.Unlock()

	layout := buildMenuLayout(lang, connected)
	allProps := map[int32]map[string]dbus.Variant{0: layout.Properties}
	for _, ch := range layout.Children {
		if item, ok := ch.Value().(dbusMenuLayout); ok {
			allProps[item.ID] = item.Properties
		}
	}

	var out []struct {
		ID         int32
		Properties map[string]dbus.Variant
	}
	for _, id := range ids {
		if p, ok := allProps[id]; ok {
			out = append(out, struct {
				ID         int32
				Properties map[string]dbus.Variant
			}{ID: id, Properties: p})
		}
	}
	return out, nil
}

func (m *dbusMenuObject) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	m.t.mu.Lock()
	lang := m.t.lang
	connected := m.t.connected
	m.t.mu.Unlock()

	layout := buildMenuLayout(lang, connected)
	if id == 0 {
		if v, ok := layout.Properties[name]; ok {
			return v, nil
		}
	}
	for _, ch := range layout.Children {
		if item, ok := ch.Value().(dbusMenuLayout); ok && item.ID == id {
			if v, ok := item.Properties[name]; ok {
				return v, nil
			}
		}
	}
	return dbus.MakeVariant(""), nil
}

func (m *dbusMenuObject) Event(id int32, eventID string, _ dbus.Variant, _ uint32) *dbus.Error {
	if eventID != "clicked" {
		return nil
	}
	switch id {
	case 1:
		if m.t.cb.OnShow != nil {
			go m.t.cb.OnShow()
		}
	case 2:
		if m.t.cb.OnToggle != nil {
			go m.t.cb.OnToggle()
		}
	case 4:
		if m.t.cb.OnExit != nil {
			go m.t.cb.OnExit()
		}
	}
	return nil
}

func (m *dbusMenuObject) EventGroup(events []struct {
	ID        int32
	EventID   string
	Data      dbus.Variant
	Timestamp uint32
}) ([]int32, *dbus.Error) {
	for _, ev := range events {
		_ = m.Event(ev.ID, ev.EventID, ev.Data, ev.Timestamp)
	}
	return nil, nil
}

func buildMenuLayout(lang string, connected bool) dbusMenuLayout {
	showLabel := "Показать SqRT"
	toggleLabel := "Подключить VPN"
	if connected {
		toggleLabel = "Отключить VPN"
	}
	exitLabel := "Выход"
	if lang == "en" {
		showLabel = "Show SqRT"
		toggleLabel = "Connect VPN"
		if connected {
			toggleLabel = "Disconnect VPN"
		}
		exitLabel = "Exit"
	}

	makeItem := func(id int32, p map[string]dbus.Variant) dbus.Variant {
		return dbus.MakeVariant(dbusMenuLayout{
			ID:         id,
			Properties: p,
			Children:   []dbus.Variant{},
		})
	}

	return dbusMenuLayout{
		ID:         0,
		Properties: map[string]dbus.Variant{"children-display": dbus.MakeVariant("submenu")},
		Children: []dbus.Variant{
			makeItem(1, map[string]dbus.Variant{"label": dbus.MakeVariant(showLabel), "enabled": dbus.MakeVariant(true), "visible": dbus.MakeVariant(true)}),
			makeItem(2, map[string]dbus.Variant{"label": dbus.MakeVariant(toggleLabel), "enabled": dbus.MakeVariant(true), "visible": dbus.MakeVariant(true)}),
			makeItem(3, map[string]dbus.Variant{"type": dbus.MakeVariant("separator"), "visible": dbus.MakeVariant(true)}),
			makeItem(4, map[string]dbus.Variant{"label": dbus.MakeVariant(exitLabel), "enabled": dbus.MakeVariant(true), "visible": dbus.MakeVariant(true)}),
		},
	}
}

func buildARGB32Pixmap(bg, fg color.RGBA) []sniPixmap {
	img := renderBadgeRGBA(bg, fg)
	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()
	// StatusNotifierItem expects network byte order ARGB32 pixels.
	buf := make([]byte, 0, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(x, y)
			buf = append(buf, c.A, c.R, c.G, c.B)
		}
	}
	return []sniPixmap{{
		Width:  int32(w),
		Height: int32(h),
		Pixels: buf,
	}}
}

// Start registers a D-Bus StatusNotifierItem tray icon if a StatusNotifierWatcher exists.
func Start(cb Callbacks) *Tray {
	t := &Tray{
		lang:          "ru",
		tooltip:       "SqRT — Отключено",
		revision:      1,
		iconIdle:      buildARGB32Pixmap(idleBg, idleFg),
		iconConnected: buildARGB32Pixmap(connectedBg, connectedFg),
		cb:            cb,
	}

	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return t
	}
	t.conn = conn

	busName := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid())
	reply, err := conn.RequestName(busName, dbus.NameFlagDoNotQueue)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		_ = conn.Close()
		t.conn = nil
		return t
	}
	t.busName = busName

	if err := conn.Export(&sniObject{t: t}, sniPath, sniIface); err != nil {
		_ = conn.Close()
		t.conn = nil
		return t
	}
	if err := conn.Export(&dbusMenuObject{t: t}, sniMenuPath, sniMenuIface); err != nil {
		_ = conn.Close()
		t.conn = nil
		return t
	}

	p, err := prop.Export(conn, sniPath, prop.Map{
		sniIface: {
			"Category":   {Value: "ApplicationStatus", Emit: prop.EmitConst},
			"Id":         {Value: "sqrt-vpn", Emit: prop.EmitConst},
			"Title":      {Value: "SqRT", Emit: prop.EmitConst},
			"Status":     {Value: "Active", Emit: prop.EmitTrue},
			"WindowId":   {Value: int32(0), Emit: prop.EmitConst},
			"IconName":   {Value: "", Emit: prop.EmitTrue},
			"IconPixmap": {Value: t.iconIdle, Emit: prop.EmitTrue},
			"ItemIsMenu": {Value: false, Emit: prop.EmitConst},
			"Menu":       {Value: sniMenuPath, Emit: prop.EmitConst},
			"ToolTip":    {Value: sniToolTip{Title: t.tooltip}, Emit: prop.EmitTrue},
		},
	})
	if err == nil {
		t.props = p
	}
	if mp, mpErr := prop.Export(conn, sniMenuPath, prop.Map{
		sniMenuIface: {
			"Version":       {Value: uint32(3), Emit: prop.EmitConst},
			"TextDirection": {Value: "ltr", Emit: prop.EmitConst},
			"Status":        {Value: "normal", Emit: prop.EmitConst},
		},
	}); mpErr == nil {
		t.menuProps = mp
	}

	watcher := conn.Object(watcherService, watcherPath)
	if call := watcher.Call(watcherService+".RegisterStatusNotifierItem", 0, busName); call.Err == nil {
		t.active = true
	}
	return t
}

// IsActive reports whether a StatusNotifierWatcher accepted our tray registration.
func (t *Tray) IsActive() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return !t.closed && t.active && t.conn != nil
}

// SetStatus updates the tray icon color, language, and tooltip via D-Bus signals.
func (t *Tray) SetStatus(connected bool, lang string, tooltip string) {
	t.mu.Lock()
	t.connected = connected
	if lang != "" {
		t.lang = lang
	}
	if tooltip != "" {
		t.tooltip = tooltip
	}
	t.revision++
	rev := t.revision
	tip := t.tooltip
	conn := t.conn
	props := t.props
	closed := t.closed
	active := t.active
	pix := t.iconIdle
	if connected {
		pix = t.iconConnected
	}
	t.mu.Unlock()

	if closed || !active || conn == nil {
		return
	}
	if props != nil {
		props.SetMust(sniIface, "IconPixmap", pix)
		props.SetMust(sniIface, "ToolTip", sniToolTip{Title: tip})
	}
	_ = conn.Emit(sniPath, sniIface+".NewIcon")
	_ = conn.Emit(sniPath, sniIface+".NewToolTip")
	_ = conn.Emit(sniMenuPath, sniMenuIface+".LayoutUpdated", rev, int32(0))
}

// Close tears down the D-Bus tray registration cleanly.
func (t *Tray) Close() {
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	t.closed = true
	t.active = false
	conn := t.conn
	busName := t.busName
	t.conn = nil
	t.mu.Unlock()

	if conn != nil {
		if busName != "" {
			_, _ = conn.ReleaseName(busName)
		}
		_ = conn.Close()
	}
}
