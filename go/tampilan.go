package main

import (
	"fmt"
	"strings"
)

// CetakTabel mencetak beberapa baris data pertama dengan kolom rata
func CetakTabel(baris []string, jumlah int) {
	fmt.Printf("%-6s | %-19s | %-20s | %-26s | %-27s\n",
		"ID", "Restaurant_latitude", "Restaurant_longitude",
		"Delivery_location_latitude", "Delivery_location_longitude")
	fmt.Println(strings.Repeat("-", 110))

	for i := 1; i <= jumlah && i < len(baris); i++ {
		kolom := strings.Split(baris[i], ",")
		if len(kolom) < 12 {
			continue
		}
		fmt.Printf("%-6s | %-19s | %-20s | %-26s | %-27s\n",
			kolom[1], kolom[8], kolom[9], kolom[10], kolom[11])
	}
}

// CetakLaporanData menampilkan ringkasan pembersihan data dan contoh baris yang dibuang
func CetakLaporanData(valid int, buang []Dibuang, contoh int) {
	fmt.Println("===== LAPORAN PEMBERSIHAN DATA =====")
	fmt.Println("Total baris data :", valid+len(buang))
	fmt.Println("Valid (dipakai)  :", valid)
	fmt.Println("Dibuang          :", len(buang))
	fmt.Println()

	fmt.Printf("Contoh %d baris yang dibuang:\n", contoh)
	fmt.Printf("%-6s | %-8s | %-8s | %-8s | %-8s | %s\n",
		"ID", "Rest Lat", "Rest Lon", "Tuju Lat", "Tuju Lon", "Alasan")
	fmt.Println(strings.Repeat("-", 80))

	for i := 0; i < contoh && i < len(buang); i++ {
		d := buang[i]
		fmt.Printf("%-6s | %-8s | %-8s | %-8s | %-8s | %s\n",
			d.ID, d.Lat1, d.Lon1, d.Lat2, d.Lon2, d.Alasan)
	}
	fmt.Println()
}

// CetakContohValid menampilkan beberapa order valid: teks asli vs hasil perbaikan
func CetakContohValid(daftar []Order, contoh int) {
	fmt.Printf("Contoh %d order yang lolos (asli -> hasil perbaikan):\n", contoh)
	fmt.Printf("%-6s | %-12s | %-11s | %-12s | %-11s | %-11s | %-11s\n",
		"ID", "RestLat asli", "RestLat", "RestLon asli", "RestLon", "TujuLat", "TujuLon")
	fmt.Println(strings.Repeat("-", 92))

	for i := 0; i < contoh && i < len(daftar); i++ {
		o := daftar[i]
		fmt.Printf("%-6s | %-12s | %-11.6f | %-12s | %-11.6f | %-11.6f | %-11.6f\n",
			o.ID, o.LatRestoAsli, o.LatResto, o.LonRestoAsli, o.LonResto,
			o.LatTuju, o.LonTuju)
	}
	fmt.Println()
}

// CetakJarak menampilkan beberapa jarak dan statistik singkat
func CetakJarak(daftar []Order, contoh int) {
	if len(daftar) == 0 {
		return
	}

	fmt.Printf("Contoh %d jarak (km):\n", contoh)
	for i := 0; i < contoh && i < len(daftar); i++ {
		fmt.Printf("%-6s | %.3f km\n", daftar[i].ID, daftar[i].Jarak)
	}

	terkecil := daftar[0].Jarak
	terbesar := daftar[0].Jarak
	total := 0.0
	for _, o := range daftar {
		if o.Jarak < terkecil {
			terkecil = o.Jarak
		}
		if o.Jarak > terbesar {
			terbesar = o.Jarak
		}
		total += o.Jarak
	}

	fmt.Println()
	fmt.Printf("Terkecil : %.3f km\n", terkecil)
	fmt.Printf("Terbesar : %.3f km\n", terbesar)
	fmt.Printf("Rata-rata: %.2f km\n", total/float64(len(daftar)))
}

// CetakUrut menampilkan order terdekat dan terjauh setelah diurutkan
func CetakUrut(urut []Order, contoh int) {
	fmt.Println()
	fmt.Println("===== HASIL PENGURUTAN (MERGE SORT) =====")
	fmt.Println("Jumlah data  :", len(urut))
	fmt.Println("Sudah urut?  :", SudahUrut(urut))
	fmt.Println()

	fmt.Printf("%d order terdekat:\n", contoh)
	for i := 0; i < contoh && i < len(urut); i++ {
		fmt.Printf("%-6s | %.3f km\n", urut[i].ID, urut[i].Jarak)
	}

	awal := len(urut) - contoh
	if awal < 0 {
		awal = 0
	}

	fmt.Println()
	fmt.Printf("%d order terjauh:\n", contoh)
	for i := awal; i < len(urut); i++ {
		fmt.Printf("%-6s | %.3f km\n", urut[i].ID, urut[i].Jarak)
	}
}
