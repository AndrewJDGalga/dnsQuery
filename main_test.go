package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestEncodeName(t *testing.T) {
	battery := []struct {
		testName    string
		testInput   string
		testExpects string
		testErrors  bool
	}{
		{
			testName:    "base URL",
			testInput:   "www.example.com",
			testExpects: "\x03www\x07example\x03com\x00",
			testErrors:  false,
		},
		{
			testName:    "single word",
			testInput:   "localhost",
			testExpects: "\x09localhost\x00",
			testErrors:  false,
		},
		{
			testName:    "root only",
			testInput:   ".",
			testExpects: "\x00",
			testErrors:  false,
		},
		{
			testName:    "root on end",
			testInput:   "localhost.",
			testExpects: "\x09localhost\x00",
			testErrors:  false,
		},
		{
			testName:    "longest label",
			testInput:   strings.Repeat("a", 63) + ".com",
			testExpects: "\x3f" + strings.Repeat("a", 63) + "\x03com\x00",
			testErrors:  false,
		},
		{
			testName:    "longest name",
			testInput:   strings.Repeat("a.", 127),
			testExpects: strings.Repeat("\x01a", 127) + "\x00",
			testErrors:  false,
		},
		{
			testName:    "tiny labels",
			testInput:   "a.b.c",
			testExpects: "\x01a\x01b\x01c\x00",
			testErrors:  false,
		},
		{
			testName:    "empty string",
			testInput:   "",
			testExpects: "",
			testErrors:  true,
		},
		{
			testName:    "inner root",
			testInput:   "localhost..com",
			testExpects: "",
			testErrors:  true,
		},
		{
			testName:    "overlong label",
			testInput:   strings.Repeat("a", 64),
			testExpects: "",
			testErrors:  true,
		},
		{
			testName:    "overlong name",
			testInput:   strings.Repeat("a.", 128),
			testExpects: "",
			testErrors:  true,
		},
	}

	for _, single := range battery {
		t.Run(
			single.testName,
			func(t *testing.T) {
				res, err := encodeName(single.testInput)

				if single.testErrors {
					if err == nil {
						t.Errorf("%q failed to produce error!", single.testInput)
					}
					return
				}

				if err != nil {
					t.Errorf("%q created unexpected error %s", single.testInput, err)
				}

				if !bytes.Equal(res, []byte(single.testExpects)) {
					t.Errorf("Expected: %q\nGot: %q\n", single.testExpects, res)
				}
			})
	}
}

func TestGenerateID_NoErr(t *testing.T) {
	_, err := generateID()
	if err != nil {
		t.Errorf("generateID: failed to generate an ID due to %v", err)
	}
}

func TestGenerateID_Unique(t *testing.T) {
	genPool := make(map[uint16]bool)
	for range 100 {
		id, err := generateID()
		if err != nil {
			t.Errorf("generateID: unexpected error %v", err)
		}
		genPool[id] = true
	}
	if len(genPool) < 95 {
		t.Errorf("generateID: subpar uniqueness > %d (less than 95)", len(genPool))
	}
}
