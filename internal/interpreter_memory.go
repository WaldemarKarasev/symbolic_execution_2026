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
	if indexAddr, ok := addr.(*ssa.IndexAddr); ok {
		return interpreter.accessArray(instr, indexAddr)
	}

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
		return interpreter.stop(StatusUnsupported, "cannot resolve pointer")
	}

	objectType := addr.Type().Underlying().(*types.Pointer).Elem()

	notNil := symbolic.NewBinaryOperation(ref, symbolic.NewNullRef(), symbolic.NE)
	isNil := symbolic.NewBinaryOperation(ref, symbolic.NewNullRef(), symbolic.EQ)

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

	return append(states, state.accessMemory(instr, ref, objectType, fieldIndex, fieldAccess)...)
}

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
		return interpreter.stop(StatusUnsupported, "cannot resolve struct")
	}

	count := len(interpreter.Heap.Constraints())

	value := interpreter.Heap.GetFieldValue(ref, instr.X.Type(), instr.Field)
	interpreter.addMemoryConstraints(count)
	return interpreter.complete(instr, value)
}

func (interpreter *Interpreter) interpretIndexAddr(instr *ssa.IndexAddr) []Interpreter {
	return interpreter.checkIndex(instr, instr.X, instr.Index)
}

func (interpreter *Interpreter) interpretIndex(instr *ssa.Index) []Interpreter {
	return interpreter.checkIndex(instr, instr.X, instr.Index)
}

func (interpreter *Interpreter) checkIndex(instr, x, idx ssa.Value) []Interpreter {
	ref, ok := interpreter.resolveExpression(x).(*symbolic.Ref)
	index := interpreter.resolveExpression(idx)
	if !ok || index == nil || index.Type() != symbolic.IntType {
		return interpreter.stop(StatusUnsupported, "cannot resolve array or index")
	}

	count := len(interpreter.Heap.Constraints())
	length := interpreter.Heap.GetArrayLength(ref)
	valid := indexInBounds(index, length)
	var value symbolic.SymbolicExpression
	reason := "index out of range"
	if _, address := instr.(*ssa.IndexAddr); address {
		// Store and UnOp resolve the element from the original IndexAddr.
		reason = "invalid array access"
		if _, ok := x.Type().Underlying().(*types.Pointer); ok {
			notNil := symbolic.NewBinaryOperation(ref, symbolic.NewNullRef(), symbolic.NE)
			valid = symbolic.NewLogicalOperation([]symbolic.SymbolicExpression{notNil, valid}, symbolic.AND)
		}
	} else {
		value = interpreter.Heap.GetFromArray(ref, instr.Type(), index)
	}
	interpreter.addMemoryConstraints(count)
	return interpreter.completeChecked(instr, value, valid, StatusError, reason)
}

func (interpreter *Interpreter) copyAggregate(dst, src *symbolic.Ref, tpe types.Type) {
	if array, ok := tpe.Underlying().(*types.Array); ok {
		interpreter.Heap.CopyArray(dst, src, array.Elem())
		return
	}

	st := tpe.Underlying().(*types.Struct)
	for i := 0; i < st.NumFields(); i++ {
		field := st.Field(i).Type()
		value := interpreter.Heap.GetFieldValue(src, tpe, i)
		if _, nested := field.Underlying().(*types.Struct); nested {
			child := interpreter.Heap.GetFieldValue(dst, tpe, i)
			interpreter.copyAggregate(child.(*symbolic.Ref), value.(*symbolic.Ref), field)
		} else {
			interpreter.Heap.AssignField(dst, tpe, i, value)
		}
	}
}

func (interpreter *Interpreter) accessMemory(
	instr ssa.Instruction, ref *symbolic.Ref, objectType types.Type, fieldIndex int, fieldAccess bool,
) []Interpreter {
	count := len(interpreter.Heap.Constraints())
	_, isStruct := objectType.Underlying().(*types.Struct)
	_, isArray := objectType.Underlying().(*types.Array)
	whole := !fieldAccess && (isStruct || isArray)

	switch instr := instr.(type) {
	case *ssa.FieldAddr:
		elem := instr.Type().Underlying().(*types.Pointer).Elem()
		if _, ok := elem.Underlying().(*types.Struct); ok {
			value := interpreter.Heap.GetFieldValue(ref, objectType, instr.Field)
			interpreter.addMemoryConstraints(count)
			return interpreter.complete(instr, value)
		}
		interpreter.advance()

	case *ssa.Store:
		value := interpreter.resolveExpression(instr.Val)
		if value == nil {
			return interpreter.stop(StatusUnsupported, "cannot resolve stored value")
		}
		if whole {
			src, ok := value.(*symbolic.Ref)
			if !ok {
				if isArray {
					return interpreter.stop(StatusUnsupported, "cannot resolve stored array")
				}
				return interpreter.stop(StatusUnsupported, "cannot resolve stored struct")
			}
			interpreter.copyAggregate(ref, src, objectType)
		} else {
			interpreter.Heap.AssignField(ref, objectType, fieldIndex, value)
		}
		interpreter.advance()

	case *ssa.UnOp:
		var value symbolic.SymbolicExpression
		if whole {
			dst := interpreter.Heap.Allocate(objectType)
			interpreter.copyAggregate(dst, ref, objectType)
			value = dst
		} else {
			value = interpreter.Heap.GetFieldValue(ref, objectType, fieldIndex)
		}
		interpreter.addMemoryConstraints(count)
		return interpreter.complete(instr, value)
	}
	interpreter.addMemoryConstraints(count)
	return []Interpreter{*interpreter}
}

func indexInBounds(index, length symbolic.SymbolicExpression) symbolic.SymbolicExpression {
	return symbolic.NewLogicalOperation([]symbolic.SymbolicExpression{
		symbolic.NewBinaryOperation(index, symbolic.NewIntConstant(0), symbolic.GE),
		symbolic.NewBinaryOperation(index, length, symbolic.LT),
	}, symbolic.AND)
}

func (interpreter *Interpreter) accessArray(instr ssa.Instruction, addr *ssa.IndexAddr) []Interpreter {
	ref, ok := interpreter.resolveExpression(addr.X).(*symbolic.Ref)
	index := interpreter.resolveExpression(addr.Index)
	if !ok || index == nil {
		return interpreter.stop(StatusUnsupported, "cannot resolve array access")
	}

	elementType := addr.Type().Underlying().(*types.Pointer).Elem()

	switch instr := instr.(type) {

	case *ssa.Store:
		value := interpreter.resolveExpression(instr.Val)

		if value == nil {
			return interpreter.stop(StatusUnsupported, "cannot resolve array element")
		}

		interpreter.Heap.AssignToArray(ref, elementType, index, value)

		interpreter.advance()

		return []Interpreter{*interpreter}

	case *ssa.UnOp:
		count := len(interpreter.Heap.Constraints())

		value := interpreter.Heap.GetFromArray(ref, elementType, index)
		interpreter.addMemoryConstraints(count)
		return interpreter.complete(instr, value)
	}

	return interpreter.stop(StatusUnsupported, "unsupported array access")
}
