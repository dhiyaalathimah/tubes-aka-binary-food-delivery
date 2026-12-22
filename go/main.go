package main

func main() {
	baris := BacaBaris("../Data/Food_Time_new.csv")
	daftar, buang := BuatDaftarOrder(baris)

	CetakLaporanData(len(daftar), buang, 5)
	CetakContohValid(daftar, 5)

	IsiJarak(daftar)
	CetakJarak(daftar, 5)

	mergeSort(daftar, 0, len(daftar)-1)
	CetakUrut(daftar, 5)
}
