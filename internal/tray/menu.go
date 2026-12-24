package tray

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

type dbusMenu struct {
	sni *statusNotifierItem

	mu       sync.Mutex
	revision uint32
}

func newDBusMenu(s *statusNotifierItem) *dbusMenu {
	return &dbusMenu{sni: s, revision: 1}
}

func (m *dbusMenu) bumpRevision() {
	m.mu.Lock()
	m.revision++
	m.mu.Unlock()
}

func (m *dbusMenu) getRevision() uint32 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.revision
}

func (m *dbusMenu) emitLayoutUpdated() {
	m.sni.mu.Lock()
	conn := m.sni.conn
	m.sni.mu.Unlock()
	if conn != nil {
		_ = conn.Emit(menuPath, menuInterface+".LayoutUpdated", m.getRevision(), int32(0))
	}
}

// DBusmenu properties
func (m *dbusMenu) Version() (uint32, *dbus.Error) {
	return 3, nil
}

func (m *dbusMenu) TextDirection() (string, *dbus.Error) {
	return "ltr", nil
}

func (m *dbusMenu) Status() (string, *dbus.Error) {
	return "normal", nil
}

func (m *dbusMenu) IconThemePath() ([]string, *dbus.Error) {
	return []string{}, nil
}

func (m *dbusMenu) AboutToShow(id int32) (bool, *dbus.Error) {
	// Refresh layout before showing root menu.
	if id == 0 {
		m.sni.refresh()
		return true, nil
	}
	return false, nil
}

func (m *dbusMenu) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	updates := []int32{}
	for _, id := range ids {
		if id == 0 {
			m.sni.refresh()
			updates = append(updates, id)
		}
	}
	return updates, []int32{}, nil
}

func (m *dbusMenu) GetGroupProperties(ids []int32, propertyNames []string) ([]dbusMenuPropertyGroup, *dbus.Error) {
	out := make([]dbusMenuPropertyGroup, 0, len(ids))
	for _, id := range ids {
		props := m.propertiesFor(id)
		if len(propertyNames) > 0 {
			filtered := map[string]dbus.Variant{}
			for _, name := range propertyNames {
				if v, ok := props[name]; ok {
					filtered[name] = v
				}
			}
			props = filtered
		}
		out = append(out, dbusMenuPropertyGroup{ID: id, Properties: props})
	}
	return out, nil
}

func (m *dbusMenu) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	props := m.propertiesFor(id)
	v, ok := props[name]
	if !ok {
		return dbus.MakeVariant(""), nil
	}
	return v, nil
}

func (m *dbusMenu) Event(id int32, eventId string, data dbus.Variant, timestamp uint32) *dbus.Error {
	if eventId != "clicked" {
		return nil
	}
	switch id {
	case 10: // refresh
		go func() {
			m.sni.tray.refresh(contextBackground())
			m.sni.refresh()
		}()
	case 11: // open billing
		go openBillingPage()
	case 12: // quit
		go m.sni.quit()
	}
	return nil
}

func (m *dbusMenu) EventGroup(events []dbusMenuEvent) ([]int32, *dbus.Error) {
	for _, e := range events {
		m.Event(e.ID, e.EventID, e.Data, e.Timestamp)
	}
	return []int32{}, nil
}

type dbusMenuEvent struct {
	ID        int32
	EventID   string
	Data      dbus.Variant
	Timestamp uint32
}

type dbusMenuPropertyGroup struct {
	ID         int32
	Properties map[string]dbus.Variant
}

type dbusMenuLayout struct {
	ID         int32
	Properties map[string]dbus.Variant
	Children   []dbus.Variant
}

func (m *dbusMenu) GetLayout(parentId int32, recursionDepth int32, propertyNames []string) (uint32, dbusMenuLayout, *dbus.Error) {
	_ = recursionDepth
	_ = propertyNames
	// We only support root.
	layout := m.layoutFor(parentId)
	return m.getRevision(), layout, nil
}

func (m *dbusMenu) layoutFor(id int32) dbusMenuLayout {
	if id != 0 {
		return dbusMenuLayout{ID: id, Properties: m.propertiesFor(id), Children: []dbus.Variant{}}
	}
	childrenIDs := m.childIDs()
	children := make([]dbus.Variant, 0, len(childrenIDs))
	for _, cid := range childrenIDs {
		children = append(children, dbus.MakeVariant(dbusMenuLayout{
			ID:         cid,
			Properties: m.propertiesFor(cid),
			Children:   []dbus.Variant{},
		}))
	}
	return dbusMenuLayout{
		ID:         0,
		Properties: m.propertiesFor(0),
		Children:   children,
	}
}

func (m *dbusMenu) childIDs() []int32 {
	ids := []int32{1, 2, 3, 4, 5, 6}
	r := m.sni.tray.snapshot()
	maxModels := 5
	if len(r.Models) < maxModels {
		maxModels = len(r.Models)
	}
	for i := 0; i < maxModels; i++ {
		ids = append(ids, int32(20+i))
	}
	if len(r.Warnings) > 0 {
		ids = append(ids, 7)
	}
	ids = append(ids, 9, 10, 11, 12)
	return ids
}

func (m *dbusMenu) propertiesFor(id int32) map[string]dbus.Variant {
	r := m.sni.tray.snapshot()
	props := map[string]dbus.Variant{}
	switch id {
	case 0:
		props["children-display"] = dbus.MakeVariant("submenu")
	case 1:
		label := fmt.Sprintf("Copilot usage — %s (%04d-%02d)", r.Username, r.PeriodYear, r.PeriodMonth)
		props["label"] = dbus.MakeVariant(label)
		props["enabled"] = dbus.MakeVariant(false)
	case 2:
		if r.IncludedCredits.HasLimit && r.IncludedCredits.IncludedUnits > 0 {
			props["label"] = dbus.MakeVariant(fmt.Sprintf("Included: %.0f / %.0f AI credits (%.1f%%)", r.IncludedCredits.UsedUnits, r.IncludedCredits.IncludedUnits, r.IncludedCredits.PercentUsed()))
		} else {
			props["label"] = dbus.MakeVariant(fmt.Sprintf("Included: %.0f AI credits used", r.IncludedCredits.UsedUnits))
		}
		props["enabled"] = dbus.MakeVariant(false)
	case 3:
		if r.AdditionalUsage.HasLimit && r.AdditionalUsage.IncludedUnits > 0 {
			pct := (r.AdditionalUsage.NetAmount / r.AdditionalUsage.IncludedUnits) * 100
			props["label"] = dbus.MakeVariant(fmt.Sprintf("Additional: $%.2f / $%.2f (%.1f%%)", r.AdditionalUsage.NetAmount, r.AdditionalUsage.IncludedUnits, pct))
		} else {
			props["label"] = dbus.MakeVariant(fmt.Sprintf("Additional: $%.2f", r.AdditionalUsage.NetAmount))
		}
		props["enabled"] = dbus.MakeVariant(false)
	case 4:
		props["label"] = dbus.MakeVariant(fmt.Sprintf("Net/addl credits: %.0f   Updated %s", r.AdditionalUsage.AdditionalUsed, r.GeneratedAt.Format("15:04")))
		props["enabled"] = dbus.MakeVariant(false)
	case 5:
		props["type"] = dbus.MakeVariant("separator")
	case 6:
		props["label"] = dbus.MakeVariant("Top models (incl / addl / $addl)")
		props["enabled"] = dbus.MakeVariant(false)
	case 7:
		w := r.Warnings[0]
		if len(w) > 90 {
			w = w[:89] + "…"
		}
		props["label"] = dbus.MakeVariant("Warning: " + w)
		props["enabled"] = dbus.MakeVariant(false)
	case 9:
		props["type"] = dbus.MakeVariant("separator")
	case 10:
		props["label"] = dbus.MakeVariant("Refresh now")
		props["enabled"] = dbus.MakeVariant(true)
	case 11:
		props["label"] = dbus.MakeVariant("Open billing settings")
		props["enabled"] = dbus.MakeVariant(true)
	case 12:
		props["label"] = dbus.MakeVariant("Quit")
		props["enabled"] = dbus.MakeVariant(true)
	default:
		// model rows 20+
		if id >= 20 {
			idx := int(id - 20)
			if idx >= 0 && idx < len(r.Models) {
				mm := r.Models[idx]
				name := mm.Model
				if len(name) > 28 {
					name = name[:27] + "…"
				}
				props["label"] = dbus.MakeVariant(fmt.Sprintf("%-28s %7.0f %7.0f %8s", name, mm.IncludedCredits, mm.AdditionalCredits, formatMoney(mm.AdditionalUsageUSD)))
				props["enabled"] = dbus.MakeVariant(false)
				return props
			}
		}
		props["label"] = dbus.MakeVariant("")
		props["enabled"] = dbus.MakeVariant(false)
	}
	return props
}

func formatMoney(v float64) string { return fmt.Sprintf("$%.2f", v) }

func contextBackground() context.Context {
	ctx, _ := context.WithTimeout(context.Background(), 30*time.Second)
	return ctx
}
