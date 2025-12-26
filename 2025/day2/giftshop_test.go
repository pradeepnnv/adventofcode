package day2

import "testing"

var input string = "11-22,95-115,998-1012,1188511880-1188511890,222220-222224,1698522-1698528,446443-446449,38593856-38593862,565653-565659,824824821-824824827,2121212118-2121212124"
var input2 string = "841-842"

func TestFindInvalidIDSumPart1(t *testing.T) {
	want := 1227775554.0
	got := FindSumOfInvalidIds(input, false)
	if got != want {
		t.Errorf("got %.0f, want %.0f", got, want)
	}
}

func TestFindInvalidIDSumPart2(t *testing.T) {
	want := 4174379265.0
	got := FindSumOfInvalidIds(input, true)
	if got != want {
		t.Errorf("got %.0f, want %.0f", got, want)
	}
}
