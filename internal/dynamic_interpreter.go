package internal

import (
	"fmt"
	"go/token"

	"golang.org/x/tools/go/ssa"
)

func (interpreter *Interpreter) interpretDynamically(element ssa.Instruction) []Interpreter {
	interpreter.Steps++

	switch instr := element.(type) {

	case *ssa.BinOp:
		return interpreter.interpretBinaryOperation(instr)

	case *ssa.UnOp:
		if instr.Op == token.MUL {
			return interpreter.interpretPointerAccess(instr, instr.X)
		}
		return interpreter.interpretUnaryOperation(instr)

	case *ssa.If:
		return interpreter.interptretIf(instr)

	case *ssa.Jump:
		interpreter.jump(instr.Block().Succs[0])

		return []Interpreter{*interpreter}

	case *ssa.Phi:
		return interpreter.interpretPhi(instr)

	case *ssa.Return:
		return interpreter.interpretReturn(instr)

	case *ssa.Convert:
		return interpreter.interpretConvert(instr)

	case *ssa.ChangeType:
		return interpreter.interpretChangeType(instr)

	case *ssa.MakeInterface:
		return interpreter.interpretMakeInterface(instr)

	case *ssa.Panic:
		return interpreter.stop(StatusError, "explicit panic")

	case *ssa.Call:
		return interpreter.interpretCall(instr)

	case *ssa.Alloc:
		return interpreter.interpretAlloc(instr)

	case *ssa.Store:
		return interpreter.interpretPointerAccess(instr, instr.Addr)

	case *ssa.Field:
		return interpreter.interpretField(instr)

	case *ssa.FieldAddr:
		return interpreter.interpretPointerAccess(instr, instr.X)

	case *ssa.IndexAddr:
		return interpreter.interpretIndexAddr(instr)

	case *ssa.Index:
		return interpreter.interpretIndex(instr)

	default:
		return interpreter.stop(
			StatusUnsupported,
			fmt.Sprintf("unsupported instruction: %T", instr),
		)
	}
}
