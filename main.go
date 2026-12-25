// Tugas Besar AKA: Counting Sort Iteratif vs Rekursif pada data karyawan.
package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Employee struct {
	ID, Projects, Years int
	Dept                string
}

type KeyFunc func(Employee) int

// ---------- Iteratif: O(n + k) ----------
func CountingSortIter(a []Employee, k int, key KeyFunc) []Employee {
	count := make([]int, k+1)
	for _, e := range a {
		count[key(e)]++
	}
	for i := 1; i <= k; i++ {
		count[i] += count[i-1]
	}
	out := make([]Employee, len(a))
	for i := len(a) - 1; i >= 0; i-- { // mundur agar stabil
		v := key(a[i])
		count[v]--
		out[count[v]] = a[i]
	}
	return out
}

// ---------- Rekursif: O(n + k) ----------
func countRec(a []Employee, i int, count []int, key KeyFunc) {
	if i == len(a) {
		return
	}
	count[key(a[i])]++
	countRec(a, i+1, count, key)
}

func prefixRec(count []int, i int) {
	if i == len(count) {
		return
	}
	count[i] += count[i-1]
	prefixRec(count, i+1)
}

func placeRec(a, out []Employee, i int, count []int, key KeyFunc) {
	if i < 0 {
		return
	}
	v := key(a[i])
	count[v]--
	out[count[v]] = a[i]
	placeRec(a, out, i-1, count, key)
}

func CountingSortRec(a []Employee, k int, key KeyFunc) []Employee {
	count := make([]int, k+1)
	countRec(a, 0, count, key)
	prefixRec(count, 1)
	out := make([]Employee, len(a))
	placeRec(a, out, len(a)-1, count, key)
	return out
}

// ---------- Data ----------
func load(path string) ([]Employee, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.TrimPrefix(h, "\ufeff")] = i
	}
	var data []Employee
	for n, r := range rows[1:] {
		id, e1 := strconv.Atoi(r[col["EmpId"]])
		p, e2 := strconv.Atoi(r[col["number_of_projects"]])
		y, e3 := strconv.Atoi(r[col["time_spent_company"]])
		if e1 != nil || e2 != nil || e3 != nil || p < 0 || y < 0 {
			return nil, fmt.Errorf("baris %d tidak valid", n+2)
		}
		data = append(data, Employee{id, p, y, r[col["Department"]]})
	}
	return data, nil
}

func maxKey(a []Employee, key KeyFunc) (m int) {
	for _, e := range a {
		m = max(m, key(e))
	}
	return
}

// Rata-rata waktu (mikrodetik); diulang sampai total >= 200 ms agar stabil.
func measure(f func()) float64 {
	f() // pemanasan
	start, runs := time.Now(), 0
	for time.Since(start) < 200*time.Millisecond {
		f()
		runs++
	}
	return float64(time.Since(start).Nanoseconds()) / float64(runs) / 1000
}

// ---------- Tampilan ----------
var in = bufio.NewScanner(os.Stdin)

func ask(prompt string) string {
	fmt.Print(prompt)
	if !in.Scan() {
		os.Exit(0)
	}
	return strings.TrimSpace(in.Text())
}

func parseSizes(s string, limit int) []int {
	if s == "" {
		s = "1,10,20,50,100,200,500,1000,5000,10000,14999"
	}
	var res []int
	for _, p := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 1 || n > limit {
			fmt.Printf("Diabaikan: %q (harus 1..%d)\n", p, limit)
			continue
		}
		res = append(res, n)
	}
	return res
}

func compare(data []Employee, key KeyFunc, sizes []int) {
	if len(sizes) == 0 {
		return
	}
	it, rc := make([]float64, len(sizes)), make([]float64, len(sizes))
	top := 0.0
	fmt.Printf("\n%8s %4s %14s %14s %9s\n", "n", "k", "Iteratif(us)", "Rekursif(us)", "Rek/Iter")
	for i, n := range sizes {
		a := data[:n]
		k := maxKey(a, key)
		it[i] = measure(func() { CountingSortIter(a, k, key) })
		rc[i] = measure(func() { CountingSortRec(a, k, key) })
		top = max(top, it[i], rc[i])
		fmt.Printf("%8d %4d %14.3f %14.3f %8.2fx\n", n, k, it[i], rc[i], rc[i]/it[i])
	}
	saveChart(sizes, it, rc)
}

func show(sorted []Employee, key KeyFunc) {
	fmt.Printf("\n%-10s %-12s %8s %6s\n", "EmpId", "Department", "Projects", "Years")
	for i, e := range sorted {
		if i < 5 || i >= len(sorted)-5 {
			fmt.Printf("%-10d %-12s %8d %6d\n", e.ID, e.Dept, e.Projects, e.Years)
		} else if i == 5 {
			fmt.Println("...")
		}
	}
	freq := make([]int, maxKey(sorted, key)+1)
	for _, e := range sorted {
		freq[key(e)]++
	}
	fmt.Println("\nDistribusi karyawan per nilai atribut:")
	for v, c := range freq {
		if c > 0 {
			fmt.Printf("%3d : %6d (%.1f%%)\n", v, c, 100*float64(c)/float64(len(sorted)))
		}
	}
}

func main() {
	data, err := load("Employee_HR.csv")
	if err != nil || len(data) == 0 {
		fmt.Println("Gagal membaca Employee_HR.csv:", err)
		return
	}
	name := "number_of_projects"
	var key KeyFunc = func(e Employee) int { return e.Projects }
	for {
		fmt.Printf("\n=== COUNTING SORT - HR ANALYTICS (%d data, atribut: %s) ===\n", len(data), name)
		fmt.Println("1. Pilih atribut\n2. Urutkan (iteratif)\n3. Urutkan (rekursif)\n4. Tabel & grafik perbandingan\n0. Keluar")
		switch c := ask("Pilihan: "); c {
		case "1":
			if ask("1=number_of_projects, 2=time_spent_company: ") == "2" {
				name, key = "time_spent_company", func(e Employee) int { return e.Years }
			} else {
				name, key = "number_of_projects", func(e Employee) int { return e.Projects }
			}
		case "2", "3":
			s := parseSizes(ask(fmt.Sprintf("Input size (1..%d): ", len(data))), len(data))
			if len(s) == 0 {
				continue
			}
			a := data[:s[0]]
			sortFn := CountingSortIter
			if c == "3" {
				sortFn = CountingSortRec
			}
			k := maxKey(a, key)
			show(sortFn(a, k, key), key)
			fmt.Printf("Running time: %.3f us\n", measure(func() { sortFn(a, k, key) }))
		case "4":
			compare(data, key, parseSizes(ask("Daftar input size, pisah koma (Enter = default): "), len(data)))
		case "0":
			return
		default:
			fmt.Println("Pilihan tidak dikenal.")
		}
	}
}
