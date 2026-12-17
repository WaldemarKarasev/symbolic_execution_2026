package internal

import (
	"go/types"
	"symbolic-execution-course/internal/symbolic"

	"golang.org/x/tools/go/ssa"
)

func (interpreter *Interpreter) interpretAlloc(instr *ssa.Alloc) []Interpreter {
	objectType := instr.Type().Underlying().(*types.Pointer).Elem()
	ref := interpreter.Heap.Allocate(objectType)

	return interpreter.complete(instr, ref)
}

func (interpreter *Interpreter) interpretPointerAccess(instr ssa.Instruction, addr ssa.Value,
) []Interpreter {
	ref, ok := interpreter.resolveExpression(addr).(*symbolic.Ref)
	if !ok {
		return interpreter.stop(
			StatusUnsupported,
			"cannot resolve pointer",
		)
	}

	objectType := addr.Type().Underlying().(*types.Pointer).Elem()

	notNil := symbolic.NewBinaryOperation(
		ref,
		symbolic.NewNullRef(),
		symbolic.NE,
	)

	isNil := symbolic.NewBinaryOperation(
		ref,
		symbolic.NewNullRef(),
		symbolic.EQ,
	)

	var states []Interpreter

	if state, keep := interpreter.forkWithCondition(isNil); keep {
		if state.Status == StatusActive {
			state.Status = StatusError
			state.Reason = "nil pointer dereference"
		}

		states = append(states, state)
	}

	state, keep := interpreter.forkWithCondition(notNil)

	if !keep {
		return states
	}

	if state.Status != StatusActive {
		return append(states, state)
	}

	switch instr := instr.(type) {
	case *ssa.Store:
		value := state.resolveExpression(instr.Val)

		if value == nil {
			return append(states, state.stop(
				StatusUnsupported,
				"cannot resolve stored value",
			)...)
		}

		state.Heap.AssignField(ref, objectType, 0, value)
		state.advance()

	case *ssa.UnOp:
		count := len(state.Heap.Constraints())

		value := state.Heap.GetFieldValue(ref, objectType, 0)

		state.addMemoryConstraints(count)

		return append(states, state.complete(instr, value)...)
	}

	return append(states, state)
}

// 0-bit at the begining of input ref
func (interpreter *Interpreter) addMemoryConstraints(from int) {
	constraints := interpreter.Heap.Constraints()

	for _, constraint := range constraints[from:] {
		interpreter.PathCondition = symbolic.NewLogicalOperation(
			[]symbolic.SymbolicExpression{
				interpreter.PathCondition,
				constraint,
			},
			symbolic.AND,
		)
	}
}
