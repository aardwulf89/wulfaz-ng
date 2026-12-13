package model

import "wulfaz/internal/template"

// CampaignResumed resumes a save: Data is the save file's bytes, holding the
// whole saved Model, which continues in the phase it was saved in. SavePath
// is where its autosaves go ("" = never save).
type CampaignResumed struct {
	Data     []byte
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
