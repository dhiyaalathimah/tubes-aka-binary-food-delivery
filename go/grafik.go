package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
)

// ===== Font bitmap 5x7 buatan sendiri (supaya tidak perlu library tambahan) =====
// '#' = piksel menyala. Semua teks di grafik memakai huruf kapital.
var font = map[rune][]string{
	'A': {".###.", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'B': {"####.", "#...#", "#...#", "####.", "#...#", "#...#", "####."},
	'C': {".###.", "#...#", "#....", "#....", "#....", "#...#", ".###."},
	'D': {"####.", "#...#", "#...#", "#...#", "#...#", "#...#", "####."},
	'E': {"#####", "#....", "#....", "####.", "#....", "#....", "#####"},
	'F': {"#####", "#....", "#....", "####.", "#....", "#....", "#...."},
	'G': {".###.", "#...#", "#....", "#.###", "#...#", "#...#", ".###."},
	'H': {"#...#", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'I': {".###.", "..#..", "..#..", "..#..", "..#..", "..#..", ".###."},
	'J': {"..###", "...#.", "...#.", "...#.", "...#.", "#..#.", ".##.."},
	'K': {"#...#", "#..#.", "#.#..", "##...", "#.#..", "#..#.", "#...#"},
	'L': {"#....", "#....", "#....", "#....", "#....", "#....", "#####"},
	'M': {"#...#", "##.##", "#.#.#", "#.#.#", "#...#", "#...#", "#...#"},
	'N': {"#...#", "##..#", "#.#.#", "#..##", "#...#", "#...#", "#...#"},
	'O': {".###.", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'P': {"####.", "#...#", "#...#", "####.", "#....", "#....", "#...."},
	'Q': {".###.", "#...#", "#...#", "#...#", "#.#.#", "#..#.", ".##.#"},
	'R': {"####.", "#...#", "#...#", "####.", "#.#..", "#..#.", "#...#"},
	'S': {".####", "#....", "#....", ".###.", "....#", "....#", "####."},
	'T': {"#####", "..#..", "..#..", "..#..", "..#..", "..#..", "..#.."},
	'U': {"#...#", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'V': {"#...#", "#...#", "#...#", "#...#", "#...#", ".#.#.", "..#.."},
	'W': {"#...#", "#...#", "#...#", "#.#.#", "#.#.#", "##.##", "#...#"},
	'X': {"#...#", "#...#", ".#.#.", "..#..", ".#.#.", "#...#", "#...#"},
	'Y': {"#...#", "#...#", ".#.#.", "..#..", "..#..", "..#..", "..#.."},
	'Z': {"#####", "....#", "...#.", "..#..", ".#...", "#....", "#####"},
	'0': {".###.", "#...#", "#..##", "#.#.#", "##..#", "#...#", ".###."},
	'1': {"..#..", ".##..", "..#..", "..#..", "..#..", "..#..", ".###."},
	'2': {".###.", "#...#", "....#", "...#.", "..#..", ".#...", "#####"},
	'3': {"####.", "....#", "....#", ".###.", "....#", "....#", "####."},
	'4': {"...#.", "..##.", ".#.#.", "#..#.", "#####", "...#.", "...#."},
	'5': {"#####", "#....", "####.", "....#", "....#", "#...#", ".###."},
	'6': {".###.", "#....", "#....", "####.", "#...#", "#...#", ".###."},
	'7': {"#####", "....#", "...#.", "..#..", ".#...", ".#...", ".#..."},
	'8': {".###.", "#...#", "#...#", ".###.", "#...#", "#...#", ".###."},
	'9': {".###.", "#...#", "#...#", ".####", "....#", "....#", ".###."},
	'.': {".....", ".....", ".....", ".....", ".....", ".##..", ".##.."},
	',': {".....", ".....", ".....", ".....", ".##..", "..#..", ".#..."},
	'-': {".....", ".....", ".....", "#####", ".....", ".....", "....."},
	'(': {"...#.", "..#..", ".#...", ".#...", ".#...", "..#..", "...#."},
	')': {".#...", "..#..", "...#.", "...#.", "...#.", "..#..", ".#..."},
	':': {".....", ".##..", ".##..", ".....", ".##..", ".##..", "....."},
}

// kanvas = gambar yang digambar dalam resolusi k kali lebih besar,
// lalu dikecilkan di akhir supaya garis tampak halus (tidak bergerigi)
type kanvas struct {
	img *image.RGBA
	k   int
}

func kanvasBaru(lebar, tinggi, k int) *kanvas {
	var x, y int

	img := image.NewRGBA(image.Rect(0, 0, lebar*k, tinggi*k))
	for y = 0; y < tinggi*k; y++ {
		for x = 0; x < lebar*k; x++ {
			img.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	return &kanvas{img, k}
}

// kotak mengisi persegi panjang (koordinat dalam ukuran gambar akhir)
func (c *kanvas) kotak(x0, y0, x1, y1 float64, w color.RGBA) {
	var px, py int

	k := float64(c.k)
	for py = int(y0 * k); py < int(y1*k); py++ {
		for px = int(x0 * k); px < int(x1*k); px++ {
			c.img.SetRGBA(px, py, w)
		}
	}
}

// titik menggambar lingkaran penuh berjari-jari r
func (c *kanvas) titik(x, y, r float64, w color.RGBA) {
	var px, py int

	k := float64(c.k)
	cx, cy, rr := x*k, y*k, r*k
	for py = int(cy - rr); py <= int(cy+rr)+1; py++ {
		for px = int(cx - rr); px <= int(cx+rr)+1; px++ {
			dx := float64(px) + 0.5 - cx
			dy := float64(py) + 0.5 - cy
			if dx*dx+dy*dy <= rr*rr {
				c.img.SetRGBA(px, py, w)
			}
		}
	}
}

// garis menggambar garis tebal dengan menggeser lingkaran kecil di sepanjang garis
func (c *kanvas) garis(x0, y0, x1, y1, tebal float64, w color.RGBA) {
	var i int

	dx, dy := x1-x0, y1-y0
	langkah := int(math.Hypot(dx, dy)*float64(c.k)*2) + 1
	for i = 0; i <= langkah; i++ {
		t := float64(i) / float64(langkah)
		c.titik(x0+dx*t, y0+dy*t, tebal/2, w)
	}
}

// lebarTeks menghitung lebar teks (dalam ukuran gambar akhir)
func lebarTeks(s string, skala int) float64 {
	return float64(6*skala*len([]rune(s)) - skala)
}

// teks menulis huruf kapital memakai font bitmap di atas
func (c *kanvas) teks(x, y float64, s string, skala int, w color.RGBA) {
	px := x
	for _, ch := range strings.ToUpper(s) {
		g, ada := font[ch]
		if ada {
			for r, baris := range g {
				for kol, p := range baris {
					if p == '#' {
						c.kotak(px+float64(kol*skala), y+float64(r*skala),
							px+float64((kol+1)*skala), y+float64((r+1)*skala), w)
					}
				}
			}
		}
		px += float64(6 * skala)
	}
}

// kecilkan merata-ratakan blok k x k piksel menjadi satu piksel
func (c *kanvas) kecilkan() *image.RGBA {
	var x, y, dx, dy int

	b := c.img.Bounds()
	lebar, tinggi := b.Dx()/c.k, b.Dy()/c.k
	hasil := image.NewRGBA(image.Rect(0, 0, lebar, tinggi))
	for y = 0; y < tinggi; y++ {
		for x = 0; x < lebar; x++ {
			var r, g, bl, a int
			for dy = 0; dy < c.k; dy++ {
				for dx = 0; dx < c.k; dx++ {
					p := c.img.RGBAAt(x*c.k+dx, y*c.k+dy)
					r += int(p.R)
					g += int(p.G)
					bl += int(p.B)
					a += int(p.A)
				}
			}
			n := c.k * c.k
			hasil.SetRGBA(x, y, color.RGBA{uint8(r / n), uint8(g / n), uint8(bl / n), uint8(a / n)})
		}
	}
	return hasil
}

// langkahBagus memilih jarak antar garis sumbu yang "bulat" (1, 2, 5, 10, 20, 50, ...)
func langkahBagus(maks float64, jumlah int) float64 {
	if maks <= 0 {
		return 1
	}
	mentah := maks / float64(jumlah)
	pangkat := math.Pow(10, math.Floor(math.Log10(mentah)))
	f := mentah / pangkat
	if f <= 1 {
		return pangkat
	}
	if f <= 2 {
		return 2 * pangkat
	}
	if f <= 5 {
		return 5 * pangkat
	}
	return 10 * pangkat
}

// labelAngka menulis angka sumbu; pakai 1 desimal kalau langkahnya kecil
func labelAngka(v, langkah float64) string {
	if langkah >= 1 {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.1f", v)
}

// SimpanGrafikPNG menggambar grafik garis (iteratif vs rekursif) dan menyimpannya sebagai PNG
func SimpanGrafikPNG(path, judul string, hasil []HasilUkur, kasus int) error {
	var i int
	var maksY, maksN float64

	if len(hasil) == 0 {
		return fmt.Errorf("tidak ada data")
	}

	const lebar, tinggi = 1300, 520
	hitam := color.RGBA{30, 30, 30, 255}
	abu := color.RGBA{222, 222, 222, 255}
	warnaIter := color.RGBA{42, 157, 143, 255}
	warnaRek := color.RGBA{231, 111, 81, 255}

	// cari nilai terbesar untuk menentukan skala sumbu
	for _, h := range hasil {
		iter, rek := ambilWaktu(h, kasus)
		maksY = math.Max(maksY, math.Max(iter, rek))
		maksN = math.Max(maksN, float64(h.N))
	}
	langkahY := langkahBagus(maksY*1.1, 5)
	batasY := math.Ceil(maksY*1.1/langkahY) * langkahY
	langkahX := langkahBagus(maksN, 5)
	if langkahX < 1 {
		langkahX = 1
	}
	batasX := math.Ceil(maksN/langkahX) * langkahX

	// area gambar grafik (kotak tempat garis digambar)
	x0, y0 := 90.0, 80.0
	x1, y1 := float64(lebar)-40.0, float64(tinggi)-125.0
	petaX := func(n float64) float64 { return x0 + n/batasX*(x1-x0) }
	petaY := func(v float64) float64 { return y1 - v/batasY*(y1-y0) }

	c := kanvasBaru(lebar, tinggi, 3)

	// judul dan satuan
	c.teks((float64(lebar)-lebarTeks(judul, 2))/2, 18, judul, 2, hitam)
	c.teks(x0, y0-28, "WAKTU (NS)", 2, hitam)

	// garis kisi dan angka sumbu Y
	for i = 0; float64(i)*langkahY <= batasY+1e-9; i++ {
		v := float64(i) * langkahY
		y := petaY(v)
		c.kotak(x0, y-0.5, x1, y+0.5, abu)
		lab := labelAngka(v, langkahY)
		c.teks(x0-10-lebarTeks(lab, 2), y-7, lab, 2, hitam)
	}
	// garis kisi dan angka sumbu X
	for i = 0; float64(i)*langkahX <= batasX+1e-9; i++ {
		v := float64(i) * langkahX
		x := petaX(v)
		c.kotak(x-0.5, y0, x+0.5, y1, abu)
		lab := labelAngka(v, langkahX)
		c.teks(x-lebarTeks(lab, 2)/2, y1+12, lab, 2, hitam)
	}

	// sumbu
	c.garis(x0, y0, x0, y1, 2, hitam)
	c.garis(x0, y1, x1, y1, 2, hitam)

	// dua garis data
	for i = 1; i < len(hasil); i++ {
		a1, b1 := ambilWaktu(hasil[i-1], kasus)
		a2, b2 := ambilWaktu(hasil[i], kasus)
		xa, xb := petaX(float64(hasil[i-1].N)), petaX(float64(hasil[i].N))
		c.garis(xa, petaY(b1), xb, petaY(b2), 3, warnaRek)
		c.garis(xa, petaY(a1), xb, petaY(a2), 3, warnaIter)
	}
	// penanda di tiap titik ukur
	for _, h := range hasil {
		iter, rek := ambilWaktu(h, kasus)
		c.titik(petaX(float64(h.N)), petaY(rek), 4, warnaRek)
		c.titik(petaX(float64(h.N)), petaY(iter), 4, warnaIter)
	}

	// judul sumbu X
	sumbuX := "INPUT SIZE (N)"
	c.teks((x0+x1)/2-lebarTeks(sumbuX, 2)/2, y1+45, sumbuX, 2, hitam)

	// legenda di tengah bawah
	t1, t2 := "ITERATIF", "REKURSIF"
	total := 30 + 8 + lebarTeks(t1, 2) + 40 + 30 + 8 + lebarTeks(t2, 2)
	lx := (float64(lebar) - total) / 2
	ly := y1 + 88
	c.garis(lx, ly+7, lx+30, ly+7, 3, warnaIter)
	c.teks(lx+38, ly, t1, 2, hitam)
	lx = lx + 38 + lebarTeks(t1, 2) + 40
	c.garis(lx, ly+7, lx+30, ly+7, 3, warnaRek)
	c.teks(lx+38, ly, t2, 2, hitam)

	// simpan ke file PNG
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.kecilkan())
}

// SimpanSemuaGrafik membuat 3 file PNG: best, average, worst
func SimpanSemuaGrafik(hasil []HasilUkur) {
	judul := []string{
		"BEST CASE: CARI 1 ORDER, TARGET DI TENGAH DATA",
		"AVERAGE CASE: CARI 1 ORDER, TARGET ACAK DI DATA",
		"WORST CASE: CARI 1 ORDER, TARGET TIDAK ADA",
	}
	nama := []string{"grafik_best.png", "grafik_average.png", "grafik_worst.png"}

	fmt.Println()
	for i := 0; i < 3; i++ {
		err := SimpanGrafikPNG(nama[i], judul[i], hasil, i+1)
		if err != nil {
			fmt.Println("gagal simpan", nama[i], ":", err)
		} else {
			fmt.Println("Grafik disimpan ke", nama[i])
		}
	}
}
