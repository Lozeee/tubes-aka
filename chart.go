package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// saveChart menggambar grafik garis running time ke grafik.svg lalu membukanya.
func saveChart(sizes []int, it, rc []float64) {
	const w, h, left, top, pw, ph = 900, 520, 90.0, 60.0, 760.0, 380.0
	maxN, maxT := float64(slices.Max(sizes)), max(slices.Max(it), slices.Max(rc))
	x := func(n float64) float64 { return left + n/maxN*pw }
	y := func(t float64) float64 { return top + ph - t/maxT*ph }

	var b strings.Builder
	p := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	p(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" font-family="sans-serif" font-size="13">`, w, h)
	p(`<rect width="100%%" height="100%%" fill="white"/>`)
	p(`<text x="%v" y="30" font-size="18">Running Time Counting Sort</text>`, left)
	for i := 0; i <= 5; i++ {
		f := float64(i) / 5
		p(`<line x1="%v" x2="%v" y1="%v" y2="%v" stroke="#ddd"/>`, left, left+pw, y(maxT*f), y(maxT*f))
		p(`<text x="%v" y="%v" text-anchor="end">%.1f</text>`, left-8, y(maxT*f)+4, maxT*f)
		p(`<text x="%v" y="%v" text-anchor="middle">%.0f</text>`, x(maxN*f), top+ph+22, maxN*f)
	}
	p(`<text x="%v" y="%v" text-anchor="middle">Ukuran input (n)</text>`, left+pw/2, top+ph+55)
	p(`<text transform="translate(22 %v) rotate(-90)" text-anchor="middle">Waktu (mikrodetik)</text>`, top+ph/2)

	// Titik diurutkan menurut n agar garis tidak bolak-balik.
	order := make([]int, len(sizes))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, c int) int { return sizes[a] - sizes[c] })

	for s, series := range [][]float64{it, rc} {
		name, color := []string{"Iteratif", "Rekursif"}[s], []string{"#1f77b4", "#d62728"}[s]
		var pts []string
		for _, i := range order {
			px, py := x(float64(sizes[i])), y(series[i])
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", px, py))
			p(`<circle cx="%.1f" cy="%.1f" r="4" fill="%s"><title>%s n=%d: %.3f us</title></circle>`, px, py, color, name, sizes[i], series[i])
		}
		p(`<polyline fill="none" stroke="%s" stroke-width="2" points="%s"/>`, color, strings.Join(pts, " "))
		p(`<text x="%v" y="%d" fill="%s">● %s</text>`, left+20, 80+s*20, color, name)
	}
	p(`</svg>`)

	if err := os.WriteFile("grafik.svg", []byte(b.String()), 0o644); err != nil {
		fmt.Println("Gagal menyimpan grafik:", err)
		return
	}
	path, _ := filepath.Abs("grafik.svg")
	fmt.Println("\nGrafik disimpan di", path)
	cmd := exec.Command("xdg-open", path)
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	}
	if err := cmd.Start(); err != nil {
		fmt.Println("Buka file tersebut secara manual di browser.")
	}
}
