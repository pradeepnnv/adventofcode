package day1

import "testing"

func TestCommonIdProductPart1(t *testing.T) {
	input := "../inputs/day1_test.txt"
	want := 186276
	got := CommonIdProductPart1(input)
	if got != want {
		t.Errorf("want %d, got %d", want, got)
	}
}
