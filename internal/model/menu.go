package model

// Menu is the pause menu (spec P, P3b): open on any screen, its cursor on
// one of tea.MenuRows, and a destructive exit waiting for Y or N.
type Menu struct {
	Open    bool
	Cursor  int         // an index into tea.MenuRows(m)
	Confirm MenuConfirm // ConfirmNone unless a confirm is up
}

// MenuConfirm is the confirm a destructive exit waits on.
type MenuConfirm int

const (
	ConfirmNone        MenuConfirm = iota
	ConfirmAbandon                 // Abandon expedition, from the open menu
	ConfirmNewCampaign             // New Campaign over a save file, on the title (menu closed)
	ConfirmQuitUnsaved             // Save and quit to title while the save is not on file
	ConfirmExitUnsaved             // Save and exit game while the save is not on file
)

// MenuRow is one row of the pause menu, top to bottom: the settings rows,
// then the run rows that apply to the screen.
type MenuRow int

const (
	MenuRowUnknown MenuRow = iota
	MenuRowResolution
	MenuRowFullscreen
	MenuRowVSync
	MenuRowTargetButton
	MenuRowQuitToTitle // Save and quit to title
	MenuRowAbandon     // Abandon expedition (confirms)
	MenuRowExit        // Save and exit game; "Exit game" with no campaign
)

// IsSetting reports whether r is a settings row, which Left/Right cycle.
func (r MenuRow) IsSetting() bool {
	return r >= MenuRowResolution && r <= MenuRowTargetButton
}

// MenuOpened signals the player opened the pause menu.
type MenuOpened struct{}

func (MenuOpened) msgKind() Kind { return KindInput }

// MenuClosed signals the player closed the pause menu.
type MenuClosed struct{}

func (MenuClosed) msgKind() Kind { return KindInput }

// MenuNavigated signals the menu's cursor moved (-1 up, +1 down).
type MenuNavigated struct{ Delta int }

func (MenuNavigated) msgKind() Kind { return KindInput }

// AbandonRequested signals the player chose Abandon expedition: its confirm
// opens.
type AbandonRequested struct{}

func (AbandonRequested) msgKind() Kind { return KindInput }

// ConfirmCanceled signals the player backed out of a confirm.
type ConfirmCanceled struct{}

func (ConfirmCanceled) msgKind() Kind { return KindInput }

// NewCampaignRequested signals the player chose New Campaign on the title
// over a save file: its confirm opens.
type NewCampaignRequested struct{}

func (NewCampaignRequested) msgKind() Kind { return KindInput }

// QuitUnsavedRequested signals the player chose Save and quit to title while
// the campaign's last state is not on file: its confirm opens.
type QuitUnsavedRequested struct{}

func (QuitUnsavedRequested) msgKind() Kind { return KindInput }

// ExitUnsavedRequested signals the player chose Save and exit game while the
// campaign's last state is not on file: its confirm opens.
type ExitUnsavedRequested struct{}

func (ExitUnsavedRequested) msgKind() Kind { return KindInput }
