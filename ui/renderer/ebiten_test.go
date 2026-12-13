package renderer

import (
	"reflect"
	"slices"
	"testing"

	"wulfaz/internal/model"
)

func TestPauseMenuLines(t *testing.T) {
	settings := model.Settings{ResolutionIndex: 0, VSync: true}
	rows := []overlayLine{
		{"=== PAUSED ===", 0},
		{"  Resolution    < 1280 x 720 >", 30},
		{"  Fullscreen    < Off >", 50},
		{"  VSync         < On  >", 70},
		{"  Target button < Off >", 90},
		{"  Abandon expedition", 110},
		{"ESC to resume", 150},
	}
	at := func(cursor int, extra ...overlayLine) []overlayLine {
		want := slices.Clone(rows)
		want[1+cursor].Text = "> " + want[1+cursor].Text[2:]
		return append(want, extra...)
	}
	tests := []struct {
		name   string
		cursor int
		want   []overlayLine
	}{
		{"resolution row", model.PauseRowResolution, at(model.PauseRowResolution)},
		{
			"target button row shows its description", model.PauseRowTargetButton,
			at(model.PauseRowTargetButton, overlayLine{targetButtonHelp, 170}),
		},
		{"quit row", model.PauseRowQuit, at(model.PauseRowQuit)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pauseMenuLines(settings, tt.cursor); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("pauseMenuLines(cursor %d) =\n%+v\nwant\n%+v", tt.cursor, got, tt.want)
			}
		})
	}
}
