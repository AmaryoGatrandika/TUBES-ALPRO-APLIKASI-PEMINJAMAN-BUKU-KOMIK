package main

import (
	"fmt"
)

const NMAX int = 100
const DENDA_PER_HARI int = 2000
const BATAS_HARI int = 3
const BIAYA_MEMBER int = 5000 // Tambahan biaya pendaftaran member

type Komik struct {
	ID     string
	Judul  string
	Volume int
	Genre  string
	Stok   int
}

type Member struct {
	ID    string
	Nama  string
	NoHP  string
	Denda int
}

type Pinjam struct {
	IDPinjam   string
	IDMember   string
	IDKomik    string
	Lama       int
	Telat      int
	Denda      int
	SudahBayar bool
}

var komik [NMAX]Komik
var member [NMAX]Member
var pinjam [NMAX]Pinjam

var nKomik, nMember, nPinjam int
var totalPemasukanGlobal int

func main() {
	komik[0] = Komik{"K001", "Naruto", 1, "Action", 5}
	komik[1] = Komik{"K002", "Naruto", 2, "Action", 4}
	komik[2] = Komik{"K003", "JJK", 1, "Fantasy", 3}
	komik[3] = Komik{"K004", "AOT", 1, "Action", 2}
	komik[4] = Komik{"K005", "DemonSlayer", 1, "Adventure", 7}
	komik[5] = Komik{"K006", "DetectiveConan", 1, "Mystery", 6}
	komik[6] = Komik{"K007", "DragonBall", 1, "Action", 4}
	nKomik = 7

	var pilih int

	for pilih != 12 {
		fmt.Println("\n================================")
		fmt.Println("   APLIKASI PEMINJAMAN KOMIK   ")
		fmt.Println("================================")
		fmt.Println("1. Tambah Komik")
		fmt.Println("2. Tampil Komik")
		fmt.Println("3. Hapus Komik")
		fmt.Println("4. Tambah Member")
		fmt.Println("5. Tampil Member")
		fmt.Println("6. Hapus Member")
		fmt.Println("7. Tambah Peminjaman")
		fmt.Println("8. Pengembalian Komik")
		fmt.Println("9. Tampil Peminjaman")
		fmt.Println("10. Bayar Denda")
		fmt.Println("11. Total Pemasukan")
		fmt.Println("12. Keluar")
		fmt.Print("Pilih Menu : ")
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			tambahKomik()
		case 2:
			tampilKomik()
		case 3:
			hapusKomik()
		case 4:
			tambahMember()
		case 5:
			tampilMember()
		case 6:
			hapusMember()
		case 7:
			tambahPeminjaman()
		case 8:
			pengembalianKomik()
		case 9:
			tampilPeminjaman()
		case 10:
			bayarDenda()
		case 11:
			totalPemasukan()
		case 12:
			fmt.Println("\n================================")
			fmt.Println("Keluar dari aplikasi...")
			fmt.Println("Terima kasih dan Sampai Jumpa Kembali!")
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

// ================= ALGORITMA SORTING & SEARCHING =================

// Insertion Sort: Mengurutkan komik berdasarkan Judul (Ascending)
func urutkanKomik() {
	for i := 1; i < nKomik; i++ {
		key := komik[i]
		j := i - 1 //
		for j >= 0 && komik[j].Judul > key.Judul {
			komik[j+1] = komik[j]
			j--
		}
		komik[j+1] = key
	}
}

// Selection Sort: Mengurutkan member berdasarkan ID (Ascending)
func urutkanMember() {
	for i := 0; i < nMember-1; i++ {
		minIdx := i
		for j := i + 1; j < nMember; j++ {
			if member[j].ID < member[minIdx].ID {
				minIdx = j
			}
		}
		// Swap
		member[i], member[minIdx] = member[minIdx], member[i]
	}
}

// Binary Search: Mencari index member berdasarkan ID
func cariMember(id string) int {
	urutkanMember()
	kiri := 0
	kanan := nMember - 1

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if member[tengah].ID == id {
			return tengah
		} else if member[tengah].ID < id {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

// Helper: Validasi pola format ID (1 Huruf Kapital Awalan + 3 Digit Angka)
func isValidIDFormat(id string, awalanHuruf byte) bool {
	if len(id) != 4 {
		return false
	}
	if id[0] != awalanHuruf {
		return false
	}
	for i := 1; i < 4; i++ {
		if id[i] < '0' || id[i] > '9' {
			return false
		}
	}
	return true
}

// ================= KOMIK =================

func tambahKomik() {
	var idBaru string
	fmt.Println("\n=== TAMBAH KOMIK ===")

	// VALIDASI FORMAT ID: Harus K + 3 digit angka (TANPA BREAK)
	idValid := false
	for idValid == false {
		fmt.Print("ID Komik (Contoh: K001) : ")
		fmt.Scan(&idBaru)
		if isValidIDFormat(idBaru, 'K') {
			idValid = true
		} else {
			fmt.Println("Gagal: Format ID salah! Harus diawali huruf 'K' kapital dan diikuti 3 digit angka.")
		}
	}

	// VALIDASI ANTI-DUPLIKAT (Temporary Sort & Binary Search Langsung)
	isDuplikat := false
	if nKomik > 0 {
		var tempID [NMAX]string
		for i := 0; i < nKomik; i++ {
			tempID[i] = komik[i].ID
		}
		// Bubble Sort untuk array sementara
		for i := 0; i < nKomik-1; i++ {
			for j := 0; j < nKomik-i-1; j++ {
				if tempID[j] > tempID[j+1] {
					tempID[j], tempID[j+1] = tempID[j+1], tempID[j]
				}
			}
		}
		// Binary Search pada array sementara (TANPA BREAK)
		kiri := 0
		kanan := nKomik - 1
		for kiri <= kanan && isDuplikat == false {
			mid := (kiri + kanan) / 2
			if tempID[mid] == idBaru {
				isDuplikat = true
			} else if tempID[mid] < idBaru {
				kiri = mid + 1
			} else {
				kanan = mid - 1
			}
		}
	}

	if isDuplikat {
		fmt.Printf("Gagal: ID Komik '%s' sudah terdaftar di sistem! Penambahan dibatalkan.\n", idBaru)
		return
	}

	komik[nKomik].ID = idBaru
	fmt.Print("Judul : ")
	fmt.Scan(&komik[nKomik].Judul)

	// VALIDASI: Input Volume harus angka (TANPA BREAK)
	volValid := false
	for volValid == false {
		fmt.Print("Volume : ")
		_, err := fmt.Scan(&komik[nKomik].Volume)
		if err == nil && komik[nKomik].Volume > 0 {
			volValid = true
		} else {
			fmt.Println("Gagal: Volume harus berupa angka bulat positif!")
			var temp string
			fmt.Scanln(&temp)
		}
	}

	// PILIHAN GENRE (TANPA BREAK)
	var pilihGenre int
	genreValid := false
	for genreValid == false {
		fmt.Println("\nPilih Genre Komik:")
		fmt.Println("1. Action")
		fmt.Println("2. Fantasy")
		fmt.Println("3. Adventure")
		fmt.Println("4. Mystery")
		fmt.Println("5. Romance")
		fmt.Print("Masukkan nomor genre (1-5): ")
		fmt.Scan(&pilihGenre)

		if pilihGenre == 1 {
			komik[nKomik].Genre = "Action"
			genreValid = true
		} else if pilihGenre == 2 {
			komik[nKomik].Genre = "Fantasy"
			genreValid = true
		} else if pilihGenre == 3 {
			komik[nKomik].Genre = "Adventure"
			genreValid = true
		} else if pilihGenre == 4 {
			komik[nKomik].Genre = "Mystery"
			genreValid = true
		} else if pilihGenre == 5 {
			komik[nKomik].Genre = "Romance"
			genreValid = true
		} else {
			fmt.Println("Pilihan tidak valid! Silakan pilih nomor 1 sampai 5.")
		}
	}

	// VALIDASI: Input Stok harus angka (TANPA BREAK)
	stokValid := false
	for stokValid == false {
		fmt.Print("Stok : ")
		_, err := fmt.Scan(&komik[nKomik].Stok)
		if err == nil && komik[nKomik].Stok >= 0 {
			stokValid = true
		} else {
			fmt.Println("Gagal: Stok harus berupa angka bulat positif atau nol!")
			var temp string
			fmt.Scanln(&temp)
		}
	}

	nKomik++
	fmt.Println("Komik berhasil ditambahkan")
}

func tampilKomik() {
	urutkanKomik()
	fmt.Println("\n=== DATA KOMIK (Terurut by Judul) ===")
	for i := 0; i < nKomik; i++ {
		fmt.Println("----------------------")
		fmt.Println("ID      :", komik[i].ID)
		fmt.Println("Judul   :", komik[i].Judul)
		fmt.Println("Volume  :", komik[i].Volume)
		fmt.Println("Genre   :", komik[i].Genre)
		fmt.Println("Stok    :", komik[i].Stok)
	}
}

func hapusKomik() {
	var id string
	fmt.Println("\n=== HAPUS KOMIK ===")

	// VALIDASI FORMAT ID: Menggunakan variabel kondisi (TANPA BREAK)
	idValid := false
	for idValid == false {
		fmt.Print("Masukkan ID Komik yang akan dihapus (Contoh: K001) : ")
		fmt.Scan(&id)
		if isValidIDFormat(id, 'K') {
			idValid = true
		} else {
			fmt.Println("Gagal: Format ID salah! Harus diawali 'K' kapital dan 3 digit angka.")
		}
	}

	// PENCARIAN INDEX: Menambahkan syarat kontrol pada loop (TANPA BREAK)
	idx := -1
	for i := 0; i < nKomik && idx == -1; i++ {
		if komik[i].ID == id {
			idx = i
		}
	}

	if idx != -1 {
		for i := 0; i < nPinjam; i++ {
			if pinjam[i].IDKomik == id {
				fmt.Println("Gagal: Komik sedang dipinjam oleh member! Harap tunggu dikembalikan.")
				return
			}
		}
		for j := idx; j < nKomik-1; j++ {
			komik[j] = komik[j+1]
		}
		nKomik--
		fmt.Println("Komik berhasil deleted dari sistem.")
	} else {
		fmt.Println("Gagal: ID Komik tidak ditemukan.")
	}
}

// ================= MEMBER =================

func tambahMember() {
	var idBaru string
	fmt.Println("\n=== TAMBAH MEMBER ===")

	// VALIDASI FORMAT ID: Menggunakan variabel kondisi (TANPA BREAK)
	idValid := false
	for idValid == false {
		fmt.Print("ID Member (Contoh: M001) : ")
		fmt.Scan(&idBaru)
		if isValidIDFormat(idBaru, 'M') {
			idValid = true
		} else {
			fmt.Println("Gagal: Format ID salah! Harus diawali huruf 'M' kapital dan diikuti 3 digit angka.")
		}
	}

	if cariMember(idBaru) != -1 {
		fmt.Println("Gagal: ID Member sudah terdaftar! Gunakan ID lain.")
		return
	}

	member[nMember].ID = idBaru
	fmt.Print("Nama : ")
	fmt.Scan(&member[nMember].Nama)

	// VALIDASI: No HP harus berisi angka saja & minimal 10 digit (TANPA BREAK)
	hpValid := false
	for hpValid == false {
		fmt.Print("No HP : ")
		fmt.Scan(&member[nMember].NoHP)

		hanyaAngka := true
		// Loop pengecekan karakter berhenti jika hanyaAngka menjadi false (TANPA BREAK)
		for i := 0; i < len(member[nMember].NoHP) && hanyaAngka == true; i++ {
			char := member[nMember].NoHP[i]
			if char < '0' || char > '9' {
				hanyaAngka = false
			}
		}

		if hanyaAngka && len(member[nMember].NoHP) >= 10 {
			hpValid = true
		} else {
			fmt.Println("Gagal: No HP hanya boleh berisi angka (minimal 10 digit)!")
		}
	}

	member[nMember].Denda = 0
	nMember++

	totalPemasukanGlobal += BIAYA_MEMBER
	fmt.Printf("Member berhasil ditambahkan! Biaya pendaftaran (Rp %d) masuk ke pemasukan.\n", BIAYA_MEMBER)
}

func tampilMember() {
	urutkanMember()
	fmt.Println("\n=== DATA MEMBER (Terurut by ID) ===")
	for i := 0; i < nMember; i++ {
		fmt.Println("----------------------")
		fmt.Println("ID Member :", member[i].ID)
		fmt.Println("Nama      :", member[i].Nama)
		fmt.Println("No HP     :", member[i].NoHP)
		fmt.Println("Denda     :", member[i].Denda)
	}
}

func hapusMember() {
	var id string
	fmt.Println("\n=== HAPUS MEMBER ===")

	// VALIDASI FORMAT ID: Menggunakan variabel kondisi (TANPA BREAK)
	idValid := false
	for idValid == false {
		fmt.Print("Masukkan ID Member (Contoh: M001) : ")
		fmt.Scan(&id)
		if isValidIDFormat(id, 'M') {
			idValid = true
		} else {
			fmt.Println("Gagal: Format ID salah! Harus diawali 'M' kapital dan 3 digit angka.")
		}
	}

	idx := cariMember(id)

	if idx != -1 {
		if member[idx].Denda > 0 {
			fmt.Println("Member masih memiliki denda sebesar", member[idx].Denda)
			fmt.Println("Harap lunasi denda terlebih dahulu")
			return
		}

		for j := idx; j < nMember-1; j++ {
			member[j] = member[j+1]
		}
		nMember--
		fmt.Println("Member berhasil dihapus")
	} else {
		fmt.Println("Member tidak ditemukan")
	}
}

// ================= PEMINJAMAN =================

func tambahPeminjaman() {
	var pilih int
	var idMember string

	fmt.Println("\n=== PILIH KOMIK ===")
	urutkanKomik()
	for i := 0; i < nKomik; i++ {
		fmt.Println(i+1, ".", komik[i].Judul, "Vol.", komik[i].Volume, "- Stok:", komik[i].Stok)
	}

	fmt.Print("Pilih Komik (nomor) : ")
	fmt.Scan(&pilih)

	if pilih < 1 || pilih > nKomik {
		fmt.Println("Pilihan tidak valid")
		return
	}

	if komik[pilih-1].Stok > 0 {
		// VALIDASI ID MEMBER: Menggunakan variabel kondisi (TANPA BREAK)
		idMemValid := false
		for idMemValid == false {
			fmt.Print("ID Member Peminjam (Contoh: M001) : ")
			fmt.Scan(&idMember)
			if isValidIDFormat(idMember, 'M') {
				idMemValid = true
			} else {
				fmt.Println("Gagal: Format ID Member salah! Harus pola 'M' + 3 digit angka.")
			}
		}

		idxMember := cariMember(idMember)
		if idxMember == -1 {
			fmt.Println("Gagal: ID Member tidak terdaftar!")
			return
		}

		var idPinjamBaru string
		// VALIDASI ID PINJAM & ANTI-DUPLIKAT (TANPA BREAK)
		idPinjamValid := false
		for idPinjamValid == false {
			fmt.Print("ID Pinjam (Contoh: P001) : ")
			fmt.Scan(&idPinjamBaru)

			// 1. Cek format ID terlebih dahulu
			if isValidIDFormat(idPinjamBaru, 'P') {

				// 2. Cek apakah ID sudah duplikat di array pinjam (Linear Search)
				isDuplikat := false
				for i := 0; i < nPinjam && isDuplikat == false; i++ {
					if pinjam[i].IDPinjam == idPinjamBaru {
						isDuplikat = true
					}
				}

				// 3. Jika tidak duplikat, berarti valid
				if isDuplikat == false {
					idPinjamValid = true
				} else {
					fmt.Println("Gagal: ID Pinjam sudah terdaftar di sistem! Gunakan ID lain.")
				}

			} else {
				fmt.Println("Gagal: Format ID Pinjam salah! Harus pola 'P' + 3 digit angka.")
			}
		}

		// Simpan data peminjaman baru ke array
		pinjam[nPinjam].IDPinjam = idPinjamBaru
		pinjam[nPinjam].IDMember = idMember
		pinjam[nPinjam].IDKomik = komik[pilih-1].ID
		pinjam[nPinjam].Lama = BATAS_HARI
		pinjam[nPinjam].Telat = 0
		pinjam[nPinjam].Denda = 0
		pinjam[nPinjam].SudahBayar = false

		komik[pilih-1].Stok--
		nPinjam++

		fmt.Println("Peminjaman berhasil")
		fmt.Println("Maksimal pinjam :", BATAS_HARI, "hari")
		fmt.Println("Stok sekarang   :", komik[pilih-1].Stok)
	} else {
		fmt.Println("Stok komik habis")
	}
}

func pengembalianKomik() {
	var id string
	fmt.Println("\n=== PENGEMBALIAN KOMIK ===")

	// VALIDASI ID PINJAM: Menggunakan variabel kondisi (TANPA BREAK)
	idValid := false
	for idValid == false {
		fmt.Print("Masukkan ID Pinjam (Contoh: P001) : ")
		fmt.Scan(&id)
		if isValidIDFormat(id, 'P') {
			idValid = true
		} else {
			fmt.Println("Gagal: Format ID Pinjam salah! Harus pola 'P' + 3 digit angka.")
		}
	}

	// PENCARIAN & PROSES: Dikontrol menggunakan variabel flag agar perulangan berhenti (TANPA BREAK)
	sudahDiproses := false
	for i := 0; i < nPinjam && sudahDiproses == false; i++ {
		if pinjam[i].IDPinjam == id {
			var hariKembali int
			fmt.Print("Dikembalikan setelah berapa hari : ")
			fmt.Scan(&hariKembali)

			if hariKembali > BATAS_HARI {
				pinjam[i].Telat = hariKembali - BATAS_HARI
			} else {
				pinjam[i].Telat = 0
			}

			pinjam[i].Denda = pinjam[i].Telat * DENDA_PER_HARI

			if pinjam[i].Denda > 0 {
				fmt.Println("Terlambat        :", pinjam[i].Telat, "hari")
				fmt.Println("Denda yg dibayar :", pinjam[i].Denda)

				idxMem := cariMember(pinjam[i].IDMember)
				if idxMem != -1 {
					member[idxMem].Denda += pinjam[i].Denda
					fmt.Println("Total denda member", member[idxMem].Nama, ":", member[idxMem].Denda)
				}
			} else {
				fmt.Println("Tidak ada denda, terima kasih!")
			}

			for j := 0; j < nKomik; j++ {
				if komik[j].ID == pinjam[i].IDKomik {
					komik[j].Stok++
				}
			}

			for j := i; j < nPinjam-1; j++ {
				pinjam[j] = pinjam[j+1]
			}
			nPinjam--

			fmt.Println("Komik berhasil dikembalikan")
			sudahDiproses = true // Mengubah flag agar loop luar berhenti secara alami
		}
	}

	if sudahDiproses == false {
		fmt.Println("ID Pinjam tidak ditemukan")
	}
}

func tampilPeminjaman() {
	fmt.Println("\n=== DATA PEMINJAMAN ===")
	if nPinjam == 0 {
		fmt.Println("Tidak ada data peminjaman")
		return
	}
	for i := 0; i < nPinjam; i++ {
		fmt.Println("----------------------")
		fmt.Println("ID Pinjam   :", pinjam[i].IDPinjam)
		fmt.Println("ID Member   :", pinjam[i].IDMember)
		fmt.Println("ID Komik    :", pinjam[i].IDKomik)
		fmt.Println("Maks Pinjam :", pinjam[i].Lama, "hari")
	}
}

// ================= BAYAR DENDA =================

func bayarDenda() {
	var id string
	fmt.Println("\n=== BAYAR DENDA ===")

	// VALIDASI ID MEMBER: Menggunakan variabel kondisi (TANPA BREAK)
	idValid := false
	for idValid == false {
		fmt.Print("Masukkan ID Member (Contoh: M001) : ")
		fmt.Scan(&id)
		if isValidIDFormat(id, 'M') {
			idValid = true
		} else {
			fmt.Println("Gagal: Format ID Member salah! Harus pola 'M' + 3 digit angka.")
		}
	}

	idx := cariMember(id)

	if idx != -1 {
		if member[idx].Denda == 0 {
			fmt.Println("Member", member[idx].Nama, "tidak memiliki denda")
			return
		}

		fmt.Println("Nama Member  :", member[idx].Nama)
		fmt.Println("Total Denda  :", member[idx].Denda)

		var bayar int
		fmt.Print("Jumlah Bayar : ")
		fmt.Scan(&bayar)

		if bayar < member[idx].Denda {
			fmt.Println("Pembayaran kurang, denda belum lunas")
			fmt.Println("Sisa denda :", member[idx].Denda-bayar)
		} else {
			totalPemasukanGlobal += member[idx].Denda
			kembalian := bayar - member[idx].Denda

			fmt.Println("Denda lunas!")
			if kembalian > 0 {
				fmt.Println("Kembalian :", kembalian)
			}
			member[idx].Denda = 0
		}
	} else {
		fmt.Println("Member tidak ditemukan")
	}
}

// ================= TOTAL PEMASUKAN =================

func totalPemasukan() {
	fmt.Println("\n=== TOTAL PEMASUKAN ===")
	fmt.Printf("Total pemasukan (Denda + Pendaftaran Member) : Rp %d\n", totalPemasukanGlobal)
}
