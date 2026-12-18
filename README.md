# 🅿️ Sistem Parkir Kendaraan (Go)

Program parkir berbasis terminal (CLI) yang ditulis dengan **Go** dan **hanya menggunakan library `fmt`**.
Program mencatat kendaraan masuk/keluar, menghitung biaya parkir, memproses pembayaran beserta kembalian,
dan membuat laporan pendapatan. Pseudocode lengkap ada di bagian bawah file [`parkiran.go`](parkiran.go).

---

## ✨ Fitur

| No | Menu | Keterangan |
|----|------|------------|
| 1 | **Kendaraan Masuk** | Validasi plat → cek duplikat → cek slot penuh → alokasikan slot kosong pertama → cetak tiket |
| 2 | **Kendaraan Keluar** | Cari plat → hitung durasi & biaya → proses bayar & kembalian → kosongkan slot → cetak struk |
| 3 | **Daftar Kendaraan Parkir** | Tabel kendaraan yang sedang parkir (urut Motor lalu Mobil, per nomor slot) |
| 4 | **Slot Tersedia** | Jumlah slot kosong/terisi per jenis + daftar nomor slot yang kosong |
| 5 | **Cari Kendaraan** | Cari kendaraan berdasarkan plat (jenis, slot, jam masuk) |
| 6 | **Laporan Pendapatan** | Total pendapatan, jumlah motor & mobil, pendapatan per jenis, rata-rata durasi |
| 0 | **Keluar** | Menutup program |

---

## 📋 Aturan Parkir

### Kapasitas slot

| Jenis | Kapasitas | Kode slot |
|-------|-----------|-----------|
| Motor | 20 slot | `M-01` s/d `M-20` |
| Mobil | 10 slot | `C-01` s/d `C-10` |

### Tarif

| Jenis | Jam pertama | Per jam berikutnya |
|-------|-------------|--------------------|
| Motor | Rp2.000 | Rp1.000 |
| Mobil | Rp5.000 | Rp3.000 |

- Durasi **dibulatkan ke atas** ke jam penuh, minimal 1 jam (contoh: 3 jam 20 menit → 4 jam).
- Rumus: `biaya = tarif_awal + (jam - 1) × tarif_lanjut`

### Format plat nomor

Format plat Indonesia: **1–2 huruf, 1–4 angka, 1–3 huruf**, contoh `B 1234 ABC`.
Input otomatis dirapikan, jadi `b1234abc` atau ` B  1234 abc ` akan disimpan sebagai `B 1234 ABC`.

### Waktu

- Karena hanya memakai `fmt` (tanpa package `time`), **jam masuk dan jam keluar diinput manual** dengan format `HH:MM`.
- Jika jam keluar lebih kecil dari jam masuk, dianggap **lewat tengah malam** (contoh: 23:30 → 01:10 = 1 jam 40 menit).
  Karena itu durasi parkir maksimal kurang dari 24 jam.

### Pembayaran

- Nominal boleh ditulis `10000` atau `10.000`.
- Jika uang kurang, program menampilkan kekurangannya dan meminta input ulang.
- Ketik `0` untuk membatalkan transaksi (kendaraan tetap parkir).

---

## 🚀 Cara Menjalankan

**Syarat:** [Go](https://go.dev/dl/) sudah terinstal.

```bash
git clone https://github.com/ahmadhasbimaulana/parkiran.git
cd parkiran
go run parkiran.go
```

Atau build menjadi file program:

```bash
go build -o parkiran.exe parkiran.go
./parkiran.exe
```

---

## 🖥️ Contoh Penggunaan

**Kendaraan masuk**

```
=== KENDARAAN MASUK ===
Plat nomor (contoh B 1234 ABC): b1234abc
Jenis kendaraan (1 = Motor, 2 = Mobil): 1
Jam masuk (HH:MM): 08:00
------------------------------------------------------------
                    TIKET PARKIR
------------------------------------------------------------
Plat      : B 1234 ABC
Jenis     : Motor
Slot      : M-01
Jam masuk : 08:00
------------------------------------------------------------
```

**Kendaraan keluar**

```
=== KENDARAAN KELUAR ===
Plat nomor: B 1234 ABC
Jam keluar (HH:MM): 11:20
------------------------------------------------------------
                      TAGIHAN
------------------------------------------------------------
Plat        : B 1234 ABC (Motor)
Slot        : M-01
Jam masuk   : 08:00
Jam keluar  : 11:20
Durasi      : 3j 20m (dibulatkan 4 jam)
Total biaya : Rp5.000
------------------------------------------------------------
Uang dibayar (0 = batal): 3000
[!] Uang kurang Rp2.000.
Uang dibayar (0 = batal): 10000
------------------------------------------------------------
                   STRUK PEMBAYARAN
------------------------------------------------------------
Plat        : B 1234 ABC
Total biaya : Rp5.000
Dibayar     : Rp10.000
Kembalian   : Rp5.000
------------------------------------------------------------
Terima kasih, hati-hati di jalan!
```

**Laporan pendapatan**

```
=== LAPORAN PENDAPATAN ===
------------------------------------------------------------
Jumlah transaksi  : 3
Motor             : 2 kendaraan (Rp8.000)
Mobil             : 1 kendaraan (Rp8.000)
Total pendapatan  : Rp16.000
Rata-rata durasi  : 2.67 jam ditagih (aktual 2j 16m)
------------------------------------------------------------
```

---

## 🧩 Struktur Kode

Semua kode ada di satu file [`parkiran.go`](parkiran.go):

| Bagian | Isi |
|--------|-----|
| Konstanta | Kapasitas slot, tarif, jenis kendaraan |
| Struktur data | `Kendaraan`, `Transaksi`, `Parkiran` (array slot, map kendaraan aktif, riwayat transaksi) |
| Fungsi bantu input | `bacaBaris`, `bacaInput`, `bacaJam`, `bacaJenis` |
| Fungsi bantu string | `trim`, `hurufBesar`, `hapusSpasi`, `ambilBagian` (pengganti package `strings`) |
| Fungsi bantu parsing & format | `normalisasiPlat`, `parseAngka`, `parseJam`, `formatJam`, `formatDurasi`, `formatRupiah` |
| Perhitungan | `hitungDurasiMenit`, `hitungDurasiJam`, `hitungBiaya`, `cariSlotKosong` |
| Fitur | `KendaraanMasuk`, `KendaraanKeluar`, `DaftarParkir`, `SlotTersedia`, `CariKendaraan`, `LaporanPendapatan` |
| `main` | Loop menu utama |
| **Pseudocode** | Di bagian paling bawah file, dalam bentuk komentar `//` |

---

## ⚠️ Keterbatasan

- Data hanya disimpan di memori, jadi **hilang saat program ditutup**.
- Jam masuk/keluar diinput manual (tidak membaca jam sistem) dan tidak mencatat tanggal.
- Durasi parkir maksimal kurang dari 24 jam.
