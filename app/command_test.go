package main_test

import(
	"github.com/codecrafters-io/redis-starter-go/app"
	"testing"
)

func TestDispatch(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		v    main.Value
		st   *main.Store
		want []byte
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := main.Dispatch(tt.v, tt.st)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("Dispatch() = %v, want %v", got, tt.want)
			}
		})
	}
}

