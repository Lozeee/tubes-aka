package main

import (
	"slices"
	"testing"
)

func TestSorts(t *testing.T) {
	data, err := load("Employee_HR.csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []KeyFunc{func(e Employee) int { return e.Projects }, func(e Employee) int { return e.Years }} {
		want := slices.Clone(data)
		slices.SortStableFunc(want, func(a, b Employee) int { return key(a) - key(b) })
		k := maxKey(data, key)
		if !slices.Equal(want, CountingSortIter(data, k, key)) || !slices.Equal(want, CountingSortRec(data, k, key)) {
			t.Fatal("hasil urutan salah")
		}
	}
}
