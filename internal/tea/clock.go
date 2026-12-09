package tea

import "wulfaz/internal/model"

// NextDeadline returns when the next Timed Msg falls due: the end of an
// active combat's presentation schedule, if Update would act on it then.
// It is the only source of clock time the game waits on (spec J).
func NextDeadline(m Model) (int64, bool) {
	s := m.Combat.Schedule
	if len(s) == 0 {
		return 0, false
	}
	end := s[len(s)-1].End()
	if !Accepts(m, model.PresentationFinished{Timestamp: end}) {
		return 0, false
	}
	return end, true
}

// Due returns the Timed Msgs due at now.
func Due(m Model, now int64) []model.Msg {
	if t, ok := NextDeadline(m); ok && now >= t {
		return []model.Msg{model.PresentationFinished{Timestamp: now}}
	}
	return nil
}
