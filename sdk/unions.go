package openwebhands

// ActInstructionValue is what Act accepts: a natural-language instruction, or an
// Action that Observe returned. It mirrors Client's union type of the same
// name, including the two constructors.
type ActInstructionValue struct {
	value actInstructionValue
}

type actInstructionValue interface {
	isActInstruction()
}

type actInstruction string

func (actInstruction) isActInstruction() {}

// observedAction is the Action variant of the union. It is a wrapper because Go
// will not let a method be attached to a type from another package, and Action
// belongs to contracts.
type observedAction struct{ action Action }

func (observedAction) isActInstruction() {}

// ActInstruction constructs a natural-language act instruction.
func ActInstruction(value string) ActInstructionValue {
	return ActInstructionValue{value: actInstruction(value)}
}

// ObservedAction constructs an act instruction from an action returned by Observe.
func ObservedAction(value Action) ActInstructionValue {
	return ActInstructionValue{value: observedAction{action: value}}
}

// Instruction returns the natural-language instruction, if this is one.
func (v ActInstructionValue) Instruction() (string, bool) {
	s, ok := v.value.(actInstruction)
	return string(s), ok
}

// Action returns the action, if this value is one.
func (v ActInstructionValue) Action() (Action, bool) {
	o, ok := v.value.(observedAction)
	return o.action, ok
}
