
# Program Kasir Sederhana

## Deskripsi
Program Kasir Sederhana merupakan program berbasis
command line yang dibuat menggunakan bahasa pemrograman Go (Golang).

Program ini digunakan untuk menghitung total belanja
berdasarkan harga satuan dan jumlah barang yang dibeli,
serta menghitung uang kembalian berdasarkan jumlah uang
yang dibayarkan oleh pembeli.

## Fitur
- Memasukkan nama barang.
- Memasukkan harga satuan barang.
- Memasukkan jumlah barang.
- Memasukkan jumlah uang yang dibayarkan.
- Menghitung total belanja.
- Menghitung uang kembalian.

## Teknologi
- Bahasa Pemrograman: Go (Golang)
- Input dan Output: Package fmt

## Cara Menjalankan

1. Pastikan Go sudah terinstal di komputer.
2. Clone repository ini:

   ```bash
   git clone URL_REPOSITORY
   ```

3. Masuk ke folder project:

   ```bash
   cd nama-folder
   ```

4. Jalankan program:

   ```bash
   go run main.go
   ```

## Contoh Penggunaan

```text
Masukkan nama barang: Buku
Masukkan harga satuan: 5000
Masukkan jumlah barang: 3
Masukkan jumlah uang yang dibayarkan: 20000

Nama barang: Buku
Total belanja: 15000
Uang kembalian: 5000
```

## Rumus Perhitungan

Total Belanja:

harga satuan × jumlah barang

Uang Kembalian:

uang dibayarkan - total belanja

## Catatan
Program ini merupakan project sederhana untuk
mempelajari dasar-dasar pemrograman Go, khususnya
penggunaan variabel, input, output, dan operasi aritmatika.





# Latihan Rekursi Bahasa Go

## Deskripsi
Project ini berisi tiga latihan pemrograman menggunakan bahasa Go
untuk memahami konsep rekursi (recursive function).

Rekursi merupakan teknik pemrograman di mana sebuah fungsi
memanggil dirinya sendiri hingga mencapai kondisi berhenti
(base case).

## Daftar Latihan

### Latihan 1 - Mencetak Halo
Membuat fungsi `cetakHalo(n int)` untuk mencetak kata "Halo"
sebanyak n kali menggunakan rekursi.

### Latihan 2 - Penjumlahan Berurutan
Membuat fungsi `jumlah(n int) int` untuk menghitung hasil
penjumlahan bilangan dari 1 hingga n secara rekursif.

Contoh:
- Input: 5
- Output: 15

### Latihan 3 - Menghitung Banyak Digit
Membuat fungsi `hitungDigit(n int) int` untuk menghitung
jumlah digit dari sebuah bilangan bulat positif.

Contoh:
- Input: 1234
- Output: 4

## Teknologi
- Bahasa pemrograman Go
- Visual Studio Code
- Git dan GitHub

## Cara Menjalankan Program

1. Pastikan Go sudah terinstall.
2. Clone atau download repository ini.
3. Buka folder project di Visual Studio Code.
4. Jalankan program melalui terminal dengan perintah:

```bash
go run main.go
```

## Tujuan
Memahami konsep rekursi, base case, dan pemanggilan fungsi
secara berulang dalam bahasa Go.
