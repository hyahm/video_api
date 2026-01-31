package auth

import "testing"

func TestIv(t *testing.T) {

	_, _, err := MakeIv()
	if err != nil {
		t.Fatal(err)
	}
}
