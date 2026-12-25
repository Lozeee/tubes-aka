package main

import (
	"fmt"
	"testing"
)

// Uji pengaruh k (data sintetis): go test -run TestPengaruhK -v
func TestPengaruhK(t *testing.T) {
	for _, k := range []int{10, 100, 1000, 10000, 100000, 1000000} {
		a := make([]Employee, 1000)
		for i := range a {
			a[i].Projects = (i * 7919) % (k + 1)
		}
		a[0].Projects = k
		key := func(e Employee) int { return e.Projects }
		fmt.Println(k, measure(func() { CountingSortIter(a, k, key) }), measure(func() { CountingSortRec(a, k, key) }))
	}
}
