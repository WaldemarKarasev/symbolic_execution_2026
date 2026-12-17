package internal

import (
	"os"
	"testing"

	"symbolic-execution-course/internal/symbolic"
)

func TestInterpretPrimitiveOperations(t *testing.T) {
	tests := []struct{ name, source, want string }{
		{"addition", "func foo(x int) int { return x + 5 }", "(arg0 + 5)"},
		{"comparison", "func foo(x int) bool { return x > 10 }", "(arg0 > 10)"},
		{"arithmetic negation", "func foo(x int) int { return -x }", "(0 - arg0)"},
		{"logical negation", "func foo(x bool) bool { return !x }", "!arg0"},
		{"bitwise complement", "func foo(x int) int { return ^x }", "(-1 - arg0)"},
		{"boolean equality", "func foo(x, y bool) bool { return x == y }", "((arg0 => arg1) && (arg1 => arg0))"},
		{"nested operations", `func foo(x int) bool {
			y := -x
			z := y + 5
			return z > 10
		}`, "(((0 - arg0) + 5) > 10)"},
		{"function call", `
			func add(x, y int) int { return x + y }
			func foo(x int) int { return add(x, 5) * 2 }
		`, "((arg0 + 5) * 2)"},
		{"recursive call", `
			func recursive(x, n int) int {
				if n == 0 { return x }
				return recursive(x + 1, n - 1)
			}
			func foo(x int) int { return recursive(x, 2) }
		`, "((arg0 + 1) + 1)"},
		{"mutual recursion", `
			func first(x, n int) int {
				if n == 0 { return x }
				return second(x + 1, n - 1)
			}
			func second(x, n int) int {
				if n == 0 { return x }
				return first(x * 2, n - 1)
			}
			func foo(x int) int { return first(x, 2) }
		`, "((arg0 + 1) * 2)"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := returnedStates(t, "package main\n"+tc.source, "foo", 1)[0]
			got := state.currentFrame().ReturnValue.String()
			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func returnedStates(t *testing.T, source, name string, want int) []Interpreter {
	t.Helper()
	states := Analyse(source, name)
	for _, state := range states {
		if state.Status != StatusReturned || state.currentFrame().ReturnValue == nil {
			t.Fatalf("%s: expected a return value, got %s (%s)", name, state.Status, state.Reason)
		}
	}
	if len(states) != want {
		t.Fatalf("%s: got %d states, want %d", name, len(states), want)
	}
	return states
}

func modelCase(t *testing.T, state Interpreter) testCase {
	t.Helper()
	tc, err := collectTestCase(state)
	if err != nil {
		t.Fatal(err)
	}
	return tc
}

func checkIntResult(t *testing.T, tc testCase, want int64) {
	t.Helper()
	if got := tc.result.(*symbolic.IntConstant).SignedValue(); got != want {
		t.Errorf("args %v: got %d, want %d", tc.args, got, want)
	}
}

func checkExample(t *testing.T, name string, paths int, want func([]int64) int64) {
	t.Helper()
	source, err := os.ReadFile("../homework6/examples/test_functions.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range returnedStates(t, string(source), name, paths) {
		tc := modelCase(t, state)
		args := make([]int64, len(tc.args))
		for i, arg := range tc.args {
			args[i] = arg.(*symbolic.IntConstant).SignedValue()
		}
		checkIntResult(t, tc, want(args))
	}
}

func TestPointerOperations(t *testing.T) {
	t.Run("testPointers", func(t *testing.T) {
		checkExample(t, "testPointers", 2, func(args []int64) int64 {
			x := args[0]
			if x > 0 {
				return 4 * x
			}
			return 2 * (x - 1)
		})
	})
	t.Run("testPointerParameters", func(t *testing.T) {
		checkExample(t, "testPointerParameters", 2, func(args []int64) int64 {
			x, y := args[0], args[1]
			if y > 0 {
				return x + y
			}
			return x - 1
		})
	})
}

func TestStructOperations(t *testing.T) {
	checkExample(t, "testStructOperations", 3, func(args []int64) int64 {
		width, height := args[2]-args[0], args[1]-args[3]
		if width < 0 || height < 0 {
			return -1
		}
		return width * height
	})
}

func TestArrayOperations(t *testing.T) {
	checkExample(t, "testArrayOperations", 1, func(args []int64) int64 {
		return 9*args[0] + 6
	})
}

func TestStructCopy(t *testing.T) {
	source := `package main
	type Point struct { X int }
	type Rectangle struct { TopLeft Point }
	func foo() int {
		a := Rectangle{TopLeft: Point{X: 10}}
		b := a
		b.TopLeft.X = 20
		return a.TopLeft.X + b.TopLeft.X
	}`
	state := returnedStates(t, source, "foo", 1)[0]
	checkIntResult(t, modelCase(t, state), 30)
}

func TestArrayCopy(t *testing.T) {
	source := `package main
	func foo() int {
		a := [2]int{1, 2}
		b := a
		b[0] = 42
		return a[0] + b[0]
	}`
	state := returnedStates(t, source, "foo", 1)[0]
	checkIntResult(t, modelCase(t, state), 43)
}

func TestNilPointer(t *testing.T) {
	states := Analyse("package main\nfunc foo(ptr *int) int { return *ptr }", "foo")
	counts := make(map[ExecutionStatus]int)
	for _, state := range states {
		counts[state.Status]++
	}
	if len(states) != 2 || counts[StatusReturned] != 1 || counts[StatusError] != 1 {
		t.Fatalf("expected one return and one panic, got %v", counts)
	}
}

func TestArrayBounds(t *testing.T) {
	source := `package main
	func foo(i int) int {
		arr := [3]int{10, 20, 30}
		return arr[i]
	}`
	var returned, panics int
	for _, state := range Analyse(source, "foo") {
		tc := modelCase(t, state)
		i := tc.args[0].(*symbolic.IntConstant).SignedValue()
		if tc.panics != (i < 0 || i >= 3) {
			t.Fatalf("index %d: unexpected panic status %v", i, tc.panics)
		}
		if tc.panics {
			panics++
		} else {
			returned++
			checkIntResult(t, tc, (i+1)*10)
		}
	}
	if returned != 1 || panics != 1 {
		t.Fatalf("returned = %d, panics = %d", returned, panics)
	}
}
