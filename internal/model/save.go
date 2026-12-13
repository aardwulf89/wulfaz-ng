package model

import "wulfaz/internal/template"

// SaveFormat is the save file's format version (spec N). A save of another
// version is unusable: there is no migration.
const SaveFormat = 1

// CampaignSave is the campaign as written to disk (spec N): its progress and
// the hub party. Content is not saved; the units are rebuilt from it.
type CampaignSave struct {
	Format      int                  `json:"format"`
	Seed        int64                `json:"seed"`
	Cleared     map[string]bool      `json:"cleared"`
	Expeditions int                  `json:"expeditions"`
	Roster      []SavedUnit          `json:"roster"`
	Bag         []string             `json:"bag"`
	Equipped    map[string][2]string `json:"equipped"`
}

// SavedUnit is one roster unit of a save; everything else about the unit is
// rebuilt from its template at full HP, as the hub holds it.
type SavedUnit struct {
	ID         string `json:"id"`
	TemplateID string `json:"template"`
	Position   int    `json:"position"`
}

// CampaignResumed continues a saved campaign in the hub. SavePath is where
// its autosaves go ("" = never save).
type CampaignResumed struct {
	Save     CampaignSave
	Content  template.Content
	SavePath string
}

func (CampaignResumed) msgKind() Kind { return KindSetup }

// CampaignSaved reports an autosave: Code 0 when the file was written, 1
// when it failed (Message says why).
type CampaignSaved struct {
	Code    int
	Message string
}

func (CampaignSaved) msgKind() Kind { return KindResult }

// SaveDeleted reports the deletion of a won campaign's save: Code 0 when the
// file is gone, 1 when it failed (Message says why).
type SaveDeleted struct {
	Code    int
	Message string
}

func (SaveDeleted) msgKind() Kind { return KindResult }
