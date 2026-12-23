package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Satu pencarian terlalu cepat untuk diukur, jadi diulang lalu dirata-rata
const ulangan = 1000000
const percobaan = 5

// sink mencegah compiler membuang hasil pencarian
var sink int

// HasilUkur menyimpan running time rata-rata untuk satu ukuran input
type HasilUkur struct {
	N        int
	Iteratif float64 // nanodetik per pencarian
	Rekursif float64
}

// DataUrut mengambil n order pertama (salinan), lalu mengurutkannya
func DataUrut(daftar []Order, n int) []Order {
	var T []Order

	T = make([]Order, n)
	copy(T, daftar[:n])
	mergeSort(T, 0, n-1)
	return T
}

// ukur menghitung waktu rata-rata; diambil yang tercepat dari beberapa percobaan
func ukur(cari func([]Order, float64, float64) (int, int), T []Order) float64 {
	var i, p, awal, akhir int
	var terbaik, waktu float64
	var x float64

	// worst case: target lebih besar dari semua data
	x = T[len(T)-1].Jarak + 1
	for p = 0; p < percobaan; p++ {
		mulai := time.Now()
		for i = 0; i < ulangan; i++ {
			awal, akhir = cari(T, x, x)
			sink += awal + akhir
		}
		waktu = float64(time.Since(mulai).Nanoseconds()) / ulangan
		if p == 0 || waktu < terbaik {
			terbaik = waktu
		}
	}
	return terbaik
}

// Benchmark mengukur kedua algoritma pada berbagai ukuran input
func Benchmark(daftar []Order, ukuran []int) []HasilUkur {
	var hasil []HasilUkur

	for _, n := range ukuran {
		T := DataUrut(daftar, n)
		hasil = append(hasil, HasilUkur{
			N:        n,
			Iteratif: ukur(CariIteratif, T),
			Rekursif: ukur(CariRekursif, T),
		})
	}
	return hasil
}

// CetakTabelWaktu menampilkan perbandingan running time
func CetakTabelWaktu(hasil []HasilUkur) {
	fmt.Println()
	fmt.Printf("%-8s | %-14s | %-14s\n", "n", "Iteratif (ns)", "Rekursif (ns)")
	fmt.Println(strings.Repeat("-", 42))
	for _, h := range hasil {
		fmt.Printf("%-8d | %-14.2f | %-14.2f\n", h.N, h.Iteratif, h.Rekursif)
	}
}

// CetakGrafik menggambar grafik batang di terminal
func CetakGrafik(hasil []HasilUkur) {
	var maks float64

	for _, h := range hasil {
		maks = max(maks, h.Iteratif, h.Rekursif)
	}
	if maks == 0 {
		return
	}

	fmt.Println()
	fmt.Println("GRAFIK RUNNING TIME  (# = iteratif, = = rekursif)")
	for _, h := range hasil {
		fmt.Printf("n=%-6d I %s %.2f ns\n", h.N,
			strings.Repeat("#", int(h.Iteratif/maks*50)), h.Iteratif)
		fmt.Printf("%-8s R %s %.2f ns\n", "",
			strings.Repeat("=", int(h.Rekursif/maks*50)), h.Rekursif)
	}
}

// SimpanCSV menyimpan hasil supaya bisa dibuat grafik garis untuk laporan
func SimpanCSV(path string, hasil []HasilUkur) {
	teks := "n,iteratif_ns,rekursif_ns\n"
	for _, h := range hasil {
		teks += fmt.Sprintf("%d,%.2f,%.2f\n", h.N, h.Iteratif, h.Rekursif)
	}
	if err := os.WriteFile(path, []byte(teks), 0644); err != nil {
		fmt.Println("gagal simpan CSV:", err)
		return
	}
	fmt.Println("\nHasil disimpan ke", path)
}