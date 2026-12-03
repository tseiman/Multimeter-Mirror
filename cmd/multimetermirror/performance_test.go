package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/tseiman/Multimeter-Mirror/internal/display"
	"testing"
)

func BenchmarkSettingsLiveUpdates(b *testing.B) {
	application := test.NewApp()
	defer application.Quit()
	window := test.NewWindow(nil)
	defer window.Close()
	window.Resize(fyne.NewSize(393, 852))
	d := newDashboardForLayout(application, window, true)
	window.SetContent(d.root)
	d.setDisplayConfig(display.DisplayConfig{Mode: display.LayoutThree, Meas: display.MeasPower})
	s := display.Snapshot{Connected: true, MeasSource: display.MeasPower, Status: "Live", Identity: "HAMEG,HMC8012,FIXTURE,01.400", Fields: []display.Field{
		{Role: display.Main, Label: "Voltage", Number: "6.0023", Unit: "V DC"},
		{Role: display.Secondary, Label: "Current", Number: "12.345", Unit: "mA DC"},
		{Role: display.Power, Label: "Power", Number: "74.0984", Unit: "mW"},
	}}
	d.apply(s)
	d.deviceMenu()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			s.Fields[0].Number = "6.0024"
		} else {
			s.Fields[0].Number = "6.0023"
		}
		d.apply(s)
	}
	b.StopTimer()
	d.settings.close()
}

func TestSettingsKeepOnlyLatestDashboardReading(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	window := test.NewWindow(nil)
	defer window.Close()
	window.Resize(fyne.NewSize(393, 852))
	d := newDashboardForLayout(application, window, true)
	window.SetContent(d.root)
	snapshot := display.Snapshot{Connected: true, Status: "Live", Fields: []display.Field{{Role: display.Main, Label: "Voltage", Number: "1.0000", Unit: "V DC"}}}
	d.apply(snapshot)
	d.deviceMenu()
	for i := 0; i < 100; i++ {
		snapshot.Fields = []display.Field{{Role: display.Main, Label: "Voltage", Number: "2.0000", Unit: "V DC"}}
		d.apply(snapshot)
	}
	if d.rows[0].field.Number != "1.0000" {
		t.Fatal("covered dashboard was updated during settings")
	}
	if d.latest.Fields[0].Number != "2.0000" {
		t.Fatal("latest reading was not retained")
	}
	d.settings.close()
	if d.rows[0].field.Number != "2.0000" {
		t.Fatal("closing settings did not show newest reading")
	}
}

func TestSnapshotQueueCoalescesPendingFrames(t *testing.T) {
	var callbacks []func()
	var seen []float64
	queue := newSnapshotQueue(func(callback func()) { callbacks = append(callbacks, callback) }, func(s display.Snapshot) { seen = append(seen, s.Rate) })
	for i := 0; i < 1000; i++ {
		queue.submit(display.Snapshot{Rate: float64(i)})
	}
	if len(callbacks) != 1 {
		t.Fatalf("queued %d stale frames", len(callbacks))
	}
	callbacks[0]()
	if len(seen) != 1 || seen[0] != 999 {
		t.Fatal(seen)
	}
	queue.submit(display.Snapshot{Rate: 1000})
	if len(callbacks) != 2 {
		t.Fatal("new updates not scheduled after draining")
	}
	callbacks[1]()
	if seen[1] != 1000 {
		t.Fatal(seen)
	}
}
