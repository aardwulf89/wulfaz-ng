package tea

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"wulfaz/internal/model"
)

// validSave is a usable save of testContent: z1 cleared, two expeditions
// taken, one item in the bag and one worn.
func validSave() model.CampaignSave {
	return model.CampaignSave{
		Format:      model.SaveFormat,
		Seed:        5,
		Cleared:     map[string]bool{"z1": true},
		Expeditions: 2,
		Roster: []model.SavedUnit{
			{ID: "player_1", TemplateID: "goblin", Position: 0},
			{ID: "player_2", TemplateID: "orc", Position: 2},
		},
		Bag:      []string{"a_item"},
		Equipped: map[string][2]string{"player_1": {"b_item", ""}, "player_2": {}},
	}
}

func mustJSON(t *testing.T, s model.CampaignSave) []byte {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestDecodeSave(t *testing.T) {
	edit := func(f func(*model.CampaignSave)) model.CampaignSave {
		s := validSave()
		f(&s)
		return s
	}
	valid := mustJSON(t, validSave())
	tests := []struct {
		name    string
		data    []byte
		wantErr string // "" = accepted
	}{
		{name: "valid", data: valid},
		{name: "empty file", data: []byte{}, wantErr: "corrupt"},
		{name: "truncated", data: valid[:len(valid)/2], wantErr: "corrupt"},
		{name: "other format", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Format = 2 })), wantErr: "format 2"},
		{name: "unknown zone", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Cleared = map[string]bool{"zz": true} })), wantErr: `unknown zone "zz"`},
		{name: "unknown template", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Roster[1].TemplateID = "dragon" })), wantErr: "unknown unit template"},
		{name: "unknown item in bag", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Bag = []string{"x_item"} })), wantErr: "unknown item"},
		{name: "unknown item in slot", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Equipped["player_2"] = [2]string{"", "x_item"} })), wantErr: "unknown item"},
		{name: "no units", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Roster, s.Equipped = nil, map[string][2]string{} })), wantErr: "no units"},
		{name: "duplicate unit id", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Roster[1].ID = "player_1" })), wantErr: "duplicate unit id"},
		{name: "slots for a unit not in the roster", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Equipped["ghost"] = [2]string{} })), wantErr: "not in the roster"},
		{name: "unit without slots", data: mustJSON(t, edit(func(s *model.CampaignSave) { delete(s.Equipped, "player_2") })), wantErr: "no item slots"},
		{name: "negative expeditions", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Expeditions = -1 })), wantErr: "expeditions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecodeSave(tt.data, testContent())
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("DecodeSave: %v", err)
				}
				if !reflect.DeepEqual(got, validSave()) {
					t.Errorf("decoded %+v, want %+v", got, validSave())
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want one containing %q", err, tt.wantErr)
			}
			if strings.Contains(err.Error(), "\n") {
				t.Errorf("err %q is not one line", err)
			}
		})
	}
}

func readSave(t *testing.T, path string) model.CampaignSave {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := DecodeSave(data, testContent())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSaveCampaign_WritesAndReadsBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "campaign.json")
	if got := SaveCampaign(path, validSave())(); got != (model.CampaignSaved{}) {
		t.Fatalf("SaveCampaign = %+v, want success", got)
	}
	if got := readSave(t, path); !reflect.DeepEqual(got, validSave()) {
		t.Errorf("read back %+v, want %+v", got, validSave())
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("dir holds %d entries, want only the save (no temp leftovers)", len(entries))
	}
}

func TestSaveCampaign_CreatesDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "campaign.json")
	if got := SaveCampaign(path, validSave())(); got != (model.CampaignSaved{}) {
		t.Fatalf("SaveCampaign = %+v, want success", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("save not written: %v", err)
	}
}

func TestSaveCampaign_FailureKeepsOldFile(t *testing.T) {
	t.Run("unwritable dir", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root ignores directory permissions")
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "campaign.json")
		if got := SaveCampaign(path, validSave())(); got != (model.CampaignSaved{}) {
			t.Fatalf("first save failed: %+v", got)
		}
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		other := validSave()
		other.Expeditions = 9
		got := SaveCampaign(path, other)()
		saved, ok := got.(model.CampaignSaved)
		if !ok || saved.Code != 1 || saved.Message == "" {
			t.Fatalf("SaveCampaign = %+v, want Code 1 with a message", got)
		}
		if s := readSave(t, path); !reflect.DeepEqual(s, validSave()) {
			t.Errorf("old save changed to %+v", s)
		}
	})
	t.Run("path is a directory", func(t *testing.T) {
		path := t.TempDir()
		got := SaveCampaign(path, validSave())()
		if saved, ok := got.(model.CampaignSaved); !ok || saved.Code != 1 {
			t.Fatalf("SaveCampaign = %+v, want Code 1", got)
		}
	})
}

func TestDeleteSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "campaign.json")
	if err := os.WriteFile(path, mustJSON(t, validSave()), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := DeleteSave(path)(); got != (model.SaveDeleted{}) {
		t.Fatalf("DeleteSave = %+v, want success", got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("file still there: %v", err)
	}
	if got := DeleteSave(path)(); got != (model.SaveDeleted{}) {
		t.Errorf("DeleteSave of a missing file = %+v, want success", got)
	}
}

func TestCampaignSaved_SetsAndClearsNotice(t *testing.T) {
	m, cmd := hubModel().Update(model.CampaignSaved{Code: 1, Message: "disk full"})
	if m.SaveNotice != "Could not save the campaign: disk full" || cmd != nil {
		t.Fatalf("notice %q cmd %v", m.SaveNotice, cmd != nil)
	}
	m, _ = m.Update(model.CampaignSaved{})
	if m.SaveNotice != "" {
		t.Errorf("notice %q after a good save, want cleared", m.SaveNotice)
	}
	won := hubModel()
	won.Phase = model.PhaseCampaignWon
	won, _ = won.Update(model.SaveDeleted{Code: 1, Message: "busy"})
	if won.SaveNotice != "Could not delete the finished campaign's save: busy" {
		t.Errorf("notice %q", won.SaveNotice)
	}
}
