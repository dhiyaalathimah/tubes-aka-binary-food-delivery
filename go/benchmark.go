package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

// Satu pencarian terlalu cepat untuk diukur, jadi diulang terus selama waktuMinimal,
// lalu total waktunya dibagi jumlah pengulangan. (Jam komputer, terutama di Windows,
// kasar: kalau pengukuran terlalu singkat, hasilnya bisa 0 atau loncat-loncat.)
const waktuMinimal = 100 * time.Millisecond
const blok = 102400 // jumlah pencarian per blok sebelum jam dicek (kelipatan jumlahTarget)
const percobaan = 5

// jumlahTarget = banyaknya target yang dipakai bergantian (harus pangkat 2)
const jumlahTarget = 1024

// sink mencegah compiler membuang hasil pencarian
var sink int

// HasilUkur menyimpan running time rata-rata (ns per pencarian) untuk satu ukuran input
type HasilUkur struct {
	N           int
	BestIter    float64 // cari 1 order, target di tengah data
	BestRek     float64
	AvgIter     float64 // cari 1 order, target acak yang ada di data
	AvgRek      float64
	WorstIter   float64 // cari 1 order, target tidak ada di data
	WorstRek    float64
	RentangIter float64 // cari rentang jarak acak (2 batas)
	RentangRek  float64
}

// DataUrut mengambil n order pertama (salinan), lalu mengurutkannya
func DataUrut(daftar []Order, n int) []Order {
	var T []Order

	T = make([]Order, n)
	copy(T, daftar[:n])
	mergeSort(T, 0, n-1)
	return T
}

// ---- pembungkus: supaya semua pencarian punya bentuk sama (T, x, y) -> int ----

func rentangIter(T []Order, x, y float64) int {
	awal, akhir := CariIteratif(T, x, y)
	return awal + akhir
}

func rentangRek(T []Order, x, y float64) int {
	awal, akhir := CariRekursif(T, x, y)
	return awal + akhir
}

// ---- penyiapan target (dibuat SEBELUM pengukuran, supaya tidak ikut terhitung) ----

// targetSama mengisi semua target dengan nilai yang sama
func targetSama(v float64) []float64 {
	var s []float64
	var i int

	s = make([]float64, jumlahTarget)
	for i = 0; i < jumlahTarget; i++ {
		s[i] = v
	}
	return s
}

// targetAcak mengambil jarak dari posisi acak di data (pasti ada di data)
func targetAcak(T []Order, r *rand.Rand) []float64 {
	var s []float64
	var i int

	s = make([]float64, jumlahTarget)
	for i = 0; i < jumlahTarget; i++ {
		s[i] = T[r.Intn(len(T))].Jarak
	}
	return s
}

// rentangAcak membuat pasangan batas bawah dan batas atas acak (bawah <= atas)
func rentangAcak(T []Order, r *rand.Rand) ([]float64, []float64) {
	var bawah, atas []float64
	var i, p, q int

	bawah = make([]float64, jumlahTarget)
	atas = make([]float64, jumlahTarget)
	for i = 0; i < jumlahTarget; i++ {
		p = r.Intn(len(T))
		q = r.Intn(len(T))
		if p > q {
			p, q = q, p
		}
		bawah[i] = T[p].Jarak
		atas[i] = T[q].Jarak
	}
	return bawah, atas
}

// ukur menghitung waktu rata-rata satu pencarian; diambil yang tercepat dari beberapa percobaan
func ukur(cari func([]Order, float64, float64) int, T []Order, xs, ys []float64) float64 {
	var i, p, total int
	var terbaik, waktu float64

	for p = 0; p < percobaan; p++ {
		total = 0
		mulai := time.Now()
		for time.Since(mulai) < waktuMinimal {
			for i = 0; i < blok; i++ {
				sink += cari(T, xs[i&(jumlahTarget-1)], ys[i&(jumlahTarget-1)])
			}
			total += blok
		}
		waktu = float64(time.Since(mulai).Nanoseconds()) / float64(total)
		if p == 0 || waktu < terbaik {
			terbaik = waktu
		}
	}
	return terbaik
}

// Benchmark mengukur kedua algoritma pada berbagai ukuran input dan skenario
func Benchmark(daftar []Order, ukuran []int) []HasilUkur {
	var hasil []HasilUkur

	r := rand.New(rand.NewSource(42))

	for _, n := range ukuran {
		T := DataUrut(daftar, n)

		tengah := targetSama(T[(n-1)/2].Jarak) // best: min = max = jarak tengah
		awal := targetSama(T[0].Jarak)         // worst: dari terkecil
		akhir := targetSama(T[n-1].Jarak)      // sampai terbesar
		bawah, atas := rentangAcak(T, r)       // average: rentang acak

		hasil = append(hasil, HasilUkur{
			N:         n,
			BestIter:  ukur(rentangIter, T, tengah, tengah),
			BestRek:   ukur(rentangRek, T, tengah, tengah),
			AvgIter:   ukur(rentangIter, T, bawah, atas),
			AvgRek:    ukur(rentangRek, T, bawah, atas),
			WorstIter: ukur(rentangIter, T, awal, akhir),
			WorstRek:  ukur(rentangRek, T, awal, akhir),
		})
	}
	return hasil
}

// ambilWaktu memilih pasangan waktu sesuai kasus: 1 = best, 2 = average, 3 = worst, 4 = rentang
func ambilWaktu(h HasilUkur, kasus int) (float64, float64) {
	if kasus == 1 {
		return h.BestIter, h.BestRek
	}
	if kasus == 2 {
		return h.AvgIter, h.AvgRek
	}
	return h.WorstIter, h.WorstRek
}

// cetakBlok mencetak satu tabel untuk satu kasus
func cetakBlok(judul string, hasil []HasilUkur, kasus int) {
	var iter, rek, rasio float64

	fmt.Println()
	fmt.Println(judul)
	fmt.Printf("%-8s | %-14s | %-14s | %-9s\n", "n", "Iteratif (ns)", "Rekursif (ns)", "Rek/Iter")
	fmt.Println(strings.Repeat("-", 54))
	for _, h := range hasil {
		iter, rek = ambilWaktu(h, kasus)
		rasio = 0
		if iter > 0 {
			rasio = rek / iter
		}
		fmt.Printf("%-8d | %-14.2f | %-14.2f | %-9.2f\n", h.N, iter, rek, rasio)
	}
}

// CetakTabelWaktu menampilkan perbandingan running time untuk semua skenario
func CetakTabelWaktu(hasil []HasilUkur) {
	cetakBlok("BEST CASE (rentang sempit di tengah data)", hasil, 1)
	cetakBlok("AVERAGE CASE (rentang acak)", hasil, 2)
	cetakBlok("WORST CASE (rentang selebar seluruh data)", hasil, 3)
}

// CetakGrafik menggambar grafik batang di terminal untuk satu kasus
func CetakGrafik(hasil []HasilUkur, judul string, kasus int) {
	var maks, iter, rek float64

	for _, h := range hasil {
		iter, rek = ambilWaktu(h, kasus)
		maks = max(maks, iter, rek)
	}
	if maks == 0 {
		return
	}

	fmt.Println()
	fmt.Printf("GRAFIK %s  (# = iteratif, = = rekursif)\n", judul)
	for _, h := range hasil {
		iter, rek = ambilWaktu(h, kasus)
		fmt.Printf("n=%-6d I %s %.2f ns\n", h.N,
			strings.Repeat("#", int(iter/maks*50)), iter)
		fmt.Printf("%-8s R %s %.2f ns\n", "",
			strings.Repeat("=", int(rek/maks*50)), rek)
	}
}

// SimpanCSV menyimpan hasil supaya bisa dibuat grafik garis untuk laporan
func SimpanCSV(path string, hasil []HasilUkur) {
	teks := "n,best_iter_ns,best_rek_ns,avg_iter_ns,avg_rek_ns,worst_iter_ns,worst_rek_ns\n"
	for _, h := range hasil {
		teks += fmt.Sprintf("%d,%.2f,%.2f,%.2f,%.2f,%.2f,%.2f\n",
			h.N, h.BestIter, h.BestRek, h.AvgIter, h.AvgRek,
			h.WorstIter, h.WorstRek)
	}
	if err := os.WriteFile(path, []byte(teks), 0644); err != nil {
		fmt.Println("gagal simpan CSV:", err)
		return
	}
	fmt.Println("\nHasil disimpan ke", path)
}

// UkurRentang mengukur waktu rata-rata (ns) satu pencarian rentang pada data T.
// pilih: 1 = iteratif, 2 = rekursif. Diulang selama 50 ms per percobaan, 5 percobaan,
// lalu diambil yang tercepat (sama seperti benchmark menu 3).
func UkurRentang(T []Order, min, max float64, pilih int) float64 {
	var i, p, total int
	var terbaik, waktu float64

	cari := CariIteratif
	if pilih == 2 {
		cari = CariRekursif
	}

	for p = 0; p < 5; p++ {
		total = 0
		mulai := time.Now()
		for time.Since(mulai) < 50*time.Millisecond {
			for i = 0; i < 10000; i++ {
				awal, akhir := cari(T, min, max)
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
