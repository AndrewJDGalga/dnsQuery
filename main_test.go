package main

import (
	"bytes"
	"testing"
)

func TestEncodeNameExampleCom(t *testing.T) {
	unknown := encodeName("www.example.com")
	correct := "\x03www\x07example\x03com\x00"

	if !bytes.Equal(unknown, []byte(correct)) {
		t.Errorf("Expected: %q\nGot: %q\n", correct, unknown)
	}
}
