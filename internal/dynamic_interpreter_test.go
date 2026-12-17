package internal

import (
	"os"
	"symbolic-execution-course/internal/symbolic"
	"testing"
)

func TestInterpretPrimitiveOperations(t *testing.T) {

	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name: "addition",
			source: `
			package main
			func foo(x int) int {
				return x + 5
			}`,
			want: "(arg0 + 5)",
		},
		{
			name: "comparison",
			source: `
			package main
			func foo(x int) bool {
				return x > 10
			}`,
			want: "(arg0 > 10)",
		},
		{
			name: "arithmetic negation",
			source: `
			package main
			func foo(x int) int {
				return -x
			}`,
			want: "(0 - arg0)",
		},
		{
			name: "logical negation",
			source: `
			package main
			func foo(x bool) bool {
				return !x
			}`,
			want: "!arg0",
		},
		{
			name: "bitwise complement",
			source: `
			package main
			func foo(x int) int {
				return ^x
			}`,
			want: "(-1 - arg0)",
		},
		{
			name: "boolean equality",
			source: `
			package main
			func foo(x, y bool) bool {
				return x == y
			}`,
			want: "((arg0 => arg1) && (arg1 => arg0))",
		},
		{
			name: "nested operations",
			source: `
			package main
			func foo(x int) bool {
				y := -x
				z := y + 5
				return z > 10
			}`,
			want: "(((0 - arg0) + 5) > 10)",
		},
		{
			name: "function call",
			source: `
			package main

			func add(x, y int) int {
				return x + y
			}

			func foo(x int) int {
				return add(x, 5) * 2
			}`,
			want: "((arg0 + 5) * 2)",
		},
		{
			name: "recursive call",
			source: `
			package main

			func recursive(x, n int) int {
				if n == 0 {
					return x
				}
				return recursive(x + 1, n - 1)
			}

			func foo(x int) int {
				return recursive(x, 2)
			}`,
			want: "((arg0 + 1) + 1)",
		},
		{
			name: "mutual recursion",
			source: `
			package main

			func first(x, n int) int {
				if n == 0 {
					return x
				}
				return second(x + 1, n - 1)
			}

			func second(x, n int) int {
				if n == 0 {
					return x
				}
				return first(x * 2, n - 1)
			}

			func foo(x int) int {
				return first(x, 2)
			}`,
			want: "((arg0 + 1) * 2)",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			results := Analyse(tc.source, "foo")

			if len(results) != 1 {
				t.Fatalf(
					"expected one state, got %d",
					len(results),
				)
			}

			state := results[0]

			if state.Status != StatusReturned {
				t.Fatalf(
					"unexpected status: %s, reason: %s",
					state.Status,
					state.Reason,
				)
			}

			frame := state.CallStack[len(state.CallStack)-1]

			if frame.ReturnValue == nil {
				t.Fatal("return value is nil")
			}

			got := frame.ReturnValue.String()

			if got != tc.want {
				t.Errorf(
					"return value = %s, want %s",
					got,
					tc.want,
				)
			}
		})
	}
}

func TestPointerOperations(t *testing.T) {
	source, err := os.ReadFile("../homework6/examples/test_functions.go")
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{
		"testPointers",
		"testPointerParameters",
	} {
		t.Run(name, func(t *testing.T) {
			states := Analyse(string(source), name)

			if len(states) != 2 {
				t.Fatalf("expected 2 states, got %d", len(states))
			}

			for _, state := range states {
				if state.Status != StatusReturned {
					t.Fatalf("%s: %s", state.Status, state.Reason)
				}

				tc, err := collectTestCase(state)
				if err != nil {
					t.Fatal(err)
				}

				x := tc.args[0].(*symbolic.IntConstant).SignedValue()
				got := tc.result.(*symbolic.IntConstant).SignedValue()

				var want int64

				switch name {
				case "testPointers":
					want = 2 * (x - 1)
					if x > 0 {
						want = 4 * x
					}

				case "testPointerParameters":
					y := tc.args[1].(*symbolic.IntConstant).SignedValue()

					want = x - 1
					if y > 0 {
						want = x + y
					}
				}

				if got != want {
					t.Errorf("got %d, want %d", got, want)
				}
			}
		})
	}
}

func TestNilPointer(t *testing.T) {
	source := `
    package main

    func foo(ptr *int) int {
        return *ptr
    }`

	var returned, panics int

	for _, state := range Analyse(source, "foo") {
		switch state.Status {
		case StatusReturned:
			returned++
		case StatusError:
			panics++
		default:
			t.Fatalf("%s: %s", state.Status, state.Reason)
		}
	}

	if returned != 1 || panics != 1 {
		t.Fatalf("returned = %d, panics = %d", returned, panics)
	}
}

func TestStructOperations(t *testing.T) {
	source, err := os.ReadFile("../homework6/examples/test_functions.go")
	if err != nil {
		t.Fatal(err)
	}

	states := Analyse(string(source), "testStructOperations")

	if len(states) != 3 {
		t.Fatalf("expected 3 states, got %d", len(states))
	}

	for _, state := range states {
		if state.Status != StatusReturned {
			t.Fatalf("%s: %s", state.Status, state.Reason)
		}

		tc, err := collectTestCase(state)
		if err != nil {
			t.Fatal(err)
		}

		x1 := tc.args[0].(*symbolic.IntConstant).SignedValue()
		y1 := tc.args[1].(*symbolic.IntConstant).SignedValue()
		x2 := tc.args[2].(*symbolic.IntConstant).SignedValue()
		y2 := tc.args[3].(*symbolic.IntConstant).SignedValue()

		width := x2 - x1
		height := y1 - y2

		want := width * height

		if width < 0 || height < 0 {
			want = -1
		}

		got := tc.result.(*symbolic.IntConstant).SignedValue()

		if got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	}
}

func TestStructCopy(t *testing.T) {
	source := `
    package main

    type Point struct {
        X int
    }

    type Rectangle struct {
        TopLeft Point
    }

    func foo() int {
        a := Rectangle{TopLeft: Point{X: 10}}
        b := a

        b.TopLeft.X = 20

        return a.TopLeft.X + b.TopLeft.X
    }`

	states := Analyse(source, "foo")

	if len(states) != 1 || states[0].Status != StatusReturned {
		t.Fatal("expected one returned state")
	}

	tc, err := collectTestCase(states[0])
	if err != nil {
		t.Fatal(err)
	}

	got := tc.result.(*symbolic.IntConstant).SignedValue()

	if got != 30 {
		t.Fatalf("got %d, want 30", got)
	}
}

func TestArrayOperations(t *testing.T) {
	source, err := os.ReadFile("../homework6/examples/test_functions.go")
	if err != nil {
		t.Fatal(err)
	}

	states := Analyse(string(source), "testArrayOperations")

	if len(states) != 1 || states[0].Status != StatusReturned {
		t.Fatal("expected one returned state")
	}

	tc, err := collectTestCase(states[0])
	if err != nil {
		t.Fatal(err)
	}

	n := tc.args[0].(*symbolic.IntConstant).SignedValue()
	got := tc.result.(*symbolic.IntConstant).SignedValue()

	want := 9*n + 6

	if got != want {
		t.Fatalf("n = %d, got %d, want %d", n, got, want)
	}
}

func TestArrayBounds(t *testing.T) {
	source := `
    package main

    func foo(i int) int {
        arr := [3]int{10, 20, 30}
        return arr[i]
    }`

	var returned, panics int

	for _, state := range Analyse(source, "foo") {
		tc, err := collectTestCase(state)
		if err != nil {
			t.Fatal(err)
		}

		i := tc.args[0].(*symbolic.IntConstant).SignedValue()

		if tc.panics {
			panics++

			if i >= 0 && i < 3 {
				t.Fatalf("unexpected panic for i = %d", i)
			}

			continue
		}

		returned++

		if i < 0 || i >= 3 {
			t.Fatalf("invalid index: %d", i)
		}

		got := tc.result.(*symbolic.IntConstant).SignedValue()
		want := (i + 1) * 10

		if got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	}

	if returned != 1 || panics != 1 {
		t.Fatalf("returned = %d, panics = %d", returned, panics)
	}
}
