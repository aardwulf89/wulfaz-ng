package model

// The pause settings menu's rows, top to bottom: CombatModel.PauseMenuCursor
// holds one.
const (
	PauseRowResolution = iota
	PauseRowFullscreen
	PauseRowVSync
	PauseRowTargetButton
	PauseRowQuit

	// PauseMenuItemCount is the number of rows.
	PauseMenuItemCount
)

type Settings struct {
	ResolutionIndex int
	Fullscreen      bool
	VSync           bool
	TargetButton    bool // always show the targeting button (M2.3)
}

var ResolutionPresets = [][2]int{
	{1280, 720},
	{1280, 800},
	{1920, 1080},
	{2560, 1440},
}

func DefaultSettings() Settings {
	return Settings{ResolutionIndex: 0, Fullscreen: false, VSync: true}
}

func (s Settings) WindowSize() (int, int) {
	idx := s.ResolutionIndex
	if idx < 0 || idx >= len(ResolutionPresets) {
		idx = 0
	}
	return ResolutionPresets[idx][0], ResolutionPresets[idx][1]
}
