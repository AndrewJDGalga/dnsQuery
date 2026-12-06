package main

import (
	"bytes"
	"testing"
)

func TestEncodeName(t *testing.T) {
	battery := []struct {
		testName    string
		testInput   string
		testExpects string
	}{
		{
			testName:    "base URL",
			testInput:   "www.example.com",
			testExpects: "\x03www\x07example\x03com\x00",
		},
	}

	for _, single := range battery {
		t.Run(
			single.testName,
			func(t *testing.T) {
				res := encodeName(single.testInput)
				if !bytes.Equal(res, []byte(single.testExpects)) {
					t.Errorf("Expected: %q\nGot: %q\n", single.testExpects, res)
				}
			})
	}
}

/*
func TestEncodeNameExampleCom(t *testing.T) {
	unknown := encodeName("www.example.com")
	correct := "\x03www\x07example\x03com\x00"

	if !bytes.Equal(unknown, []byte(correct)) {
		t.Errorf("Expected: %q\nGot: %q\n", correct, unknown)
	}
}
*/
