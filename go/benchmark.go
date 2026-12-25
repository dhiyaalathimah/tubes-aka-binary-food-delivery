package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

// Satu pencarian terlalu cepat untuk diukur, jadi diulang lalu dirata-rata
const waktuMinimal = 100 * time.Millisecond
const percobaan = 5

// banyaknya rentang yang dipakai bergantian
const jumlahTarget = 1024

// sink mencegah compiler membuang hasil pencarian
var sink int

// HasilUkur: waktu (ns) untuk satu ukuran input.
// Indeks 0 = best, 1 = average, 2 = worst
type HasilUkur struct {
	N    int
	Iter [3]float64
	Rek  [3]float64
}

// DataUrut mengambil n order pertama (salinan), lalu mengurutkannya
func DataUrut(daftar []Order, n int) []Order {
	T := make([]Order, n)
	copy(T, daftar[:n])
	mergeSort(T, 0, n-1)
	return T
}

// siapkanRentang membuat pasangan min dan max untuk satu kasus
func siapkanRentang(T []Order, kasus int, r *rand.Rand) ([]float64, []float64) {
	var i, p, q int

	bawah := make([]float64, jumlahTarget)
	atas := make([]float64, jumlahTarget)
	for i = 0; i < jumlahTarget; i++ {
		if kasus == 0 { // best: rentang sempit di tengah
			p = (len(T) - 1) / 2
			q = p
		} else if kasus == 1 { // average: rentang acak
			p = r.Intn(len(T))
			q = r.Intn(len(T))
			if p > q {
				p, q = q, p
			}
		} else { // worst: seluruh data
			p = 0
			q = len(T) - 1
		}
		bawah[i] = T[p].Jarak
		atas[i] = T[q].Jarak
	}
	return bawah, atas
}

// ukur mengulang pencarian minimal 100 ms, lalu dirata-rata; diambil yang tercepat
func ukur(cari func([]Order, float64, float64) (int, int), T []Order, xs, ys []float64) float64 {
	var i, p, total int
	var terbaik, waktu float64

	for p = 0; p < percobaan; p++ {
		total = 0
		mulai := time.Now()
		for time.Since(mulai) < waktuMinimal {
			for i = 0; i < 10000; i++ {
				awal, akhir := cari(T, xs[i%jumlahTarget], ys[i%jumlahTarget])
				sink += awal + akhir
			}
			total += 10000
		}
		waktu = float64(time.Since(mulai).Nanoseconds()) / float64(total)
		if p == 0 || waktu < terbaik {
			terbaik = waktu
		}
	}
	return terbaik
}

// Benchmark mengukur kedua algoritma pada berbagai ukuran input
func Benchmark(daftar []Order, ukuran []int) []HasilUkur {
	var hasil []HasilUkur

	r := rand.New(rand.NewSource(42)) // seed tetap supaya rentangnya sama

	for _, n := range ukuran {
		T := DataUrut(daftar, n)
		h := HasilUkur{N: n}
		for kasus := 0; kasus < 3; kasus++ {
			bawah, atas := siapkanRentang(T, kasus, r)
			h.Iter[kasus] = ukur(CariIteratif, T, bawah, atas)
			h.Rek[kasus] = ukur(CariRekursif, T, bawah, atas)
		}
		hasil = append(hasil, h)
	}
	return hasil
}

// ambilWaktu memilih waktu sesuai kasus: 1 = best, 2 = average, 3 = worst
func ambilWaktu(h HasilUkur, kasus int) (float64, float64) {
	return h.Iter[kasus-1], h.Rek[kasus-1]
}

// CetakTabelWaktu menampilkan perbandingan running time
func CetakTabelWaktu(hasil []HasilUkur) {
	judul := []string{"BEST CASE", "AVERAGE CASE", "WORST CASE"}

	for kasus := 0; kasus < 3; kasus++ {
		fmt.Println()
		fmt.Println(judul[kasus])
		fmt.Printf("%-8s | %-14s | %-14s\n", "n", "Iteratif (ns)", "Rekursif (ns)")
		fmt.Println(strings.Repeat("-", 42))
		for _, h := range hasil {
			fmt.Printf("%-8d | %-14.2f | %-14.2f\n", h.N, h.Iter[kasus], h.Rek[kasus])
		}
	}
}

// CetakGrafik menggambar grafik batang di terminal
func CetakGrafik(hasil []HasilUkur, judul string, kasus int) {
	var maks float64

	for _, h := range hasil {
		iter, rek := ambilWaktu(h, kasus)
		maks = max(maks, iter, rek)
	}
	if maks == 0 {
		return
	}

	fmt.Printf("\nGRAFIK %s  (# = iteratif, = = rekursif)\n", judul)
	for _, h := range hasil {
		iter, rek := ambilWaktu(h, kasus)
		fmt.Printf("n=%-6d I %s %.2f ns\n", h.N, strings.Repeat("#", int(iter/maks*50)), iter)
		fmt.Printf("%-8s R %s %.2f ns\n", "", strings.Repeat("=", int(rek/maks*50)), rek)
	}
}

// SimpanCSV menyimpan hasil untuk laporan
func SimpanCSV(path string, hasil []HasilUkur) {
	teks := "n,best_iter_ns,best_rek_ns,avg_iter_ns,avg_rek_ns,worst_iter_ns,worst_rek_ns\n"
	for _, h := range hasil {
		teks += fmt.Sprintf("%d,%.2f,%.2f,%.2f,%.2f,%.2f,%.2f\n",
			h.N, h.Iter[0], h.Rek[0], h.Iter[1], h.Rek[1], h.Iter[2], h.Rek[2])
	}
	if err := os.WriteFile(path, []byte(teks), 0644); err != nil {
		fmt.Println("gagal simpan CSV:", err)
		return
	}
	fmt.Println("\nHasil disimpan ke", path)
}

// UkurRentang dipakai menu 2: waktu (ns) untuk rentang pilihan user.
// pilih: 1 = iteratif, 2 = rekursif
func UkurRentang(T []Order, min, max float64, pilih int) float64 {
	xs := make([]float64, jumlahTarget)
	ys := make([]float64, jumlahTarget)
	for i := 0; i < jumlahTarget; i++ {
		xs[i], ys[i] = min, max
	}
	if pilih == 2 {
		return ukur(CariRekursif, T, xs, ys)
	}
	return ukur(CariIteratif, T, xs, ys)
}
