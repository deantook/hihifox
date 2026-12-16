package main

import "testing"

func TestSum(t *testing.T) {
	got, err := Sum([]string{"1", "2", "40"})
	if err != nil {
		t.Fatal(err)
	}
	if got != 43 {
		t.Fatalf("Sum = %d, want 43", got)
	}
}

func TestSumEmpty(t *testing.T) {
	got, err := Sum(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("Sum = %d, want 0", got)
	}
}

func TestSumRejectsText(t *testing.T) {
	if _, err := Sum([]string{"1", "x"}); err == nil {
		t.Fatal("expected error")
	}
}
