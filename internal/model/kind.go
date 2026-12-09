package model

// Kind says where a Msg comes from (spec J). Every Msg declares exactly one;
// a type without msgKind does not satisfy Msg, so it doesn't compile.
type Kind int

const (
	// KindInput is a player decision. Only tea.Actions lists it, and the
	// runtime takes it only as an Action.
	KindInput Kind = iota + 1
	// KindResult is returned by a Cmd.
	KindResult
	// KindSetup comes from the environment (a run's seed and content).
	KindSetup
	// KindCheat is debug only, never in tea.Actions.
	KindCheat
)

func (k Kind) String() string {
	switch k {
	case KindInput:
		return "input"
	case KindResult:
		return "result"
	case KindSetup:
		return "setup"
	case KindCheat:
		return "cheat"
	}
	return "invalid"
}

// Msg is the sealed set of messages Update takes.
//
//sumtype:decl
type Msg interface {
	msgKind() Kind
}

// KindOf returns msg's kind.
func KindOf(msg Msg) Kind { return msg.msgKind() }
