package tray

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	sniInterface  = "org.kde.StatusNotifierItem"
	menuInterface = "com.canonical.dbusmenu"
	sniPath       = dbus.ObjectPath("/StatusNotifierItem")
	menuPath      = dbus.ObjectPath("/StatusNotifierMenu")
	watcherName   = "org.kde.StatusNotifierWatcher"
	watcherPath   = dbus.ObjectPath("/StatusNotifierWatcher")
	watcherIface  = "org.kde.StatusNotifierWatcher"
)

type statusNotifierItem struct {
	tray *Tray

	mu      sync.Mutex
	conn    *dbus.Conn
	props   *prop.Properties
	menu    *dbusMenu
	title   string
	icon    string
	tooltip string
	pix     argbIcon
}

func newStatusNotifierItem(t *Tray) *statusNotifierItem {
	return &statusNotifierItem{tray: t}
}

func (s *statusNotifierItem) run(ctx context.Context) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("connect session bus: %w", err)
	}
	defer conn.Close()
	s.mu.Lock()
	s.conn = conn
	s.mu.Unlock()

	title, icon, tooltip, pix := s.tray.titleAndTooltip()
	s.mu.Lock()
	s.title, s.icon, s.tooltip, s.pix = title, icon, tooltip, pix
	s.mu.Unlock()

	menu := newDBusMenu(s)
	s.menu = menu

	if err := conn.Export(s, sniPath, sniInterface); err != nil {
		return fmt.Errorf("export sni: %w", err)
	}
	if err := conn.Export(menu, menuPath, menuInterface); err != nil {
		return fmt.Errorf("export menu: %w", err)
	}

	// Introspection nodes.
	sniNode := &introspect.Node{
		Name: string(sniPath),
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			{
				Name: sniInterface,
				Properties: []introspect.Property{
					{Name: "Category", Type: "s", Access: "read"},
					{Name: "Id", Type: "s", Access: "read"},
					{Name: "Title", Type: "s", Access: "read"},
					{Name: "Status", Type: "s", Access: "read"},
					{Name: "IconName", Type: "s", Access: "read"},
					{Name: "IconPixmap", Type: "a(iiay)", Access: "read"},
					{Name: "ItemIsMenu", Type: "b", Access: "read"},
					{Name: "Menu", Type: "o", Access: "read"},
					{Name: "ToolTip", Type: "(sa(iiay)ss)", Access: "read"},
				},
				Methods: []introspect.Method{
					{Name: "Activate", Args: []introspect.Arg{{Name: "x", Type: "i", Direction: "in"}, {Name: "y", Type: "i", Direction: "in"}}},
					{Name: "SecondaryActivate", Args: []introspect.Arg{{Name: "x", Type: "i", Direction: "in"}, {Name: "y", Type: "i", Direction: "in"}}},
					{Name: "ContextMenu", Args: []introspect.Arg{{Name: "x", Type: "i", Direction: "in"}, {Name: "y", Type: "i", Direction: "in"}}},
					{Name: "Scroll", Args: []introspect.Arg{{Name: "delta", Type: "i", Direction: "in"}, {Name: "orientation", Type: "s", Direction: "in"}}},
				},
				Signals: []introspect.Signal{
					{Name: "NewTitle"},
					{Name: "NewIcon"},
					{Name: "NewToolTip"},
					{Name: "NewStatus", Args: []introspect.Arg{{Name: "status", Type: "s"}}},
				},
			},
		},
	}
	menuNode := &introspect.Node{
		Name: string(menuPath),
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			{
				Name: menuInterface,
				Methods: []introspect.Method{
					{Name: "Version", Args: []introspect.Arg{{Name: "value", Type: "u", Direction: "out"}}},
					{Name: "AboutToShow", Args: []introspect.Arg{{Name: "id", Type: "i", Direction: "in"}, {Name: "needUpdate", Type: "b", Direction: "out"}}},
					{Name: "GetLayout", Args: []introspect.Arg{
						{Name: "parentId", Type: "i", Direction: "in"},
						{Name: "recursionDepth", Type: "i", Direction: "in"},
						{Name: "propertyNames", Type: "as", Direction: "in"},
						{Name: "revision", Type: "u", Direction: "out"},
						{Name: "layout", Type: "(ia{sv}av)", Direction: "out"},
					}},
					{Name: "GetGroupProperties", Args: []introspect.Arg{
						{Name: "ids", Type: "ai", Direction: "in"},
						{Name: "propertyNames", Type: "as", Direction: "in"},
						{Name: "properties", Type: "a(ia{sv})", Direction: "out"},
					}},
					{Name: "GetProperty", Args: []introspect.Arg{
						{Name: "id", Type: "i", Direction: "in"},
						{Name: "name", Type: "s", Direction: "in"},
						{Name: "value", Type: "v", Direction: "out"},
					}},
					{Name: "Event", Args: []introspect.Arg{
						{Name: "id", Type: "i", Direction: "in"},
						{Name: "eventId", Type: "s", Direction: "in"},
						{Name: "data", Type: "v", Direction: "in"},
						{Name: "timestamp", Type: "u", Direction: "in"},
					}},
					{Name: "EventGroup", Args: []introspect.Arg{
						{Name: "events", Type: "a(isvu)", Direction: "in"},
						{Name: "idErrors", Type: "ai", Direction: "out"},
					}},
					{Name: "AboutToShowGroup", Args: []introspect.Arg{
						{Name: "ids", Type: "ai", Direction: "in"},
						{Name: "updatesNeeded", Type: "ai", Direction: "out"},
						{Name: "idErrors", Type: "ai", Direction: "out"},
					}},
				},
				Signals: []introspect.Signal{
					{Name: "LayoutUpdated", Args: []introspect.Arg{{Name: "revision", Type: "u"}, {Name: "parent", Type: "i"}}},
					{Name: "ItemsPropertiesUpdated", Args: []introspect.Arg{{Name: "updatedProps", Type: "a(ia{sv})"}, {Name: "removedProps", Type: "a(ias)"}}},
				},
				Properties: []introspect.Property{
					{Name: "Version", Type: "u", Access: "read"},
					{Name: "TextDirection", Type: "s", Access: "read"},
					{Name: "Status", Type: "s", Access: "read"},
					{Name: "IconThemePath", Type: "as", Access: "read"},
				},
			},
		},
	}
	if err := conn.Export(introspect.NewIntrospectable(sniNode), sniPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		return fmt.Errorf("export sni introspection: %w", err)
	}
	if err := conn.Export(introspect.NewIntrospectable(menuNode), menuPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		return fmt.Errorf("export menu introspection: %w", err)
	}

	propsSpec := map[string]map[string]*prop.Prop{
		sniInterface: {
			"Category":   {Value: "ApplicationStatus", Writable: false, Emit: prop.EmitTrue},
			"Id":         {Value: "ggm", Writable: false, Emit: prop.EmitTrue},
			"Title":      {Value: s.title, Writable: false, Emit: prop.EmitTrue},
			"Status":     {Value: "Active", Writable: false, Emit: prop.EmitTrue},
			"IconName":   {Value: s.icon, Writable: false, Emit: prop.EmitTrue},
			"IconPixmap": {Value: s.iconPixmaps(), Writable: false, Emit: prop.EmitTrue},
			"ItemIsMenu": {Value: true, Writable: false, Emit: prop.EmitTrue},
			"Menu":       {Value: menuPath, Writable: false, Emit: prop.EmitTrue},
			"ToolTip":    {Value: s.tooltipValue(s.tooltip), Writable: false, Emit: prop.EmitTrue},
		},
	}
	props, err := prop.Export(conn, sniPath, propsSpec)
	if err != nil {
		return fmt.Errorf("export props: %w", err)
	}
	s.props = props

	// Request a well-known-ish name is not required; watcher wants service name.
	// Register with watcher.
	if err := s.registerWithWatcher(conn); err != nil {
		// Not fatal; some environments start watcher late. Keep retrying.
		if s.tray.Logf != nil {
			s.tray.Logf("ggm: tray watcher registration pending: %v", err)
		}
		go s.retryRegister(ctx, conn)
	}

	// Update loop.
	go s.updateLoop(ctx)

	<-ctx.Done()
	return nil
}

type sniPixmap struct {
	Width  int32
	Height int32
	Data   []byte
}

type sniTooltip struct {
	IconName   string
	IconPixmap []sniPixmap
	Title      string
	Text       string
}

func (s *statusNotifierItem) tooltipValue(text string) sniTooltip {
	// ToolTip: (sa(iiay)ss) => icon_name, icon_pixmap[], title, description
	return sniTooltip{
		IconName:   "applications-internet",
		IconPixmap: []sniPixmap{},
		Title:      "ggm",
		Text:       text,
	}
}

func (s *statusNotifierItem) registerWithWatcher(conn *dbus.Conn) error {
	name := conn.Names()[0]
	obj := conn.Object(watcherName, watcherPath)
	call := obj.Call(watcherIface+".RegisterStatusNotifierItem", 0, name)
	return call.Err
}

func (s *statusNotifierItem) retryRegister(ctx context.Context, conn *dbus.Conn) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := s.registerWithWatcher(conn); err == nil {
				if s.tray.Logf != nil {
					s.tray.Logf("ggm: registered with StatusNotifierWatcher")
				}
				return
			}
		}
	}
}

func (s *statusNotifierItem) updateLoop(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.refresh()
		}
	}
}

func (s *statusNotifierItem) iconPixmaps() []sniPixmap {
	s.mu.Lock()
	p := s.pix
	s.mu.Unlock()
	if len(p.Pixels) == 0 {
		p = makeRobotIcon(0, false)
	}
	return []sniPixmap{{Width: p.Width, Height: p.Height, Data: p.Pixels}}
}

func (s *statusNotifierItem) refresh() {
	title, icon, tooltip, pix := s.tray.titleAndTooltip()
	s.mu.Lock()
	s.title, s.icon, s.tooltip, s.pix = title, icon, tooltip, pix
	s.mu.Unlock()
	if s.props != nil {
		_ = s.props.Set(sniInterface, "Title", dbus.MakeVariant(title))
		_ = s.props.Set(sniInterface, "IconName", dbus.MakeVariant(icon))
		_ = s.props.Set(sniInterface, "IconPixmap", dbus.MakeVariant(s.iconPixmaps()))
		_ = s.props.Set(sniInterface, "ToolTip", dbus.MakeVariant(s.tooltipValue(tooltip)))
	}
	if s.conn != nil {
		_ = s.conn.Emit(sniPath, sniInterface+".NewTitle")
		_ = s.conn.Emit(sniPath, sniInterface+".NewIcon")
		_ = s.conn.Emit(sniPath, sniInterface+".NewToolTip")
	}
	if s.menu != nil {
		s.menu.bumpRevision()
		s.menu.emitLayoutUpdated()
	}
}

// StatusNotifierItem methods
func (s *statusNotifierItem) Activate(x int32, y int32) *dbus.Error {
	// Left click: refresh now.
	go s.tray.refresh(context.Background())
	go s.refresh()
	return nil
}
func (s *statusNotifierItem) SecondaryActivate(x int32, y int32) *dbus.Error     { return nil }
func (s *statusNotifierItem) ContextMenu(x int32, y int32) *dbus.Error           { return nil }
func (s *statusNotifierItem) Scroll(delta int32, orientation string) *dbus.Error { return nil }

func (s *statusNotifierItem) logf(format string, args ...any) {
	if s.tray.Logf != nil {
		s.tray.Logf(format, args...)
	}
}

func (s *statusNotifierItem) quit() {
	// exit process cleanly; systemd/user will not restart unless configured? we use Restart=on-failure.
	// For manual quit, exit 0.
	os.Exit(0)
}
