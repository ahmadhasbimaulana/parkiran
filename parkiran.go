package main

import "fmt"

// ============================================================================
// KONSTANTA
// ============================================================================

const (
	KAPASITAS_MOTOR = 20
	KAPASITAS_MOBIL = 10

	TARIF_MOTOR_AWAL   = 2000 // jam pertama
	TARIF_MOTOR_LANJUT = 1000 // per jam berikutnya
	TARIF_MOBIL_AWAL   = 5000
	TARIF_MOBIL_LANJUT = 3000

	JENIS_MOTOR = "Motor"
	JENIS_MOBIL = "Mobil"

	MENIT_SEHARI = 24 * 60
)

// ============================================================================
// STRUKTUR DATA
// ============================================================================

// Waktu disimpan sebagai jumlah menit sejak pukul 00:00 (0 - 1439).
type Kendaraan struct {
	Plat      string
	Jenis     string
	NomorSlot int // dimulai dari 1
	JamMasuk  int
}

type Parkiran struct {
	slotMotor [KAPASITAS_MOTOR]string // isi = plat, "" = kosong
	slotMobil [KAPASITAS_MOBIL]string
	aktif     map[string]*Kendaraan // plat -> kendaraan yang sedang parkir
}

func NewParkiran() *Parkiran {
	return &Parkiran{aktif: make(map[string]*Kendaraan)}
}

// ============================================================================
// FUNGSI BANTU: INPUT
// ============================================================================

var inputHabis bool // true jika stdin sudah EOF

// bacaBaris membaca satu baris penuh dari keyboard (termasuk spasi).
func bacaBaris() string {
	var hasil []rune
	for {
		var r rune
		n, err := fmt.Scanf("%c", &r)
		if n == 0 || err != nil {
			if len(hasil) == 0 {
				inputHabis = true
			}
			break
		}
		if r == '\n' {
			break
		}
		if r == '\r' {
			continue
		}
		hasil = append(hasil, r)
	}
	return string(hasil)
}

func bacaInput(prompt string) string {
	fmt.Print(prompt)
	return trim(bacaBaris())
}

// ============================================================================
// FUNGSI BANTU: STRING
// ============================================================================

func isSpasi(r rune) bool { return r == ' ' || r == '\t' }
func isHuruf(r rune) bool { return r >= 'A' && r <= 'Z' }
func isAngka(r rune) bool { return r >= '0' && r <= '9' }

func trim(s string) string {
	r := []rune(s)
	awal, akhir := 0, len(r)
	for awal < akhir && isSpasi(r[awal]) {
		awal++
	}
	for akhir > awal && isSpasi(r[akhir-1]) {
		akhir--
	}
	return string(r[awal:akhir])
}

func hurufBesar(s string) string {
	r := []rune(s)
	for i, c := range r {
		if c >= 'a' && c <= 'z' {
			r[i] = c - 'a' + 'A'
		}
	}
	return string(r)
}

func hapusSpasi(s string) string {
	var hasil []rune
	for _, c := range s {
		if !isSpasi(c) {
			hasil = append(hasil, c)
		}
	}
	return string(hasil)
}

func ulangi(s string, n int) string {
	hasil := ""
	for i := 0; i < n; i++ {
		hasil += s
	}
	return hasil
}

func garis() {
	fmt.Println(ulangi("-", 60))
}

// ambilBagian mengambil karakter berurutan yang lolos cek, mulai dari posisi i.
func ambilBagian(r []rune, i int, cek func(rune) bool) (string, int) {
	mulai := i
	for i < len(r) && cek(r[i]) {
		i++
	}
	return string(r[mulai:i]), i
}

// ============================================================================
// FUNGSI BANTU: PLAT, ANGKA, JAM, FORMAT
// ============================================================================

// normalisasiPlat mengubah input ("b1234abc", " B 1234  abc") menjadi format
// baku "B 1234 ABC" dan memvalidasi: 1-2 huruf, 1-4 angka, 1-3 huruf.
func normalisasiPlat(input string) (string, bool) {
	r := []rune(hurufBesar(hapusSpasi(input)))
	kode, i := ambilBagian(r, 0, isHuruf)
	nomor, i := ambilBagian(r, i, isAngka)
	seri, i := ambilBagian(r, i, isHuruf)

	valid := len(kode) >= 1 && len(kode) <= 2 &&
		len(nomor) >= 1 && len(nomor) <= 4 &&
		len(seri) >= 1 && len(seri) <= 3 &&
		i == len(r)
	if !valid {
		return hurufBesar(trim(input)), false
	}
	return kode + " " + nomor + " " + seri, true
}

// parseAngka mengubah "10000" atau "10.000" menjadi int.
func parseAngka(s string) (int, bool) {
	n, digit := 0, 0
	for _, c := range s {
		if c == '.' {
			continue
		}
		if !isAngka(c) || digit >= 12 {
			return 0, false
		}
		n = n*10 + int(c-'0')
		digit++
	}
	return n, digit > 0
}

// parseJam mengubah "HH:MM" menjadi menit sejak 00:00.
func parseJam(s string) (int, bool) {
	r := []rune(s)
	jamStr, i := ambilBagian(r, 0, isAngka)
	if i >= len(r) || r[i] != ':' {
		return 0, false
	}
	menitStr, j := ambilBagian(r, i+1, isAngka)
	if j != len(r) || len(jamStr) < 1 || len(jamStr) > 2 || len(menitStr) != 2 {
		return 0, false
	}
	jam, _ := parseAngka(jamStr)
	menit, _ := parseAngka(menitStr)
	if jam > 23 || menit > 59 {
		return 0, false
	}
	return jam*60 + menit, true
}

// bacaJam meminta input jam sampai formatnya benar. false jika input habis.
func bacaJam(prompt string) (int, bool) {
	for {
		input := bacaInput(prompt)
		if inputHabis {
			return 0, false
		}
		if m, ok := parseJam(input); ok {
			return m, true
		}
		fmt.Println("[!] Format jam salah. Gunakan HH:MM, contoh 08:30.")
	}
}

func formatJam(menit int) string {
	return fmt.Sprintf("%02d:%02d", menit/60, menit%60)
}

func formatDurasi(menit int) string {
	return fmt.Sprintf("%dj %02dm", menit/60, menit%60)
}

func formatRupiah(n int) string {
	tanda := ""
	if n < 0 {
		tanda = "-"
		n = -n
	}
	s := fmt.Sprint(n)
	hasil := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			hasil += "."
		}
		hasil += string(c)
	}
	return tanda + "Rp" + hasil
}

// ============================================================================
// FUNGSI BANTU: PERHITUNGAN & SLOT
// ============================================================================

// hitungDurasiMenit: jika jam keluar < jam masuk, dianggap lewat tengah malam.
func hitungDurasiMenit(masuk, keluar int) int {
	durasi := keluar - masuk
	if durasi < 0 {
		durasi += MENIT_SEHARI
	}
	return durasi
}

// hitungDurasiJam membulatkan ke atas ke jam penuh, minimal 1 jam.
func hitungDurasiJam(menit int) int {
	jam := (menit + 59) / 60
	if jam < 1 {
		jam = 1
	}
	return jam
}

func hitungBiaya(jenis string, jam int) int {
	awal, lanjut := TARIF_MOTOR_AWAL, TARIF_MOTOR_LANJUT
	if jenis == JENIS_MOBIL {
		awal, lanjut = TARIF_MOBIL_AWAL, TARIF_MOBIL_LANJUT
	}
	if jam < 1 {
		jam = 1
	}
	return awal + (jam-1)*lanjut
}

func labelSlot(jenis string, nomor int) string {
	prefix := "M"
	if jenis == JENIS_MOBIL {
		prefix = "C"
	}
	return fmt.Sprintf("%s-%02d", prefix, nomor)
}

// slot mengembalikan slice yang menunjuk ke array slot sesuai jenis.
func (p *Parkiran) slot(jenis string) []string {
	if jenis == JENIS_MOBIL {
		return p.slotMobil[:]
	}
	return p.slotMotor[:]
}

// cariSlotKosong mengembalikan nomor slot kosong pertama (1-based), 0 jika penuh.
func (p *Parkiran) cariSlotKosong(jenis string) int {
	for i, plat := range p.slot(jenis) {
		if plat == "" {
			return i + 1
		}
	}
	return 0
}

func bacaJenis() (string, bool) {
	switch bacaInput("Jenis kendaraan (1 = Motor, 2 = Mobil): ") {
	case "1":
		return JENIS_MOTOR, true
	case "2":
		return JENIS_MOBIL, true
	}
	return "", false
}

// ============================================================================
// MENU 1: KENDARAAN MASUK
// ============================================================================

func (p *Parkiran) KendaraanMasuk() {
	fmt.Println("\n=== KENDARAAN MASUK ===")

	plat, valid := normalisasiPlat(bacaInput("Plat nomor (contoh B 1234 ABC): "))
	if !valid {
		fmt.Printf("[GAGAL] Plat \"%s\" tidak valid. Format: 1-2 huruf, 1-4 angka, 1-3 huruf.\n", plat)
		return
	}

	if k, ada := p.aktif[plat]; ada {
		fmt.Printf("[GAGAL] Kendaraan %s sudah parkir di slot %s.\n", plat, labelSlot(k.Jenis, k.NomorSlot))
		return
	}

	jenis, ok := bacaJenis()
	if !ok {
		fmt.Println("[GAGAL] Jenis kendaraan tidak valid.")
		return
	}

	nomor := p.cariSlotKosong(jenis)
	if nomor == 0 {
		kapasitas := len(p.slot(jenis))
		fmt.Printf("[GAGAL] Slot %s penuh (%d/%d terisi).\n", jenis, kapasitas, kapasitas)
		return
	}

	jamMasuk, ok := bacaJam("Jam masuk (HH:MM): ")
	if !ok {
		return
	}

	p.slot(jenis)[nomor-1] = plat
	p.aktif[plat] = &Kendaraan{Plat: plat, Jenis: jenis, NomorSlot: nomor, JamMasuk: jamMasuk}

	garis()
	fmt.Println("                    TIKET PARKIR")
	garis()
	fmt.Printf("Plat      : %s\n", plat)
	fmt.Printf("Jenis     : %s\n", jenis)
	fmt.Printf("Slot      : %s\n", labelSlot(jenis, nomor))
	fmt.Printf("Jam masuk : %s\n", formatJam(jamMasuk))
	garis()
}

// ============================================================================
// MENU 2: KENDARAAN KELUAR
// ============================================================================

func (p *Parkiran) KendaraanKeluar() {
	fmt.Println("\n=== KENDARAAN KELUAR ===")

	plat, _ := normalisasiPlat(bacaInput("Plat nomor: "))
	k, ada := p.aktif[plat]
	if !ada {
		fmt.Printf("[GAGAL] Kendaraan %s tidak ditemukan di parkiran.\n", plat)
		return
	}

	jamKeluar, ok := bacaJam("Jam keluar (HH:MM): ")
	if !ok {
		return
	}

	menit := hitungDurasiMenit(k.JamMasuk, jamKeluar)
	jam := hitungDurasiJam(menit)
	biaya := hitungBiaya(k.Jenis, jam)

	garis()
	fmt.Println("                      TAGIHAN")
	garis()
	fmt.Printf("Plat        : %s (%s)\n", k.Plat, k.Jenis)
	fmt.Printf("Slot        : %s\n", labelSlot(k.Jenis, k.NomorSlot))
	fmt.Printf("Jam masuk   : %s\n", formatJam(k.JamMasuk))
	fmt.Printf("Jam keluar  : %s\n", formatJam(jamKeluar))
	fmt.Printf("Durasi      : %s (dibulatkan %d jam)\n", formatDurasi(menit), jam)
	fmt.Printf("Total biaya : %s\n", formatRupiah(biaya))
	garis()

	var bayar int
	for {
		input := bacaInput("Uang dibayar (0 = batal): ")
		if inputHabis {
			return
		}
		n, ok := parseAngka(input)
		if !ok {
			fmt.Println("[!] Masukkan nominal angka yang valid.")
			continue
		}
		if n == 0 {
			fmt.Println("Transaksi dibatalkan. Kendaraan tetap parkir.")
			return
		}
		if n < biaya {
			fmt.Printf("[!] Uang kurang %s.\n", formatRupiah(biaya-n))
			continue
		}
		bayar = n
		break
	}
	kembalian := bayar - biaya

	p.slot(k.Jenis)[k.NomorSlot-1] = ""
	delete(p.aktif, plat)

	garis()
	fmt.Println("                   STRUK PEMBAYARAN")
	garis()
	fmt.Printf("Plat        : %s\n", k.Plat)
	fmt.Printf("Total biaya : %s\n", formatRupiah(biaya))
	fmt.Printf("Dibayar     : %s\n", formatRupiah(bayar))
	fmt.Printf("Kembalian   : %s\n", formatRupiah(kembalian))
	garis()
	fmt.Println("Terima kasih, hati-hati di jalan!")
}

// ============================================================================
// MENU 3: SLOT PARKIR
// Menampilkan ringkasan slot kosong/terisi sekaligus daftar kendaraan
// yang sedang parkir, jadi tidak perlu menu daftar/cari terpisah.
// ============================================================================

func (p *Parkiran) SlotParkir() {
	fmt.Println("\n=== SLOT PARKIR ===")
	for _, jenis := range []string{JENIS_MOTOR, JENIS_MOBIL} {
		slots := p.slot(jenis)
		kosong := 0
		daftar := ""
		for i, plat := range slots {
			if plat == "" {
				if kosong > 0 {
					daftar += ", "
				}
				daftar += labelSlot(jenis, i+1)
				kosong++
			}
		}
		fmt.Printf("%-6s: %2d kosong | %2d terisi | kapasitas %d\n",
			jenis, kosong, len(slots)-kosong, len(slots))
		if kosong == 0 {
			fmt.Println("        Slot kosong: - (PENUH)")
		} else {
			fmt.Printf("        Slot kosong: %s\n", daftar)
		}
	}

	fmt.Println("\n--- Kendaraan yang sedang parkir ---")
	if len(p.aktif) == 0 {
		fmt.Println("Belum ada kendaraan yang parkir.")
		return
	}

	fmt.Printf("%-4s %-12s %-6s %-6s %s\n", "No", "Plat", "Jenis", "Slot", "Jam Masuk")
	garis()
	no := 0
	// Urut otomatis: Motor dulu, lalu Mobil, masing-masing berdasarkan nomor slot.
	for _, jenis := range []string{JENIS_MOTOR, JENIS_MOBIL} {
		for i, plat := range p.slot(jenis) {
			if plat == "" {
				continue
			}
			no++
			k := p.aktif[plat]
			fmt.Printf("%-4d %-12s %-6s %-6s %s\n", no, k.Plat, k.Jenis,
				labelSlot(jenis, i+1), formatJam(k.JamMasuk))
		}
	}
	garis()
	fmt.Printf("Total: %d kendaraan\n", no)
}

// ============================================================================
// MAIN
// Alur program hanya 3 menu:
//   1. Kendaraan Masuk
//   2. Kendaraan Keluar
//   3. Slot Parkir
//   0. Keluar
// ============================================================================

func tampilkanMenu() {
	fmt.Println()
	fmt.Println("==========================================")
	fmt.Println("          SISTEM PARKIR KENDARAAN")
	fmt.Println("==========================================")
	fmt.Println("1. Kendaraan Masuk")
	fmt.Println("2. Kendaraan Keluar")
	fmt.Println("3. Slot Parkir")
	fmt.Println("0. Keluar")
	fmt.Println("------------------------------------------")
}

func main() {
	p := NewParkiran()
	for {
		tampilkanMenu()
		pilihan := bacaInput("Pilih menu: ")
		if inputHabis {
			break
		}
		switch pilihan {
		case "1":
			p.KendaraanMasuk()
		case "2":
			p.KendaraanKeluar()
		case "3":
			p.SlotParkir()
		case "0":
			fmt.Println("Program selesai. Terima kasih!")
			return
		default:
			fmt.Println("[!] Pilihan tidak valid, pilih 0-3.")
		}
	}
	fmt.Println("\nInput selesai. Program berhenti.")
}

// ============================================================================
// PSEUDOCODE PROGRAM PARKIRAN
// Alur program hanya 3 menu:
//   1. Kendaraan Masuk
//   2. Kendaraan Keluar
//   3. Slot Parkir
//   0. Keluar
// ============================================================================
//
// KONSTANTA
//   KAPASITAS_MOTOR    <- 20
//   KAPASITAS_MOBIL    <- 10
//   TARIF_MOTOR_AWAL   <- 2000      TARIF_MOTOR_LANJUT <- 1000
//   TARIF_MOBIL_AWAL   <- 5000      TARIF_MOBIL_LANJUT <- 3000
//   MENIT_SEHARI       <- 1440
//
// STRUKTUR DATA
//   Kendaraan : plat, jenis, nomorSlot, jamMasuk          // jam = menit sejak 00:00
//   slotMotor[1..20], slotMobil[1..10]      // isi = plat, kosong = ""
//   aktif     : MAP plat -> Kendaraan       // kendaraan yang sedang parkir
//
// ----------------------------------------------------------------------------
// FUNCTION bacaBaris() -> string
//   hasil <- ""
//   REPEAT
//     BACA 1 karakter c
//     IF gagal baca (EOF) THEN
//       IF hasil = "" THEN inputHabis <- TRUE ENDIF
//       BREAK
//     ENDIF
//     IF c = ENTER THEN BREAK ENDIF
//     IF c <> CR THEN hasil <- hasil + c ENDIF
//   UNTIL FALSE
//   RETURN hasil
// ENDFUNCTION
//
// FUNCTION normalisasiPlat(input) -> (plat, valid)
//   s     <- HURUF_BESAR(HAPUS_SPASI(input))
//   kode  <- ambil huruf berurutan dari awal s
//   nomor <- ambil angka berurutan setelah kode
//   seri  <- ambil huruf berurutan setelah nomor
//   IF PANJANG(kode) 1..2 AND PANJANG(nomor) 1..4 AND PANJANG(seri) 1..3
//      AND tidak ada sisa karakter THEN
//     RETURN (kode + " " + nomor + " " + seri, TRUE)       // "B 1234 ABC"
//   ENDIF
//   RETURN (HURUF_BESAR(input), FALSE)
// ENDFUNCTION
//
// FUNCTION parseAngka(s) -> (angka, valid)
//   n <- 0;  digit <- 0
//   FOR EACH c IN s DO
//     IF c = "." THEN CONTINUE ENDIF                      // izinkan "10.000"
//     IF c bukan angka THEN RETURN (0, FALSE) ENDIF
//     n <- n * 10 + NILAI(c);  digit <- digit + 1
//   ENDFOR
//   RETURN (n, digit > 0)
// ENDFUNCTION
//
// FUNCTION parseJam(s) -> (menit, valid)
//   PISAH s pada ":" menjadi jam dan menit
//   IF format salah OR jam > 23 OR menit > 59 THEN RETURN (0, FALSE) ENDIF
//   RETURN (jam * 60 + menit, TRUE)
// ENDFUNCTION
//
// FUNCTION hitungDurasiMenit(masuk, keluar) -> integer
//   durasi <- keluar - masuk
//   IF durasi < 0 THEN durasi <- durasi + MENIT_SEHARI ENDIF   // lewat tengah malam
//   RETURN durasi
// ENDFUNCTION
//
// FUNCTION hitungDurasiJam(menit) -> integer
//   jam <- (menit + 59) DIV 60                            // pembulatan ke atas
//   IF jam < 1 THEN jam <- 1 ENDIF
//   RETURN jam
// ENDFUNCTION
//
// FUNCTION hitungBiaya(jenis, jam) -> integer
//   IF jenis = "Mobil" THEN
//     awal <- TARIF_MOBIL_AWAL;  lanjut <- TARIF_MOBIL_LANJUT
//   ELSE
//     awal <- TARIF_MOTOR_AWAL;  lanjut <- TARIF_MOTOR_LANJUT
//   ENDIF
//   RETURN awal + (jam - 1) * lanjut
// ENDFUNCTION
//
// FUNCTION formatRupiah(n) -> string
//   s <- TEKS(n);  hasil <- ""
//   FOR i <- 0 TO PANJANG(s) - 1 DO
//     IF i > 0 AND (PANJANG(s) - i) MOD 3 = 0 THEN hasil <- hasil + "." ENDIF
//     hasil <- hasil + s[i]
//   ENDFOR
//   RETURN "Rp" + hasil
// ENDFUNCTION
//
// FUNCTION cariSlotKosong(jenis) -> integer
//   FOR i <- 1 TO kapasitas(jenis) DO
//     IF slot(jenis)[i] = "" THEN RETURN i ENDIF
//   ENDFOR
//   RETURN 0                                              // 0 = penuh
// ENDFUNCTION
//
// ----------------------------------------------------------------------------
// MENU 1: PROCEDURE KENDARAAN_MASUK
//   INPUT platInput
//   (plat, valid) <- normalisasiPlat(platInput)
//   IF NOT valid THEN
//     OUTPUT "Plat tidak valid";  RETURN
//   ENDIF
//   IF plat ADA DI aktif THEN
//     OUTPUT "Kendaraan sudah parkir";  RETURN
//   ENDIF
//   INPUT pilihanJenis                                    // 1 = Motor, 2 = Mobil
//   IF pilihanJenis BUKAN 1 ATAU 2 THEN
//     OUTPUT "Jenis tidak valid";  RETURN
//   ENDIF
//   nomor <- cariSlotKosong(jenis)
//   IF nomor = 0 THEN
//     OUTPUT "Slot penuh";  RETURN
//   ENDIF
//   REPEAT INPUT jamMasuk UNTIL parseJam(jamMasuk) valid
//   slot(jenis)[nomor] <- plat
//   aktif[plat] <- Kendaraan(plat, jenis, nomor, jamMasuk)
//   OUTPUT tiket (plat, jenis, slot, jamMasuk)
// ENDPROCEDURE
//
// ----------------------------------------------------------------------------
// MENU 2: PROCEDURE KENDARAAN_KELUAR
//   INPUT platInput
//   (plat, _) <- normalisasiPlat(platInput)
//   IF plat TIDAK ADA DI aktif THEN
//     OUTPUT "Kendaraan tidak ditemukan";  RETURN
//   ENDIF
//   k <- aktif[plat]
//   REPEAT INPUT jamKeluar UNTIL parseJam(jamKeluar) valid
//   menit <- hitungDurasiMenit(k.jamMasuk, jamKeluar)
//   jam   <- hitungDurasiJam(menit)
//   biaya <- hitungBiaya(k.jenis, jam)
//   OUTPUT tagihan (plat, slot, jamMasuk, jamKeluar, menit, jam, biaya)
//   REPEAT
//     INPUT bayarInput
//     (bayar, valid) <- parseAngka(bayarInput)
//     IF NOT valid THEN
//       OUTPUT "Nominal tidak valid"
//     ELSE IF bayar = 0 THEN
//       OUTPUT "Transaksi dibatalkan";  RETURN
//     ELSE IF bayar < biaya THEN
//       OUTPUT "Uang kurang", (biaya - bayar)
//     ENDIF
//   UNTIL valid AND bayar >= biaya
//   kembalian <- bayar - biaya
//   slot(k.jenis)[k.nomorSlot] <- ""
//   HAPUS aktif[plat]
//   OUTPUT struk (biaya, bayar, kembalian)
// ENDPROCEDURE
//
// ----------------------------------------------------------------------------
// MENU 3: PROCEDURE SLOT_PARKIR
//   FOR EACH jenis IN [Motor, Mobil] DO
//     kosong <- 0;  daftarKosong <- ""
//     FOR i <- 1 TO kapasitas(jenis) DO
//       IF slot(jenis)[i] = "" THEN
//         kosong <- kosong + 1
//         TAMBAHKAN labelSlot(jenis, i) KE daftarKosong
//       ENDIF
//     ENDFOR
//     OUTPUT jenis, kosong, (kapasitas - kosong), kapasitas
//     IF kosong = 0 THEN OUTPUT "PENUH" ELSE OUTPUT daftarKosong ENDIF
//   ENDFOR
//   IF aktif KOSONG THEN
//     OUTPUT "Belum ada kendaraan yang parkir";  RETURN
//   ENDIF
//   no <- 0
//   FOR EACH jenis IN [Motor, Mobil] DO
//     FOR i <- 1 TO kapasitas(jenis) DO
//       IF slot(jenis)[i] <> "" THEN
//         no <- no + 1
//         k  <- aktif[slot(jenis)[i]]
//         OUTPUT no, k.plat, k.jenis, labelSlot(jenis, i), k.jamMasuk
//       ENDIF
//     ENDFOR
//   ENDFOR
//   OUTPUT "Total:", no
// ENDPROCEDURE
//
// ----------------------------------------------------------------------------
// PROGRAM MAIN
//   parkiran <- PARKIRAN_BARU()
//   REPEAT
//     TAMPILKAN menu
//     INPUT pilihan
//     IF inputHabis THEN BREAK ENDIF
//     CASE pilihan OF
//       "1": KENDARAAN_MASUK
//       "2": KENDARAAN_KELUAR
//       "3": SLOT_PARKIR
//       "0": OUTPUT "Program selesai";  STOP
//       OTHERWISE: OUTPUT "Pilihan tidak valid"
//     ENDCASE
//   UNTIL pilihan = "0"
// ENDPROGRAM
// ============================================================================
