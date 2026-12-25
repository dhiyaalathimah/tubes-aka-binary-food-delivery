package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var input = bufio.NewScanner(os.Stdin)

// bacaTeks menampilkan pertanyaan lalu membaca satu baris
func bacaTeks(tanya string) string {
	fmt.Print(tanya)
	if !input.Scan() {
		fmt.Println()
		os.Exit(0)
	}
	return strings.TrimSpace(input.Text())
}

// bacaAngka mengulang sampai user memasukkan angka dalam rentang yang benar
func bacaAngka(tanya string, min, max float64) float64 {
	for {
		teks := strings.ReplaceAll(bacaTeks(tanya), ",", ".")
		x, err := strconv.ParseFloat(teks, 64)
		if err == nil && x >= min && x <= max {
			return x
		}
		fmt.Printf("Masukkan angka %g sampai %g.\n", min, max)
	}
}

// menuCari: user memilih algoritma, input size, dan rentang jarak
func menuCari(daftar []Order) {
	var awal, akhir int

	pilih := int(bacaAngka("Algoritma (1=iteratif, 2=rekursif): ", 1, 2))
	n := int(bacaAngka(fmt.Sprintf("Input size (1-%d): ", len(daftar)), 1, float64(len(daftar))))
	min := bacaAngka("Jarak minimum (km): ", 0, 100000)
	max := bacaAngka("Jarak maksimum (km): ", min, 100000)

	T := DataUrut(daftar, n)
	if pilih == 1 {
		awal, akhir = CariIteratif(T, min, max)
	} else {
		awal, akhir = CariRekursif(T, min, max)
	}

	fmt.Printf("\nDitemukan %d order pada rentang %.2f - %.2f km\n", akhir-awal, min, max)
	for i := awal; i < akhir && i < awal+10; i++ {
		fmt.Printf("%-6s | %.2f km\n", T[i].ID, T[i].Jarak)
	}
	if akhir-awal > 10 {
		fmt.Printf("... dan %d order lainnya\n", akhir-awal-10)
	}

	fmt.Printf("\nWaktu pencarian: %.1f ns (rata-rata satu pencarian, data %d order)\n",
		UkurRentang(T, min, max, pilih), n)
}

// menuBenchmark: tabel dan grafik iteratif vs rekursif
func menuBenchmark(daftar []Order) {
	var ukuran []int

	n := int(bacaAngka(fmt.Sprintf("Input size maksimum (1-%d): ", len(daftar)), 1, float64(len(daftar))))
	for _, u := range []int{1, 10, 20, 50, 100, 200, 500, 1000, 2000, 5000} {
		if u < n {
			ukuran = append(ukuran, u)
		}
	}
	ukuran = append(ukuran, n)

	fmt.Println("Mengukur, tunggu sebentar...")
	hasil := Benchmark(daftar, ukuran)
	CetakTabelWaktu(hasil)
	CetakGrafik(hasil, "BEST CASE", 1)
	CetakGrafik(hasil, "AVERAGE CASE", 2)
	CetakGrafik(hasil, "WORST CASE", 3)
	CetakGrafik(hasil, "PENCARIAN RENTANG", 4)
	SimpanCSV("hasil_benchmark.csv", hasil)
	SimpanSemuaGrafik(hasil)
}

// JalankanMenu adalah antarmuka utama aplikasi
func JalankanMenu(daftar []Order, buang []Dibuang) {
	for {
		fmt.Println("\n===== BINARY SEARCH ORDER FOOD DELIVERY =====")
		fmt.Println("1. Laporan data")
		fmt.Println("2. Cari order berdasarkan rentang jarak")
		fmt.Println("3. Bandingkan running time (tabel + grafik)")
		fmt.Println("0. Keluar")

		switch bacaTeks("Pilih menu: ") {
		case "1":
			CetakLaporanData(len(daftar), buang, 5)
			CetakContohValid(daftar, 5)
			CetakJarak(daftar, 5)
			CetakUrut(DataUrut(daftar, len(daftar)), 5)
		case "2":
			menuCari(daftar)
		case "3":
			menuBenchmark(daftar)
		case "0":
			return
		default:
			fmt.Println("Menu tidak ada.")
		}
	}
}
