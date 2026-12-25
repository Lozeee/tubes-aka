# Counting Sort Iteratif vs Rekursif: HR Analytics

Tugas Besar Analisis Kompleksitas Algoritma, Semester Ganjil 2026/2027, Telkom University.

Program terminal berbahasa Go yang mengurutkan data karyawan dengan Counting Sort versi iteratif dan rekursif, lalu membandingkan running time keduanya.

## Anggota
- [Alfarizi Zalvian, 103052500091]
- [Fridio Hutabarat, 103052500035]

## Dataset
[Employee HR Dataset (Kaggle)](https://www.kaggle.com/datasets/prishatank/employee-hr-dataset), 14.999 karyawan.

Atribut kunci: `number_of_projects` (2–7) atau `time_spent_company` (2–10).

## Cara Menjalankan
Butuh Go 1.22 atau lebih baru.

```bash
cd tubes
go run .
```

## Menu
| Pilihan | Fungsi |
|---|---|
| 1 | Pilih atribut |
| 2 | Urutkan secara iteratif |
| 3 | Urutkan secara rekursif |
| 4 | Tabel perbandingan dan grafik (`grafik.svg`, terbuka otomatis) |
| 0 | Keluar |

Ukuran input: 1 sampai 14999. Pada menu 4, pisahkan dengan koma (contoh `10,100,1000`) atau tekan Enter untuk nilai default.

## Pengujian
```bash
go test                             # memeriksa kebenaran hasil urutan
go test -run TestPengaruhK -v       # pengaruh k (data sintetis, n = 1.000)
```

## Struktur File
| File | Isi |
|---|---|
| `main.go` | Algoritma, pembacaan data, pengukuran waktu, menu |
| `chart.go` | Pembuatan grafik SVG |
| `main_test.go` | Uji kebenaran urutan |
| `k_test.go` | Uji pengaruh k |
| `Employee_HR.csv` | Dataset |
| `go.mod` | Konfigurasi modul Go |

## Kompleksitas
| Versi | Waktu | Memori tambahan |
|---|---|---|
| Iteratif | Θ(n + k) | Θ(n + k) |
| Rekursif | Θ(n + k) | Θ(n + k), termasuk stack rekursi |

`n` adalah jumlah data dan `k` nilai kunci terbesar. Pada pengujian di Apple M4, versi rekursif 2,4–3,1 kali lebih lambat untuk n ≥ 500 (atribut `number_of_projects`).
