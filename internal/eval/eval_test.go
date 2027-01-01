package eval

import "testing"

func TestEvalGates(t *testing.T) {
	if Run() != 0 {
		t.Fatal("eval gates failed")
	}
}
