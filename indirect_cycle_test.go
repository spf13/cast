package cast

import (
	"testing"
	"time"
)

func TestIndirectCyclesReturnError(t *testing.T) {
	tests := []struct {
		name  string
		input func() any
	}{
		{
			name: "pointer and interface self-cycle",
			input: func() any {
				var input any
				input = &input
				return input
			},
		},
		{
			name: "pointer and interface multi-node cycle",
			input: func() any {
				var a, b any
				a = &b
				b = &a
				return a
			},
		},
		{
			name: "pointer-only self-cycle",
			input: func() any {
				type pointer *pointer
				var input pointer
				input = pointer(&input)
				return input
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := test.input()
			done := make(chan error, 1)
			go func() {
				_, err := ToIntE(input)
				done <- err
			}()

			select {
			case err := <-done:
				if err == nil {
					t.Fatal("ToIntE returned a nil error for a cyclic input")
				}
			case <-time.After(500 * time.Millisecond):
				t.Fatal("ToIntE did not return for a cyclic input")
			}
		})
	}
}
