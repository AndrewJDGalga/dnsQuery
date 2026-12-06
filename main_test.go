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
			testName:    "long label",
			testInput:   "localhost-as-in-my-local-network-and-not-yours-too-bad-so-sad-anyway-do-you-want-to-talk-about-it.com",
			testExpects: "",
			testErrors:  true,
		},
		{
			testName:    "long name",
			testInput:   "longlonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglonglong.com",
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
