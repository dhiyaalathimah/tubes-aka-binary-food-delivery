package main

import "fmt"

func main() {
	baris := BacaBaris("../Data/Food_Time_new.csv")
	daftar, buang := BuatDaftarOrder(baris)
	if len(daftar) == 0 {
		fmt.Println("tidak ada data, cek lokasi file CSV")
		return
	}

	IsiJarak(daftar)
	JalankanMenu(daftar, buang)
}
