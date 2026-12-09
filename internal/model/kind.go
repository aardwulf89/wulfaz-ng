package model

// Kind says where a Msg comes from (spec J). Every Msg declares exactly one;
// a type without msgKind does not satisfy Msg, so it doesn't compile.
type Kind int

const (
	// KindInput is a player decision. Only tea.Actions lists it, and the
	// runtime takes it only as an Action.
	KindInput Kind = iota + 1
	// KindTimed is produced by the clock (tea.Due).
	KindTimed
	// KindResult is returned by a Cmd.
	KindResult
	// KindSetup comes from the environment (a run's seed and content).
	KindSetup
	// KindCheat is debug only, never in tea.Actions.
	KindCheat
	// KindView changes presentation state only.
	KindView
)

func (k Kind) String() string {
	switch k {
	case KindInput:
		return "input"
	case KindTimed:
		return "timed"
	case KindResult:
		return "result"
	case KindSetup:
		return "setup"
	case KindCheat:
		return "cheat"
	case KindView:
		return "view"
	}
	return "invalid"
}

// Msg is the sealed set of messages Update takes.
type Msg interface {
	msgKind() Kind
}

// KindOf returns msg's kind.
func KindOf(msg Msg) Kind { return msg.msgKind() }
