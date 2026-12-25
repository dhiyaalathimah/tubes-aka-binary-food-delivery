package main

// Data T harus sudah urut menaik berdasarkan Jarak.

// batasBawahIteratif mencari indeks pertama dengan Jarak >= x
func batasBawahIteratif(T []Order, x float64) int {
	var low, high, mid int

	low = 0
	high = len(T)
	for low < high {
		mid = (low + high) / 2
		if T[mid].Jarak < x {
			low = mid + 1
		} else {
			high = mid
		}
	}
	return low
}

// batasAtasIteratif mencari indeks pertama dengan Jarak > x
func batasAtasIteratif(T []Order, x float64) int {
	var low, high, mid int

	low = 0
	high = len(T)
	for low < high {
		mid = (low + high) / 2
		if T[mid].Jarak <= x {
			low = mid + 1
		} else {
			high = mid
		}
	}
	return low
}

// batasBawahRekursif: versi rekursif dari batasBawahIteratif
func batasBawahRekursif(T []Order, x float64, low, high int) int {
	var mid int

	if low >= high { // basis
		return low
	}
	mid = (low + high) / 2
	if T[mid].Jarak < x {
		return batasBawahRekursif(T, x, mid+1, high)
	}
	return batasBawahRekursif(T, x, low, mid)
}

// batasAtasRekursif: versi rekursif dari batasAtasIteratif
func batasAtasRekursif(T []Order, x float64, low, high int) int {
	var mid int

	if low >= high { // basis
		return low
	}
	mid = (low + high) / 2
	if T[mid].Jarak <= x {
		return batasAtasRekursif(T, x, mid+1, high)
	}
	return batasAtasRekursif(T, x, low, mid)
}

// CariIteratif mengembalikan [awal, akhir) order dengan min <= Jarak <= max
func CariIteratif(T []Order, min, max float64) (int, int) {
	return batasBawahIteratif(T, min), batasAtasIteratif(T, max)
}

// CariRekursif sama seperti CariIteratif, tetapi rekursif
func CariRekursif(T []Order, min, max float64) (int, int) {
	return batasBawahRekursif(T, min, 0, len(T)),
		batasAtasRekursif(T, max, 0, len(T))
}
