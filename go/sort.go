package main

// mergeSort mengurutkan T dari indeks left sampai right
func mergeSort(T []Order, left, right int) {
	var mid int

	if left < right {
		mid = (left + right) / 2
		mergeSort(T, left, mid)     // 1. urutkan bagian kiri
		mergeSort(T, mid+1, right)  // 2. urutkan bagian kanan
		gabung(T, left, mid, right) // 3. gabungkan
	}
}

// gabung menyatukan bagian kiri dan kanan yang sudah urut
func gabung(T []Order, left, mid, right int) {
	var i, j, k int
	var temp []Order

	temp = make([]Order, right-left+1)
	i = left
	j = mid + 1
	k = 0

	// bandingkan kiri dan kanan, ambil yang lebih kecil
	for i <= mid && j <= right {
		if T[i].Jarak <= T[j].Jarak {
			temp[k] = T[i]
			i++
		} else {
			temp[k] = T[j]
			j++
		}
		k++
	}

	// kalau kiri masih sisa
	for i <= mid {
		temp[k] = T[i]
		i++
		k++
	}

	// kalau kanan masih sisa
	for j <= right {
		temp[k] = T[j]
		j++
		k++
	}

	// salin balik ke T
	for k = 0; k < len(temp); k++ {
		T[left+k] = temp[k]
	}
}

// SudahUrut mengecek apakah data sudah urut
func SudahUrut(T []Order) bool {
	var i int
	var urut bool

	urut = true
	i = 1
	for i < len(T) && urut {
		if T[i].Jarak < T[i-1].Jarak {
			urut = false
		}
		i++
	}
	return urut
}
