package main

import "math"

const radiusBumi = 6371.0 // km

// keRadian mengubah derajat menjadi radian
func keRadian(derajat float64) float64 {
	return derajat * math.Pi / 180
}

// Haversine menghitung jarak garis lurus (km) antara dua koordinat
func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	dLat := keRadian(lat2 - lat1)
	dLon := keRadian(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(keRadian(lat1))*math.Cos(keRadian(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Asin(math.Sqrt(a))
	return radiusBumi * c
}

// IsiJarak menghitung jarak tiap order lalu menyimpannya di field Jarak
func IsiJarak(daftar []Order) {
	for i := range daftar {
		daftar[i].Jarak = Haversine(
			daftar[i].LatResto, daftar[i].LonResto,
			daftar[i].LatTuju, daftar[i].LonTuju)
	}
}
