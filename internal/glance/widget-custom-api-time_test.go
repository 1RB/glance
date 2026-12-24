package glance

import (
	"testing"
	"time"
)

func TestCustomAPIParseTimeTimezone(t *testing.T) {
	originalLocal := time.Local
	time.Local = time.FixedZone("IST", 5*60*60+30*60)
	t.Cleanup(func() { time.Local = originalLocal })

	tests := []struct {
		name     string
		template string
		want     string
	}{
		{"unix", `{{ "1700000000" | parseTime "unix" | formatTime "DateTime" }}`, "2023-11-14 22:13:20"},
		{"unix start of day", `{{ "1700000000" | parseTime "unix" | startOfDay | formatTime "unix" }}`, "1699920000"},
		{"rfc3339", `{{ "2023-11-14T22:13:20Z" | parseTime "rfc3339" | formatTime "DateTime" }}`, "2023-11-14 22:13:20"},
		{"invalid unix", `{{ "invalid" | parseTime "unix" | formatTime "DateTime" }}`, "1970-01-01 00:00:00"},
		{"invalid rfc3339", `{{ "invalid" | parseTime "rfc3339" | formatTime "DateTime" }}`, "1970-01-01 00:00:00"},
		{"local unix", `{{ "1700000000" | parseLocalTime "unix" | formatTime "DateTime" }}`, "2023-11-15 03:43:20"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			widget := &customAPIWidget{Template: tt.template}
			if err := widget.initialize(); err != nil {
				t.Fatal(err)
			}

			widget.update(t.Context())
			if got := string(widget.CompiledHTML); got != tt.want {
				t.Errorf("rendered %q, want %q", got, tt.want)
			}
		})
	}
}
