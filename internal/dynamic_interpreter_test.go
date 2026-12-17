package internal

import "testing"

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
