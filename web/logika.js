// ===== logika.js =====
// Semua perhitungan dan algoritma (tanpa urusan tampilan).
// Isinya port dari kode Go: data.go, jarak.go, sort.go, search.go, benchmark.go.
// Aturan dosen: dilarang memakai library algoritma, jadi Array.sort dan pencarian
// bawaan JavaScript TIDAK dipakai. Pengurutan dan pencarian ditulis sendiri di bawah.

// ---------- 1. Data: bersihkan koordinat ----------

// bersihkanDigit membuang semua titik dan tanda minus dari teks koordinat
function bersihkanDigit(teks) {
  return teks.replace(/\./g, "").replace(/-/g, "");
}

// sisipTitik menyisipkan titik desimal setelah n digit pertama, lalu jadikan angka
function sisipTitik(digit, n) {
  const hasil = parseFloat(digit.slice(0, n) + "." + digit.slice(n));
  if (isNaN(hasil)) {
    return 0;
  }
  return hasil;
}

// ubahLongitude: titik desimal disisipkan setelah 2 digit pertama
function ubahLongitude(teks) {
  const digit = bersihkanDigit(teks);
  if (digit.length < 3) {
    return 0;
  }
  return sisipTitik(digit, 2);
}

// ubahLatitude: coba 2 digit pertama dulu, kalau hasilnya > 38 pakai 1 digit
function ubahLatitude(teks) {
  const digit = bersihkanDigit(teks);
  if (digit.length < 3) {
    return 0;
  }
  let hasil = sisipTitik(digit, 2);
  if (hasil > 38) {
    hasil = sisipTitik(digit, 1);
  }
  return hasil;
}

// buatDaftarOrder mengubah isi CSV menjadi daftar order valid dan daftar yang dibuang
function buatDaftarOrder(teksCSV) {
  const baris = teksCSV.replace(/\r/g, "").split("\n");
  const valid = [];
  const dibuang = [];

  for (let i = 1; i < baris.length; i++) { // mulai dari 1 supaya header dilewati
    if (baris[i].trim() === "") {
      continue; // baris kosong bukan data
    }
    const kolom = baris[i].split(",");
    if (kolom.length < 12) {
      dibuang.push({ id: "?", lat1: "", lon1: "", lat2: "", lon2: "", alasan: "kolom kurang dari 12" });
      continue;
    }

    const o = {
      id: kolom[1],
      latResto: ubahLatitude(kolom[8]),
      lonResto: ubahLongitude(kolom[9]),
      latTuju: ubahLatitude(kolom[10]),
      lonTuju: ubahLongitude(kolom[11]),
      latRestoAsli: kolom[8],
      lonRestoAsli: kolom[9],
      jarak: 0,
    };

    if (o.latResto !== 0 && o.lonResto !== 0 && o.latTuju !== 0 && o.lonTuju !== 0) {
      valid.push(o);
    } else {
      dibuang.push({
        id: kolom[1], lat1: kolom[8], lon1: kolom[9], lat2: kolom[10], lon2: kolom[11],
        alasan: "koordinat 0 (data kosong)",
      });
    }
  }
  return { valid: valid, dibuang: dibuang };
}

// ---------- 2. Jarak (Haversine) ----------

const RADIUS_BUMI = 6371.0; // km

function keRadian(derajat) {
  return derajat * Math.PI / 180;
}

// haversine menghitung jarak garis lurus (km) antara dua koordinat
function haversine(lat1, lon1, lat2, lon2) {
  const dLat = keRadian(lat2 - lat1);
  const dLon = keRadian(lon2 - lon1);
  const a = Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(keRadian(lat1)) * Math.cos(keRadian(lat2)) *
    Math.sin(dLon / 2) * Math.sin(dLon / 2);
  const c = 2 * Math.asin(Math.sqrt(a));
  return RADIUS_BUMI * c;
}

// isiJarak menghitung jarak tiap order lalu menyimpannya di properti jarak
function isiJarak(daftar) {
  for (let i = 0; i < daftar.length; i++) {
    daftar[i].jarak = haversine(daftar[i].latResto, daftar[i].lonResto,
      daftar[i].latTuju, daftar[i].lonTuju);
  }
}

// ---------- 3. Merge sort (buatan sendiri) ----------

// mergeSort mengurutkan T dari indeks left sampai right (berdasarkan jarak)
function mergeSort(T, left, right) {
  if (left < right) {
    const mid = Math.floor((left + right) / 2);
    mergeSort(T, left, mid);      // 1. urutkan bagian kiri
    mergeSort(T, mid + 1, right); // 2. urutkan bagian kanan
    gabung(T, left, mid, right);  // 3. gabungkan
  }
}

// gabung menyatukan bagian kiri dan kanan yang sudah urut
function gabung(T, left, mid, right) {
  const temp = new Array(right - left + 1);
  let i = left;
  let j = mid + 1;
  let k = 0;

  while (i <= mid && j <= right) { // ambil yang lebih kecil
    if (T[i].jarak <= T[j].jarak) {
      temp[k] = T[i];
      i++;
    } else {
      temp[k] = T[j];
      j++;
    }
    k++;
  }
  while (i <= mid) { // sisa kiri
    temp[k] = T[i];
    i++;
    k++;
  }
  while (j <= right) { // sisa kanan
    temp[k] = T[j];
    j++;
    k++;
  }
  for (k = 0; k < temp.length; k++) { // salin balik
    T[left + k] = temp[k];
  }
}

// sudahUrut mengecek apakah data sudah urut naik berdasarkan jarak
function sudahUrut(T) {
  for (let i = 1; i < T.length; i++) {
    if (T[i].jarak < T[i - 1].jarak) {
      return false;
    }
  }
  return true;
}

// dataUrut mengambil n order pertama (salinan), lalu mengurutkannya
function dataUrut(daftar, n) {
  const T = daftar.slice(0, n);
  mergeSort(T, 0, n - 1);
  return T;
}

// ambilJarak membuat daftar angka jarak saja dari daftar order
function ambilJarak(T) {
  const a = new Float64Array(T.length);
  for (let i = 0; i < T.length; i++) {
    a[i] = T[i].jarak;
  }
  return a;
}

// ---------- 4. Binary search (buatan sendiri) ----------
// a = daftar jarak yang sudah urut naik. Daerah cari berbentuk [low, high).

// batasBawahIter: indeks pertama yang nilainya >= x (iteratif)
function batasBawahIter(a, x) {
  let low = 0;
  let high = a.length;
  while (low < high) {
    const mid = Math.floor((low + high) / 2);
    if (a[mid] < x) {
      low = mid + 1; // buang bagian kiri
    } else {
      high = mid;    // buang bagian kanan
    }
  }
  return low;
}

// batasAtasIter: indeks pertama yang nilainya > x (iteratif)
function batasAtasIter(a, x) {
  let low = 0;
  let high = a.length;
  while (low < high) {
    const mid = Math.floor((low + high) / 2);
    if (a[mid] <= x) {
      low = mid + 1;
    } else {
      high = mid;
    }
  }
  return low;
}

// batasBawahRek: sama seperti batasBawahIter, tetapi rekursif
function batasBawahRek(a, x, low, high) {
  if (low >= high) { // basis: daerah cari habis
    return low;
  }
  const mid = Math.floor((low + high) / 2);
  if (a[mid] < x) {
    return batasBawahRek(a, x, mid + 1, high);
  }
  return batasBawahRek(a, x, low, mid);
}

// batasAtasRek: sama seperti batasAtasIter, tetapi rekursif
function batasAtasRek(a, x, low, high) {
  if (low >= high) {
    return low;
  }
  const mid = Math.floor((low + high) / 2);
  if (a[mid] <= x) {
    return batasAtasRek(a, x, mid + 1, high);
  }
  return batasAtasRek(a, x, low, mid);
}

// cariIter dan cariRek mengembalikan [awal, akhir): semua jarak di antara min dan max
function cariIter(a, min, max) {
  return [batasBawahIter(a, min), batasAtasIter(a, max)];
}

function cariRek(a, min, max) {
  return [batasBawahRek(a, min, 0, a.length), batasAtasRek(a, max, 0, a.length)];
}

// ---------- 5. Benchmark (best / average / worst berdasarkan rentang) ----------

// Pengukuran berjalan minimal WAKTU_MINIMAL_MS per percobaan, lalu diambil yang tercepat
const WAKTU_MINIMAL_MS = 30;
const PERCOBAAN = 3;
const JUMLAH_TARGET = 1024; // banyaknya rentang yang dipakai bergantian (harus pangkat 2)
const MASK = JUMLAH_TARGET - 1;
const BLOK = 10240;         // kelipatan JUMLAH_TARGET
let sink = 0;               // mencegah hasil pencarian dibuang oleh optimasi

// pembungkus: kedua algoritma dibuat berbentuk (a, min, max) -> angka
function rentangIter(a, x, y) {
  return batasBawahIter(a, x) + batasAtasIter(a, y);
}

function rentangRek(a, x, y) {
  return batasBawahRek(a, x, 0, a.length) + batasAtasRek(a, y, 0, a.length);
}

// buatAcak membuat pengacak dengan seed tetap supaya hasil bisa diulang
function buatAcak(seed) {
  let s = seed >>> 0;
  return function () {
    s = (s + 0x6D2B79F5) >>> 0;
    let t = s;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

// siapkanRentang membuat pasangan min dan max untuk satu kasus:
// 0 = best (rentang sempit di tengah), 1 = average (rentang acak), 2 = worst (seluruh data)
function siapkanRentang(a, kasus, acak) {
  const bawah = new Float64Array(JUMLAH_TARGET);
  const atas = new Float64Array(JUMLAH_TARGET);

  for (let i = 0; i < JUMLAH_TARGET; i++) {
    let p;
    let q;
    if (kasus === 0) {
      p = Math.floor((a.length - 1) / 2);
      q = p;
    } else if (kasus === 1) {
      p = Math.floor(acak() * a.length);
      q = Math.floor(acak() * a.length);
      if (p > q) {
        const tmp = p;
        p = q;
        q = tmp;
      }
    } else {
      p = 0;
      q = a.length - 1;
    }
    bawah[i] = a[p];
    atas[i] = a[q];
  }
  return [bawah, atas];
}

// ukur menghitung waktu rata-rata satu pencarian (ns); diambil yang tercepat dari beberapa percobaan
function ukur(cari, a, xs, ys) {
  let terbaik = Infinity;
  for (let p = 0; p < PERCOBAAN; p++) {
    let total = 0;
    const mulai = performance.now();
    let sekarang = mulai;
    while (sekarang - mulai < WAKTU_MINIMAL_MS) {
      for (let i = 0; i < BLOK; i++) {
        sink += cari(a, xs[i & MASK], ys[i & MASK]);
      }
      total += BLOK;
      sekarang = performance.now();
    }
    const waktu = (sekarang - mulai) * 1e6 / total; // milidetik -> nanodetik per pencarian
    if (waktu < terbaik) {
      terbaik = waktu;
    }
  }
  return terbaik;
}

// ukurRentang mengukur waktu satu pencarian rentang pilihan user (menu Cari Order)
// pilih: 1 = iteratif, 2 = rekursif
function ukurRentang(a, min, max, pilih) {
  const xs = new Float64Array(JUMLAH_TARGET).fill(min);
  const ys = new Float64Array(JUMLAH_TARGET).fill(max);
  return ukur(pilih === 2 ? rentangRek : rentangIter, a, xs, ys);
}

// benchmarkSatu mengukur best, average, worst untuk satu ukuran input n
// hasil: { n, iter: [best, average, worst], rek: [best, average, worst] } dalam ns
function benchmarkSatu(daftar, n, acak) {
  const a = ambilJarak(dataUrut(daftar, n));
  const h = { n: n, iter: [0, 0, 0], rek: [0, 0, 0] };

  for (let kasus = 0; kasus < 3; kasus++) {
    const r = siapkanRentang(a, kasus, acak);
    h.iter[kasus] = ukur(rentangIter, a, r[0], r[1]);
    h.rek[kasus] = ukur(rentangRek, a, r[0], r[1]);
  }
  return h;
}

// ambilWaktu memilih [iteratif, rekursif] sesuai kasus: 1 = best, 2 = average, 3 = worst
function ambilWaktu(h, kasus) {
  return [h.iter[kasus - 1], h.rek[kasus - 1]];
}

// buatDaftarUkuran menyusun daftar ukuran input sampai n maksimum
function buatDaftarUkuran(nMaks) {
  const ukuran = [];
  const tetap = [1, 10, 20, 50, 100, 200, 500, 1000, 2000, 5000];
  for (let i = 0; i < tetap.length; i++) {
    if (tetap[i] < nMaks) {
      ukuran.push(tetap[i]);
    }
  }
  ukuran.push(nMaks);
  return ukuran;
}