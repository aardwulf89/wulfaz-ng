package tea

import (
	"fmt"

	"wulfaz/internal/model"
)

// Runtime owns the model and is the only way to dispatch (spec J): player
// input only as a listed Action, cheats only through Cheat, setup and view
// Msgs through Send, timed Msgs through Tick. Results come only from Cmds.
type Runtime struct {
	model   Model
	observe func(model.Msg)
}

// NewRuntime starts a runtime on m.
func NewRuntime(m Model) *Runtime {
	return &Runtime{model: m}
}

// Model returns the current model.
func (r *Runtime) Model() Model { return r.model }

// SetObserver calls f for every Msg dispatched, Results included.
func (r *Runtime) SetObserver(f func(model.Msg)) { r.observe = f }

// Send dispatches a Setup or View Msg.
func (r *Runtime) Send(msg model.Msg) error {
	switch k := model.KindOf(msg); k {
	case model.KindSetup, model.KindView:
		r.dispatch(msg)
		return nil
	default:
		return fmt.Errorf("runtime: Send takes setup and view Msgs, got %T (%v)", msg, k)
	}
}

// Do dispatches a listed action.
func (r *Runtime) Do(a Action) { r.dispatch(a.msg) }

// DoKey dispatches the action with key k if Actions lists it at now.
func (r *Runtime) DoKey(k ActionKey, now int64) bool {
	for _, a := range Actions(r.model, now) {
		if a.key == k {
			r.Do(a)
			return true
		}
	}
	return false
}

// Tick dispatches the Timed Msgs due at now.
func (r *Runtime) Tick(now int64) {
	for _, msg := range Due(r.model, now) {
		r.dispatch(msg)
	}
}

// Cheat dispatches a Cheat Msg.
func (r *Runtime) Cheat(msg model.Msg) error {
	if k := model.KindOf(msg); k != model.KindCheat {
		return fmt.Errorf("runtime: Cheat takes cheat Msgs, got %T (%v)", msg, k)
	}
	r.dispatch(msg)
	return nil
}

func (r *Runtime) dispatch(msg model.Msg) {
	if batch, ok := msg.(model.BatchedMsgs); ok {
		for _, m := range batch.Msgs {
			r.dispatch(m)
		}
		return
	}
	if r.observe != nil {
		r.observe(msg)
	}
	var cmd model.Cmd
	r.model, cmd = r.model.Update(msg)
	if cmd != nil {
		if result := cmd(); result != nil {
			r.dispatch(result)
		}
	}
}
