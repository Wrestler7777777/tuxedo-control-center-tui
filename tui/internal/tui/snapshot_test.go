package tui

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/dbus"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/models"
)

func TestParseStringArrayValid(t *testing.T) {
	got, err := parseStringArray(`["Balanced","Performance"]`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Balanced", "Performance"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseStringArrayRejectsMalformedJSON(t *testing.T) {
	if _, err := parseStringArray(`not-json`); err == nil {
		t.Fatal("expected malformed JSON to return an error")
	}
}

func keyRunes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

var ansiSGR = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string {
	return ansiSGR.ReplaceAllString(s, "")
}

func TestProfileApplyTargetRouting(t *testing.T) {
	method, value := profileApplyTarget(models.Profile{ID: "id-1", Name: "name"})
	if method != "SetTempProfileById" || value != "id-1" {
		t.Fatalf("got %s %q, want SetTempProfileById id-1", method, value)
	}
	method, value = profileApplyTarget(models.Profile{Name: "name"})
	if method != "SetTempProfile" || value != "name" {
		t.Fatalf("got %s %q, want SetTempProfile name", method, value)
	}
}

func TestNextChargeThreshold(t *testing.T) {
	list := []int32{10, 20, 30}
	tests := []struct {
		name     string
		list     []int32
		current  int32
		increase bool
		want     int32
		wantOK   bool
	}{
		{name: "forward from middle", list: list, current: 20, increase: true, want: 30, wantOK: true},
		{name: "forward wraps", list: list, current: 30, increase: true, want: 10, wantOK: true},
		{name: "backward from middle", list: list, current: 20, increase: false, want: 10, wantOK: true},
		{name: "backward wraps", list: list, current: 10, increase: false, want: 30, wantOK: true},
		{name: "missing current forward", list: list, current: 99, increase: true, want: 10, wantOK: true},
		{name: "missing current backward", list: list, current: 99, increase: false, want: 30, wantOK: true},
		{name: "empty list", current: 0, increase: true, wantOK: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := nextChargeThreshold(tc.list, tc.current, tc.increase)
			if ok != tc.wantOK || got != tc.want {
				t.Fatalf("got (%d, %v), want (%d, %v)", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestChargeThresholdEmptyList(t *testing.T) {
	for _, isStart := range []bool{true, false} {
		m := &Model{snapshot: &Snapshot{}}
		cmd := cycleChargeThresholdCmd(m, true, isStart)
		msg := cmd()
		res, ok := msg.(writeResultMsg)
		if !ok || res.ok {
			t.Fatalf("got %#v, want a rejected write result", msg)
		}
		want := "No Charge start threshold values available"
		if !isStart {
			want = "No Charge end threshold values available"
		}
		if res.status != want {
			t.Fatalf("got status %q, want %q", res.status, want)
		}
	}
}

func TestAddPopupKeyRouting(t *testing.T) {
	m := &Model{snapshot: &Snapshot{}}
	openAddPopup(m)
	_, _ = handlePopupKey(m, keyRunes("abc"))
	if m.popupName != "abc" {
		t.Fatalf("typed name = %q, want abc", m.popupName)
	}
	_, _ = handlePopupKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
	if m.popupName != "ab" {
		t.Fatalf("name after backspace = %q, want ab", m.popupName)
	}
	_, _ = handlePopupKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.popup != popupNone || m.popupName != "" {
		t.Fatalf("escape did not cancel and clear the popup: popup=%v name=%q", m.popup, m.popupName)
	}
	openAddPopup(m)
	_, _ = handlePopupKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.popupErr != "name is required" {
		t.Fatalf("empty name error = %q, want name is required", m.popupErr)
	}
}

func TestEditPopupDeepCopyRouting(t *testing.T) {
	original := &models.ProfileDisplay{Brightness: 50}
	p := models.Profile{ID: "custom-edit", Name: "custom", Display: original}
	s := &Snapshot{
		Profiles:       []models.Profile{p},
		CustomProfiles: []models.Profile{p},
	}
	m := &Model{snapshot: s}
	openEditPopup(m)
	if m.popup != popupEdit {
		t.Fatalf("edit popup did not open: %v", m.popup)
	}
	_, _ = handlePopupKey(m, keyRunes("l"))
	if m.popupEdit.Display == nil || m.popupEdit.Display.Brightness != 51 {
		t.Fatalf("inline brightness edit = %#v, want 51", m.popupEdit.Display)
	}
	if original.Brightness != 50 {
		t.Fatalf("snapshot brightness mutated to %v", original.Brightness)
	}
	_, _ = handlePopupKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.popup != popupNone {
		t.Fatalf("escape did not close edit popup: %v", m.popup)
	}
	if original.Brightness != 50 {
		t.Fatalf("cancel mutated snapshot brightness to %v", original.Brightness)
	}
}

func TestPopupRejectsNonCustomProfile(t *testing.T) {
	p := models.Profile{ID: "system", Name: "Default"}
	m := &Model{snapshot: &Snapshot{Profiles: []models.Profile{p}}}
	openEditPopup(m)
	if m.popup != popupNone || m.status != "only custom profiles are editable" {
		t.Fatalf("edit rejection: popup=%v status=%q", m.popup, m.status)
	}
	openDeletePopup(m)
	if m.popup != popupNone || m.status != "only custom profiles are deletable" {
		t.Fatalf("delete rejection: popup=%v status=%q", m.popup, m.status)
	}
}

func TestDeletePopupCancelRouting(t *testing.T) {
	p := models.Profile{ID: "custom-delete", Name: "delete"}
	s := &Snapshot{
		Profiles:       []models.Profile{p},
		CustomProfiles: []models.Profile{p},
	}
	m := &Model{snapshot: s}
	openDeletePopup(m)
	_, _ = handlePopupKey(m, keyRunes("n"))
	if m.popup != popupNone {
		t.Fatalf("cancel did not close delete popup: %v", m.popup)
	}
	if len(s.CustomProfiles) != 1 || s.CustomProfiles[0].ID != p.ID {
		t.Fatalf("cancel changed the custom profile list: %#v", s.CustomProfiles)
	}
}

func TestProfilePersistResultUpdatesSnapshot(t *testing.T) {
	old := models.Profile{ID: "old", Name: "old"}
	next := []models.Profile{{ID: "new", Name: "new"}}
	s := &Snapshot{
		Profiles:       []models.Profile{old},
		CustomProfiles: []models.Profile{old},
	}
	m := &Model{snapshot: s}
	_, _ = m.Update(profilesPersistResultMsg{
		status:         "edit profile: OK",
		ok:             true,
		profileList:    next,
		profileListSet: true,
	})
	if got := allProfiles(s); len(got) != 1 || got[0].ID != "new" {
		t.Fatalf("profile list after persistence = %#v, want new profile", got)
	}
}

func TestModeSignalPayloadAndBanner(t *testing.T) {
	ch := make(chan *dbus.Signal, 1)
	ch <- &dbus.Signal{Body: []any{true}}
	msg := signalCmd(ch)()
	got, ok := msg.(modeSignalMsg)
	if !ok || !got.pending {
		t.Fatalf("signal message = %#v, want pending=true", msg)
	}
	m := &Model{snapshot: &Snapshot{Healthy: true}}
	_, _ = m.Update(got)
	if !m.pendingReapply {
		t.Fatal("pending signal did not set the banner state")
	}
	if body := plain(m.View()); !strings.Contains(body, "mode reapply pending") {
		t.Fatalf("pending banner missing from view:\n%s", body)
	}
	_, _ = m.Update(clearPendingMsg{})
	if m.pendingReapply {
		t.Fatal("clear timer did not clear the pending banner")
	}
	m.pendingReapply = true
	_, _ = m.Update(consumeResultMsg{pending: false})
	if m.pendingReapply {
		t.Fatal("false consume result did not clear the pending banner")
	}

	ch = make(chan *dbus.Signal, 1)
	ch <- &dbus.Signal{Body: []any{false}}
	msg = signalCmd(ch)()
	got, ok = msg.(modeSignalMsg)
	if !ok || got.pending {
		t.Fatalf("false signal message = %#v, want pending=false", msg)
	}
}

func TestSyntheticDisplayRendering(t *testing.T) {
	mode := models.DisplayMode{
		RefreshRates: []float64{60, 144},
		XResolution:  1920,
		YResolution:  1080,
	}
	other := models.DisplayMode{
		RefreshRates: []float64{60},
		XResolution:  1280,
		YResolution:  720,
	}
	s := &Snapshot{DisplayModes: []models.DisplayFreqRes{{
		DisplayName:  "eDP-1",
		ActiveMode:   mode,
		DisplayModes: []models.DisplayMode{mode, other},
	}}}
	got := plain(screenDisplays(&Model{snapshot: s}))
	for _, want := range []string{"eDP-1", "1920x1080", "60/144 Hz", "1280x720"} {
		if !strings.Contains(got, want) {
			t.Errorf("display rendering missing %q:\n%s", want, got)
		}
	}
}

func TestSyntheticKeyboardRendering(t *testing.T) {
	s := &Snapshot{KeyboardCaps: models.KeyboardCapabilities{
		Modes:         []int{1, 7},
		Zones:         2,
		MaxBrightness: 100,
	}}
	got := plain(screenKeyboard(&Model{snapshot: s}))
	if !strings.Contains(got, "1, 7") {
		t.Fatalf("keyboard modes missing from rendering:\n%s", got)
	}
}

func TestSyntheticChargingRendering(t *testing.T) {
	s := &Snapshot{
		ChargingProfiles:     []string{"Balanced", "Performance"},
		ChargingPriorities:   []string{"Priority A"},
		ChargeStartAvailable: []int32{10, 20},
		ChargeEndAvailable:   []int32{30, 40},
	}
	got := plain(screenSettings(&Model{snapshot: s}))
	for _, want := range []string{"Balanced, Performance", "Priority A", "10, 20", "30, 40"} {
		if !strings.Contains(got, want) {
			t.Errorf("charging rendering missing %q:\n%s", want, got)
		}
	}
}
