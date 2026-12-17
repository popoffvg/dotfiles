package main

import (
	"reflect"
	"testing"
)

func TestLineDiffKeepsCommonLinesAndMarksTheRest(t *testing.T) {
	before := "type T struct {\n    A int\n    B int\n}"
	after := "type T struct {\n    A int\n    C string\n}"

	lines := lineDiff(before, after)

	want := []diffLine{
		{Op: diffKeep, Text: "type T struct {"},
		{Op: diffKeep, Text: "    A int"},
		{Op: diffDelete, Text: "    B int"},
		{Op: diffAdd, Text: "    C string"},
		{Op: diffKeep, Text: "}"},
	}
	if !reflect.DeepEqual(lines, want) {
		t.Errorf("lineDiff = %v, want %v", lines, want)
	}
}
