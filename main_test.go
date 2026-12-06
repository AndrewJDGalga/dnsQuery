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
		{
			testName:    "single word",
			testInput:   "localhost",
			testExpects: "\x09localhost\x00",
		},
		{
			testName:    "root only",
			testInput:   ".",
			testExpects: "\x00",
		},
		/*
			{
				testName:    "empty string",
				testInput:   "",
				testExpects: "\x00",
			},*/
	}

	for _, single := range battery {
		t.Run(
			single.testName,
			func(t *testing.T) {
				res, err := encodeName(single.testInput)
				if err != nil {
					t.Errorf("Unexpected error: %s", err)
				}
				if !bytes.Equal(res, []byte(single.testExpects)) {
					t.Errorf("Expected: %q\nGot: %q\n", single.testExpects, res)
				}
			})
	}
}
