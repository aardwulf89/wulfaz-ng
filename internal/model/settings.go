package model

// PauseMenuItemCount is the number of rows in the pause settings menu
// (Resolution, Fullscreen, VSync, Target button, Quit).
const PauseMenuItemCount = 5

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
