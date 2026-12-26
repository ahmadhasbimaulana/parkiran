# Sistem Parkir Kendaraan

Program parkiran sederhana berbasis terminal (CLI) yang ditulis dengan bahasa Go.
Program ini mengelola kendaraan motor dan mobil yang masuk, keluar, dan slot parkir yang tersedia.

## Fitur

Alur program hanya terdiri dari 3 menu utama:

1. **Kendaraan Masuk**
   - Input plat nomor, jenis kendaraan (motor/mobil), dan jam masuk.
   - Plat nomor divalidasi dan dinormalisasi ke format baku, contoh `B 1234 ABC`.
   - Kendaraan yang platnya sudah terdaftar parkir tidak bisa masuk dua kali.
   - Slot kosong pertama otomatis dipilih dan tiket parkir ditampilkan.

2. **Kendaraan Keluar**
   - Input plat nomor dan jam keluar.
   - Durasi parkir dihitung dan dibulatkan ke atas ke jam penuh, minimal 1 jam.
   - Jika jam keluar lebih kecil dari jam masuk, kendaraan dianggap parkir melewati tengah malam.
   - Tagihan ditampilkan, pembayaran divalidasi, dan struk pembayaran beserta kembalian dicetak.
   - Setelah pembayaran selesai, slot kendaraan kembali kosong.

3. **Slot Parkir**
   - Menampilkan jumlah slot kosong, slot terisi, dan kapasitas untuk motor dan mobil.
   - Menampilkan daftar nomor slot yang masih kosong.
   - Menampilkan daftar kendaraan yang sedang parkir beserta plat, jenis, slot, dan jam masuk.

Menu `0` digunakan untuk keluar dari program.

## Kapasitas dan Tarif

| Jenis Kendaraan | Kapasitas Slot | Jam Pertama | Per Jam Berikutnya |
| --------------- | -------------: | ----------: | -----------------: |
| Motor           |             20 |     Rp2.000 |            Rp1.000 |
| Mobil           |             10 |     Rp5.000 |            Rp3.000 |

Slot motor diberi label `M-01` sampai `M-20`, sedangkan slot mobil diberi label `C-01` sampai `C-10`.

## Cara Menjalankan

Pastikan Go sudah terinstall, lalu jalankan perintah berikut di folder program:

```bash
go run parkiran.go
```

atau:

```bash
go run .
```

## Contoh Alur Penggunaan

1. Pilih menu `1` untuk kendaraan masuk.
2. Masukkan plat nomor, contoh `B 1234 ABC`.
3. Pilih jenis kendaraan: `1` untuk motor atau `2` untuk mobil.
4. Masukkan jam masuk dengan format `HH:MM`, contoh `08:00`.
5. Pilih menu `3` untuk melihat slot parkir dan daftar kendaraan yang sedang parkir.
6. Pilih menu `2` untuk kendaraan keluar.
7. Masukkan plat nomor dan jam keluar, contoh `10:30`.
8. Masukkan uang pembayaran, lalu struk pembayaran akan ditampilkan.
9. Pilih menu `0` untuk keluar dari program.

## Format Input

- Plat nomor: 1-2 huruf, 1-4 angka, dan 1-3 huruf. Contoh: `B 1234 ABC`.
- Jam: format `HH:MM` 24 jam. Contoh: `08:30`.
- Uang pembayaran: angka, boleh memakai pemisah ribuan titik. Contoh: `10000` atau `10.000`.

## Struktur Program

Program ditulis dalam satu file `parkiran.go` dan hanya menggunakan package bawaan `fmt`.
Pseudocode program juga tersedia di bagian bawah file `parkiran.go` sebagai komentar.
