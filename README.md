# 📚 Aplikasi Peminjaman Buku Komik (CLI)

Aplikasi berbasis *Command-Line Interface* (CLI) yang dibangun menggunakan bahasa pemrograman **Go (Golang)** untuk mengelola operasional peminjaman buku komik. Project ini dikembangkan untuk memenuhi **Tugas Besar (Tubes)** mata kuliah **Algoritma Pemrograman**, Program Studi Teknologi Informasi, Telkom University.

---

## ✨ Fitur Utama
Aplikasi ini memiliki **12 menu operasional** yang mencakup manajemen komik, member, transaksi, hingga keuangan:

1. **Manajemen Data Komik (`Tambah`, `Tampil`, `Hapus`)**
   * Menampilkan daftar komik yang otomatis terurut berdasarkan judul (A-Z).
   * Validasi ketat pada format ID (`K001`), pencegahan duplikasi ID, pilihan genre terstruktur, dan pengecekan status peminjaman sebelum komik dihapus.
2. **Manajemen Data Member (`Tambah`, `Tampil`, `Hapus`)**
   * Pendaftaran member baru (format ID `M001`) dengan biaya registrasi otomatis sebesar **Rp 5.000** yang langsung tercatat ke pemasukan.
   * Validasi nomor HP (minimal 10 digit angka) serta pemblokiran penghapusan member jika masih memiliki tunggakan denda.
3. **Transaksi Peminjaman & Pengembalian**
   * Pencatatan peminjaman baru (format ID `P001`) dengan batas waktu pinjam maksimal **3 hari** dan pengurangan stok otomatis.
   * Proses pengembalian komik yang otomatis menghitung keterlambatan dengan denda **Rp 2.000/hari** dan mengembalikan stok komik.
4. **Pembayaran Denda & Laporan Pemasukan**
   * Fitur pelunasan denda member beserta perhitungan uang kembalian.
   * Rekapitulasi total pemasukan keseluruhan dari biaya pendaftaran member dan pembayaran denda.

---

## 🧠 Konsep Algoritma & Struktur Data yang Diterapkan
Program ini diimplementasikan tanpa menggunakan *library* eksternal untuk algoritma maupun *statement* `break` paksa pada perulangan pencarian/validasi:

* **Array Statis & Struct:** Menggunakan 3 tipe data bentukan (`Komik`, `Member`, dan `Pinjam`) dengan kapasitas statis `NMAX = 100`.
* **Algoritma Sorting:**
  * *Insertion Sort* — Mengurutkan daftar komik berdasarkan `Judul` secara *Ascending*.
  * *Selection Sort* — Mengurutkan daftar member berdasarkan `ID` secara *Ascending*.
  * *Bubble Sort* — Mengurutkan array ID sementara untuk pengecekan anti-duplikat saat penambahan komik.
* **Algoritma Searching:**
  * *Binary Search* — Pencarian data member berdasarkan ID dan pengecekan duplikasi ID komik.
  * *Sequential Search* — Pencarian data transaksi peminjaman dan validasi penghapusan data.
* **Manipulasi Array (*Shifting*):** Pergeseran elemen array secara manual saat menghapus data komik, member, atau menyelesaikan transaksi pengembalian.

---

## 🚀 Cara Menjalankan Program

1. Pastikan **Go** sudah terpasang di perangkat Anda.
2. *Clone* repository ini:
   ```bash
   git clone https://github.com
   ```
3. Masuk ke direktori project:
   ```bash
   cd aplikasi-peminjaman-komik
   ```
4. Jalankan program:
   ```bash
   go run main.go
   ```

---

## 👥 Anggota Kelompok (Kelas IT-08-01)
* **Amaryo Gatrandika** — `108092500056`
* **Aditya Puji Lestari** — `108092530003`

**Dosen Pengampu:** YOH

