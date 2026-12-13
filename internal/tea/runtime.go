package tea

import (
	"fmt"

	"wulfaz/internal/model"
)

// Runtime owns the model and is the only way to dispatch (spec J): player
// input only as a listed Action, cheats only through Cheat, setup Msgs
// through Send. Results come only from Cmds.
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

// Send dispatches a Setup Msg.
func (r *Runtime) Send(msg model.Msg) error {
	k := model.KindOf(msg)
	switch k {
	case model.KindSetup:
		r.dispatch(msg)
		r.run(r.model.autosave())
		return nil
	case model.KindInput, model.KindResult, model.KindCheat:
		// Refused below: these arrive through Do, Cmds and Cheat.
	}
	return fmt.Errorf("runtime: Send takes setup Msgs, got %T (%v)", msg, k)
}

// Do takes a listed action: the Model Actions computed for it, then its
// Cmd chain. a must be listed from the runtime's current Model.
func (r *Runtime) Do(a Action) {
	if r.observe != nil {
		r.observe(a.msg)
	}
	r.model = a.next
	r.run(a.cmd)
	r.run(r.model.autosave())
}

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

// Cheat dispatches a Cheat Msg.
func (r *Runtime) Cheat(msg model.Msg) error {
	if k := model.KindOf(msg); k != model.KindCheat {
		return fmt.Errorf("runtime: Cheat takes cheat Msgs, got %T (%v)", msg, k)
	}
	next, cmd, ok := accept(r.model, msg)
	if !ok {
		return fmt.Errorf("runtime: %T%+v rejected in this state", msg, msg)
	}
	if r.observe != nil {
		r.observe(msg)
	}
	r.model = next
	r.run(cmd)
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
	r.run(cmd)
}

// run executes cmd and dispatches its result.
func (r *Runtime) run(cmd model.Cmd) {
	if cmd != nil {
		if result := cmd(); result != nil {
			r.dispatch(result)
		}
	}
}
