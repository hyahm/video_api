package pkg

import "testing"

func TestKey(t *testing.T) {
	t.Log(Rand16())

	t.Log(Rand16Hex())
}
