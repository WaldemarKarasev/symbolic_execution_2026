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

func (interpreter *Interpreter) interpretPointerAccess(instr ssa.Instruction, addr ssa.Value) []Interpreter {
	fieldIndex := 0
	fieldAccess := false

	if field, ok := addr.(*ssa.FieldAddr); ok {
		elem := field.Type().Underlying().(*types.Pointer).Elem()

		if _, nested := elem.Underlying().(*types.Struct); !nested {
			addr = field.X
			fieldIndex = field.Field
			fieldAccess = true
		}
	}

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

	result := state.accessMemory(
		instr,
		ref,
		objectType,
		fieldIndex,
		fieldAccess,
	)

	return append(states, result...)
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

func (interpreter *Interpreter) interpretField(instr *ssa.Field) []Interpreter {
	ref, ok := interpreter.resolveExpression(instr.X).(*symbolic.Ref)

	if !ok {
		return interpreter.stop(
			StatusUnsupported,
			"cannot resolve struct",
		)
	}

	count := len(interpreter.Heap.Constraints())

	value := interpreter.Heap.GetFieldValue(
		ref,
		instr.X.Type(),
		instr.Field,
	)

	interpreter.addMemoryConstraints(count)

	return interpreter.complete(instr, value)
}

func (interpreter *Interpreter) copyStruct(dst, src *symbolic.Ref, tpe types.Type) {
	st := tpe.Underlying().(*types.Struct)

	for i := 0; i < st.NumFields(); i++ {
		fieldType := st.Field(i).Type()

		value := interpreter.Heap.GetFieldValue(src, tpe, i)

		if _, ok := fieldType.Underlying().(*types.Struct); ok {
			nested := interpreter.Heap.GetFieldValue(dst, tpe, i)

			interpreter.copyStruct(
				nested.(*symbolic.Ref),
				value.(*symbolic.Ref),
				fieldType,
			)

			continue
		}

		interpreter.Heap.AssignField(dst, tpe, i, value)
	}
}

func (interpreter *Interpreter) accessMemory(
	instr ssa.Instruction,
	ref *symbolic.Ref,
	objectType types.Type,
	fieldIndex int,
	fieldAccess bool,
) []Interpreter {
	count := len(interpreter.Heap.Constraints())

	_, isStruct := objectType.Underlying().(*types.Struct)
	wholeStruct := isStruct && !fieldAccess

	switch instr := instr.(type) {

	case *ssa.FieldAddr:
		elem := instr.Type().Underlying().(*types.Pointer).Elem()

		if _, ok := elem.Underlying().(*types.Struct); ok {
			value := interpreter.Heap.GetFieldValue(
				ref, objectType, instr.Field,
			)

			interpreter.addMemoryConstraints(count)

			return interpreter.complete(instr, value)
		}

		interpreter.advance()

	case *ssa.Store:
		value := interpreter.resolveExpression(instr.Val)

		if value == nil {
			return interpreter.stop(
				StatusUnsupported,
				"cannot resolve stored value",
			)
		}

		if wholeStruct {
			src, ok := value.(*symbolic.Ref)
			if !ok {
				return interpreter.stop(
					StatusUnsupported,
					"cannot resolve stored struct",
				)
			}

			interpreter.copyStruct(ref, src, objectType)
		} else {
			interpreter.Heap.AssignField(
				ref, objectType, fieldIndex, value,
			)
		}

		interpreter.advance()

	case *ssa.UnOp:
		var value symbolic.SymbolicExpression

		if wholeStruct {
			dst := interpreter.Heap.Allocate(objectType)

			interpreter.copyStruct(dst, ref, objectType)

			value = dst
		} else {
			value = interpreter.Heap.GetFieldValue(
				ref, objectType, fieldIndex,
			)
		}

		interpreter.addMemoryConstraints(count)

		return interpreter.complete(instr, value)
	}

	interpreter.addMemoryConstraints(count)

	return []Interpreter{*interpreter}
}
