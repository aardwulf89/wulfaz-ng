package app

import (
	"testing"

	"wulfaz/internal/model"
)

func TestSettings_RoundTrip(t *testing.T) {
	on := model.DefaultSettings()
	on.TargetButton = true
	on.ResolutionIndex = 2
	for name, s := range map[string]model.Settings{
		"target button on": on,
		"defaults":         model.DefaultSettings(),
	} {
		t.Run(name, func(t *testing.T) {
			if got := parseSettings([]byte(formatSettings(s))); got != s {
				t.Errorf("round trip = %+v, want %+v", got, s)
			}
		})
	}

	t.Run("missing key is off", func(t *testing.T) {
		if got := parseSettings([]byte("resolution 1280 720\n")); got.TargetButton {
			t.Error("TargetButton = true without the key")
		}
	})
}
