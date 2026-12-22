package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Order menyimpan data satu pesanan yang kita butuhkan
type Order struct {
	ID       string
	LatResto float64
	LonResto float64
	LatTuju  float64
	LonTuju  float64

	LatRestoAsli string // teks asli dari CSV, untuk bukti perbaikan
	LonRestoAsli string
	Jarak        float64 // jarak restoran ke tujuan (km), diisi oleh IsiJarak
}

// Dibuang menyimpan satu baris yang tidak dipakai beserta alasannya
type Dibuang struct {
	ID     string
	Lat1   string // teks asli dari CSV
	Lon1   string
	Lat2   string
	Lon2   string
	Alasan string
}

// BacaBaris membaca file dan mengembalikan isinya per baris
func BacaBaris(path string) []string {
	isi, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("gagal baca file:", err)
		return nil
	}

	teks := strings.ReplaceAll(string(isi), "\r", "")
	return strings.Split(teks, "\n")
}

// sisipTitik menyisipkan titik desimal setelah n digit pertama, lalu jadikan angka
func sisipTitik(digit string, n int) float64 {
	teks := digit[:n] + "." + digit[n:]
	hasil, err := strconv.ParseFloat(teks, 64)
	if err != nil {
		return 0
	}
	return hasil
}

// UbahLongitude: buang titik, sisipkan titik desimal setelah 2 digit pertama
func UbahLongitude(teks string) float64 {
	digit := strings.ReplaceAll(strings.ReplaceAll(teks, ".", ""), "-", "")
	if len(digit) < 3 {
		return 0
	}
	return sisipTitik(digit, 2)
}

// UbahLatitude: coba 2 digit pertama dulu, kalau hasilnya > 38 pakai 1 digit
func UbahLatitude(teks string) float64 {
	digit := strings.ReplaceAll(strings.ReplaceAll(teks, ".", ""), "-", "")
	if len(digit) < 3 {
		return 0
	}
	hasil := sisipTitik(digit, 2)
	if hasil > 38 {
		hasil = sisipTitik(digit, 1)
	}
	return hasil
}

// koordinatAda mengecek bahwa koordinat bukan 0 (0 artinya data kosong)
func koordinatAda(x float64) bool {
	return x != 0
}

// BuatDaftarOrder mengubah semua baris jadi daftar Order.
// Mengembalikan dua hal: daftar yang valid, dan daftar yang dibuang.
func BuatDaftarOrder(baris []string) ([]Order, []Dibuang) {
	var daftar []Order
	var buang []Dibuang

	for i := 1; i < len(baris); i++ { // mulai dari 1 supaya header dilewati
		if strings.TrimSpace(baris[i]) == "" {
			continue // baris kosong di akhir file, bukan data
		}

		kolom := strings.Split(baris[i], ",")
		if len(kolom) < 12 {
			buang = append(buang, Dibuang{ID: "?", Alasan: "kolom kurang dari 12"})
			continue
		}

		o := Order{
			ID:       kolom[1],
			LatResto: UbahLatitude(kolom[8]),
			LonResto: UbahLongitude(kolom[9]),
			LatTuju:  UbahLatitude(kolom[10]),
			LonTuju:  UbahLongitude(kolom[11]),

			LatRestoAsli: kolom[8],
			LonRestoAsli: kolom[9],
		}

		if koordinatAda(o.LatResto) && koordinatAda(o.LonResto) &&
			koordinatAda(o.LatTuju) && koordinatAda(o.LonTuju) {
			daftar = append(daftar, o)
		} else {
			buang = append(buang, Dibuang{
				ID: kolom[1], Lat1: kolom[8], Lon1: kolom[9],
				Lat2: kolom[10], Lon2: kolom[11],
				Alasan: "koordinat 0 (data kosong)",
			})
		}
	}
	return daftar, buang
}
