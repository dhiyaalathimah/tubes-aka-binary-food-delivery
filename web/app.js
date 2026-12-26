// ===== app.js =====
// Tampilan dan interaksi halaman. Semua perhitungan ada di logika.js.

let semuaOrder = []; // order valid sesuai urutan di CSV (belum diurutkan)
let dibuang = [];    // baris yang tidak dipakai
let totalData = 0;
let grafikAktif = []; // grafik yang sedang tampil (dihapus dulu saat pengukuran ulang)
let hasilTerakhir = [];

// ---------- fungsi bantu ----------

function $(id) {
  return document.getElementById(id);
}

function fmt(angka) {
  return angka.toLocaleString("id-ID");
}

// tabel membuat tabel HTML dari judul kolom dan baris data
function tabel(judulKolom, barisData) {
  let h = '<div class="table-responsive"><table class="table table-sm table-striped align-middle"><thead><tr>';
  for (let i = 0; i < judulKolom.length; i++) {
    h += "<th>" + judulKolom[i] + "</th>";
  }
  h += "</tr></thead><tbody>";
  for (let i = 0; i < barisData.length; i++) {
    h += "<tr>";
    for (let j = 0; j < barisData[i].length; j++) {
      h += "<td>" + barisData[i][j] + "</td>";
    }
    h += "</tr>";
  }
  return h + "</tbody></table></div>";
}

// kartuAngka membuat kotak angka besar
function kartuAngka(label, nilai) {
  return '<div class="col-md-4"><div class="card kartu-angka"><div class="card-body">' +
    '<div class="text-secondary small">' + label + '</div>' +
    '<div class="angka">' + nilai + "</div></div></div></div>";
}

function peringatan(idTujuan, pesan) {
  $(idTujuan).innerHTML = '<div class="alert alert-warning mb-0">' + pesan + "</div>";
}

// bacaDesimal membaca angka dari teks; koma dan titik sama-sama boleh (seperti di terminal)
function bacaDesimal(teks) {
  const t = teks.trim().replace(",", ".");
  if (t === "") {
    return NaN;
  }
  return Number(t);
}

// ---------- memuat data ----------

async function muatData() {
  try {
    const res = await fetch("Data/Food_Time_new.csv");
    if (!res.ok) {
      throw new Error("kode " + res.status);
    }
    const hasil = buatDaftarOrder(await res.text());
    semuaOrder = hasil.valid;
    dibuang = hasil.dibuang;
    totalData = semuaOrder.length + dibuang.length;
    if (semuaOrder.length === 0) {
      throw new Error("tidak ada data valid");
    }
    isiJarak(semuaOrder);

    $("status").classList.add("d-none");
    tampilkanLaporan();
    siapkanForm();
  } catch (e) {
    $("status").className = "alert alert-danger";
    $("status").textContent = "Gagal membaca data: " + e.message +
      ". Pastikan halaman dibuka lewat Live Server dan file data/Food_Time_new.csv ada.";
  }
}

function siapkanForm() {
  const maks = semuaOrder.length;
  $("cari-n").max = maks;
  $("cari-n-info").textContent = "(1-" + fmt(maks) + ")";
  $("bench-n").max = maks;
  $("bench-n").value = maks;
  $("bench-n-info").textContent = "(1-" + fmt(maks) + ")";

  $("btn-cari").disabled = false;
  $("btn-bench").disabled = false;
  $("btn-cari").addEventListener("click", jalankanCari);
  $("btn-bench").addEventListener("click", jalankanBenchmark);
  $("btn-csv").addEventListener("click", unduhCSV);
}

// ---------- menu 1: laporan data ----------

function tampilkanLaporan() {
  const urut = dataUrut(semuaOrder, semuaOrder.length);
  let terkecil = urut[0].jarak;
  let terbesar = urut[0].jarak;
  let total = 0;
  for (let i = 0; i < urut.length; i++) {
    if (urut[i].jarak < terkecil) {
      terkecil = urut[i].jarak;
    }
    if (urut[i].jarak > terbesar) {
      terbesar = urut[i].jarak;
    }
    total += urut[i].jarak;
  }

  let h = '<div class="row g-3 mb-4">' +
    kartuAngka("Total baris data", fmt(totalData)) +
    kartuAngka("Valid (dipakai)", fmt(semuaOrder.length)) +
    kartuAngka("Dibuang", fmt(dibuang.length)) + "</div>";

  // contoh baris yang dibuang
  let baris = [];
  for (let i = 0; i < 5 && i < dibuang.length; i++) {
    const d = dibuang[i];
    baris.push([d.id, d.lat1, d.lon1, d.lat2, d.lon2, d.alasan]);
  }
  h += '<h3 class="h6 mt-4">Contoh 5 baris yang dibuang</h3>' +
    tabel(["ID", "Rest Lat", "Rest Lon", "Tuju Lat", "Tuju Lon", "Alasan"], baris);

  // contoh order valid: teks asli dan hasil perbaikan
  baris = [];
  for (let i = 0; i < 5 && i < semuaOrder.length; i++) {
    const o = semuaOrder[i];
    baris.push([o.id, o.latRestoAsli, o.latResto.toFixed(6), o.lonRestoAsli,
      o.lonResto.toFixed(6), o.latTuju.toFixed(6), o.lonTuju.toFixed(6)]);
  }
  h += '<h3 class="h6 mt-4">Contoh 5 order yang lolos (asli &rarr; hasil perbaikan)</h3>' +
    tabel(["ID", "RestLat asli", "RestLat", "RestLon asli", "RestLon", "TujuLat", "TujuLon"], baris);

  // statistik jarak
  h += '<h3 class="h6 mt-4">Statistik jarak (Haversine)</h3><div class="row g-3 mb-4">' +
    kartuAngka("Terkecil", terkecil.toFixed(3) + " km") +
    kartuAngka("Terbesar", terbesar.toFixed(3) + " km") +
    kartuAngka("Rata-rata", (total / urut.length).toFixed(2) + " km") + "</div>";

  // hasil pengurutan
  const dekat = [];
  const jauh = [];
  for (let i = 0; i < 5 && i < urut.length; i++) {
    dekat.push([urut[i].id, urut[i].jarak.toFixed(3) + " km"]);
    jauh.push([urut[urut.length - 1 - i].id, urut[urut.length - 1 - i].jarak.toFixed(3) + " km"]);
  }
  h += '<h3 class="h6 mt-4">Hasil pengurutan (merge sort)</h3>' +
    '<p>Jumlah data: <strong>' + fmt(urut.length) + "</strong> &middot; Sudah urut? <strong>" +
    (sudahUrut(urut) ? "Ya" : "Tidak") + "</strong></p>" +
    '<div class="row"><div class="col-md-6"><div class="small text-secondary">5 order terdekat</div>' +
    tabel(["ID", "Jarak"], dekat) + '</div><div class="col-md-6"><div class="small text-secondary">5 order terjauh</div>' +
    tabel(["ID", "Jarak"], jauh) + "</div></div>";

  $("isi-laporan").innerHTML = h;
}

// ---------- menu 2: cari order ----------

const AWAL_TAMPIL = 20;   // jumlah order yang langsung tampil
const LANGKAH_LIHAT = 50; // tambahan order setiap klik "Lihat lagi"
let tampilCari = { T: [], awal: 0, akhir: 0, tampil: 0 };

// barisCari membuat baris tabel untuk order dari indeks "dari" sampai sebelum "sampai"
function barisCari(dari, sampai) {
  let h = "";
  for (let i = dari; i < sampai; i++) {
    h += "<tr><td>" + (i - tampilCari.awal + 1) + "</td><td>" + tampilCari.T[i].id +
      "</td><td>" + tampilCari.T[i].jarak.toFixed(2) + " km</td></tr>";
  }
  return h;
}

// perbaruiInfoCari memperbarui tulisan jumlah dan tombol sesuai banyaknya baris yang tampil
function perbaruiInfoCari() {
  const total = tampilCari.akhir - tampilCari.awal;
  const sisa = total - tampilCari.tampil;
  $("info-tampil").textContent = "Menampilkan " + fmt(tampilCari.tampil) + " dari " + fmt(total) + " order";
  $("btn-lagi").textContent = "Lihat " + fmt(Math.min(LANGKAH_LIHAT, sisa)) + " lagi";
  $("btn-lagi").classList.toggle("d-none", sisa <= 0);
  $("btn-semua").classList.toggle("d-none", sisa <= 0);
}

// lihatLagi menambah baris tabel sebanyak "jumlah" (Infinity = semuanya)
function lihatLagi(jumlah) {
  const dari = tampilCari.awal + tampilCari.tampil;
  const sampai = Math.min(dari + jumlah, tampilCari.akhir);
  $("isi-tabel-cari").insertAdjacentHTML("beforeend", barisCari(dari, sampai));
  tampilCari.tampil = sampai - tampilCari.awal;
  perbaruiInfoCari();
}

function jalankanCari() {
  const pilih = parseInt($("cari-algo").value, 10);
  const n = parseInt($("cari-n").value, 10);
  const min = bacaDesimal($("cari-min").value);
  const max = bacaDesimal($("cari-max").value);

  if (isNaN(n) || n < 1 || n > semuaOrder.length) {
    peringatan("hasil-cari", "Input size harus angka 1 sampai " + fmt(semuaOrder.length) + ".");
    return;
  }
  if (isNaN(min) || min < 0 || min > 100000) {
    peringatan("hasil-cari", "Jarak minimum harus angka 0 sampai 100000.");
    return;
  }
  if (isNaN(max) || max < min || max > 100000) {
    peringatan("hasil-cari", "Jarak maksimum harus angka " + min + " sampai 100000.");
    return;
  }

  const T = dataUrut(semuaOrder, n);
  const a = ambilJarak(T);
  const hasil = pilih === 1 ? cariIter(a, min, max) : cariRek(a, min, max);
  const awal = hasil[0];
  const akhir = hasil[1];
  const total = akhir - awal;
  const waktu = ukurRentang(a, min, max, pilih);

  tampilCari = { T: T, awal: awal, akhir: akhir, tampil: 0 };

  let h = '<div class="card kartu"><div class="card-body">' +
    '<h3 class="h5">Ditemukan <strong>' + fmt(total) + "</strong> order pada rentang " +
    min.toFixed(2) + " - " + max.toFixed(2) + " km</h3>" +
    '<p class="text-secondary">Algoritma ' + (pilih === 1 ? "iteratif" : "rekursif") +
    ", input size " + fmt(n) + " order</p>";

  if (total === 0) {
    h += '<p class="text-secondary">Tidak ada order pada rentang ini.</p>';
  } else {
    h += '<div class="tabel-gulir"><table class="table table-sm table-striped align-middle mb-0">' +
      "<thead><tr><th>No</th><th>ID</th><th>Jarak</th></tr></thead>" +
      '<tbody id="isi-tabel-cari"></tbody></table></div>' +
      '<div class="d-flex flex-wrap align-items-center gap-2 mt-3">' +
      '<span id="info-tampil" class="text-secondary me-auto"></span>' +
      '<button id="btn-lagi" class="btn btn-sm btn-tema" type="button"></button>' +
      '<button id="btn-semua" class="btn btn-sm btn-outline-tema" type="button">Tampilkan semua</button></div>';
  }

  h += '<div class="alert alert-info mt-3 mb-0">Waktu pencarian: <strong>' + waktu.toFixed(1) +
    " ns</strong> (rata-rata satu pencarian, data " + fmt(n) + " order)</div></div></div>";
  $("hasil-cari").innerHTML = h;

  if (total > 0) {
    $("btn-lagi").addEventListener("click", function () {
      lihatLagi(LANGKAH_LIHAT);
    });
    $("btn-semua").addEventListener("click", function () {
      lihatLagi(Infinity);
    });
    lihatLagi(AWAL_TAMPIL);
  }
}

// ---------- menu 3: bandingkan waktu ----------

function jeda(ms) {
  return new Promise(function (selesai) {
    setTimeout(selesai, ms);
  });
}

async function jalankanBenchmark() {
  const n = parseInt($("bench-n").value, 10);
  if (isNaN(n) || n < 1 || n > semuaOrder.length) {
    peringatan("hasil-bench", "Input size maksimum harus angka 1 sampai " + fmt(semuaOrder.length) + ".");
    return;
  }

  const ukuran = buatDaftarUkuran(n);
  const acak = buatAcak(42); // seed tetap supaya rentang acaknya sama tiap pengukuran
  const hasil = [];

  $("btn-bench").disabled = true;
  $("btn-csv").disabled = true;
  $("hasil-bench").innerHTML = "";
  $("bench-progress").classList.remove("d-none");

  for (let i = 0; i < ukuran.length; i++) {
    const persen = Math.round(i / ukuran.length * 100);
    $("bench-bar").style.width = persen + "%";
    $("bench-bar").textContent = "Mengukur n = " + fmt(ukuran[i]) + " (" + persen + "%)";
    await jeda(50); // beri waktu browser menggambar progress
    hasil.push(benchmarkSatu(semuaOrder, ukuran[i], acak));
  }

  $("bench-bar").style.width = "100%";
  $("bench-bar").textContent = "Selesai (100%)";
  hasilTerakhir = hasil;
  tampilkanBenchmark(hasil);
  $("btn-bench").disabled = false;
  $("btn-csv").disabled = false;
}

function tampilkanBenchmark(hasil) {
  const judul = ["BEST CASE (rentang sempit di tengah data)", "AVERAGE CASE (rentang acak)", "WORST CASE (rentang seluruh data)"];
  const nama = ["best", "average", "worst"];

  for (let i = 0; i < grafikAktif.length; i++) {
    grafikAktif[i].destroy();
  }
  grafikAktif = [];

  let h = "";
  for (let kasus = 1; kasus <= 3; kasus++) {
    const baris = [];
    for (let i = 0; i < hasil.length; i++) {
      const w = ambilWaktu(hasil[i], kasus);
      let rasio = 0;
      if (w[0] > 0) {
        rasio = w[1] / w[0];
      }
      baris.push([fmt(hasil[i].n), w[0].toFixed(2), w[1].toFixed(2), rasio.toFixed(2)]);
    }

    h += '<div class="card kartu mb-4"><div class="card-body"><h3 class="h6 mb-3">' + judul[kasus - 1] + "</h3>" +
      '<div class="row g-3"><div class="col-lg-5">' +
      tabel(["n", "Iteratif (ns)", "Rekursif (ns)", "Rek/Iter"], baris) +
      '</div><div class="col-lg-7"><div class="tinggi-grafik"><canvas id="grafik-' + nama[kasus - 1] + '"></canvas></div>' +
      '<div class="text-end mt-2"><a id="png-' + nama[kasus - 1] + '" class="btn btn-sm btn-outline-secondary" download="grafik_' +
      nama[kasus - 1] + '.png">Simpan PNG</a></div></div></div></div></div>';
  }
  $("hasil-bench").innerHTML = h;

  for (let kasus = 1; kasus <= 3; kasus++) {
    buatGrafik(nama[kasus - 1], judul[kasus - 1], hasil, kasus);
  }
}

// latarPutih mewarnai latar grafik putih supaya hasil PNG tidak transparan
const latarPutih = {
  id: "latarPutih",
  beforeDraw: function (chart) {
    const c = chart.ctx;
    c.save();
    c.globalCompositeOperation = "destination-over";
    c.fillStyle = "#ffffff";
    c.fillRect(0, 0, chart.width, chart.height);
    c.restore();
  },
};

function buatGrafik(nama, judul, hasil, kasus) {
  const dataIter = [];
  const dataRek = [];
  for (let i = 0; i < hasil.length; i++) {
    const w = ambilWaktu(hasil[i], kasus);
    dataIter.push({ x: hasil[i].n, y: w[0] });
    dataRek.push({ x: hasil[i].n, y: w[1] });
  }

  const grafik = new Chart($("grafik-" + nama), {
    type: "line",
    data: {
      datasets: [
        { label: "Iteratif", data: dataIter, borderColor: "#3b5bdb", backgroundColor: "#3b5bdb", pointRadius: 3 },
        { label: "Rekursif", data: dataRek, borderColor: "#f59f00", backgroundColor: "#f59f00", pointRadius: 3 },
      ],
    },
    options: {
      animation: false,
      responsive: true,
      maintainAspectRatio: false,
      plugins: { title: { display: true, text: judul } },
      scales: {
        x: { type: "linear", min: 0, title: { display: true, text: "Input size (n)" } },
        y: { beginAtZero: true, title: { display: true, text: "Waktu (ns)" } },
      },
    },
    plugins: [latarPutih],
  });
  grafikAktif.push(grafik);
  $("png-" + nama).href = grafik.toBase64Image();
}

// unduhCSV menyimpan hasil pengukuran terakhir (format sama dengan versi Go)
function unduhCSV() {
  let teks = "n,best_iter_ns,best_rek_ns,avg_iter_ns,avg_rek_ns,worst_iter_ns,worst_rek_ns\n";
  for (let i = 0; i < hasilTerakhir.length; i++) {
    const h = hasilTerakhir[i];
    teks += h.n + "," + h.iter[0].toFixed(2) + "," + h.rek[0].toFixed(2) + "," +
      h.iter[1].toFixed(2) + "," + h.rek[1].toFixed(2) + "," +
      h.iter[2].toFixed(2) + "," + h.rek[2].toFixed(2) + "\n";
  }
  const berkas = new Blob([teks], { type: "text/csv" });
  const tautan = document.createElement("a");
  tautan.href = URL.createObjectURL(berkas);
  tautan.download = "hasil_benchmark_web.csv";
  tautan.click();
  URL.revokeObjectURL(tautan.href);
}

// buka menampilkan satu halaman dan menyembunyikan yang lain
function buka(id) {
  document.querySelectorAll(".halaman").forEach(function (el) {
    el.classList.toggle("d-none", el.id !== id);
  });
}
muatData();