# <h1 align="center">Laporan Praktikum Modul 14 - “SEARCHING AND SORTING”</h1>
<p align="center">[Rizky Fadlurrahman Ramadhan] - [109092630002]</p>

## Dasar Teori

### A. Insertion Sort
Insertion Sort mengurutkan array dengan mengambil satu elemen dari bagian yang belum terurut, lalu menyisipkannya ke posisi yang tepat pada bagian yang sudah terurut

### B. Selection Sort
Selection Sort mengurutkan array dengan mencari elemen terkecil pada bagian yang belum terurut, lalu menukarnya ke posisi paling depan bagian tersebut

### C. Binary Search
Binary Search mencari data pada array yang sudah terurut dengan membagi ruang pencarian menjadi dua secara berulang sampai data ditemukan atau `kiri > kanan`

### D. Tipe Bentukan dan Array
Tipe bentukan (`struct`) menggabungkan beberapa atribut dalam satu data, dan array dari tipe bentukan menyimpan sejumlah data tersebut. Pengurutan dan pencarian dapat dilakukan berdasarkan salah satu atributnya. Parameter keluaran dilewatkan dengan pointer

## Guided

### 1. urutcari.go

```go
package main

import "fmt"

// Deklarasi konstanta dan tipe bentukan array statis sesuai spesifikasi soal
const MAX int = 9999

type arrInt [MAX]int

func main() {
	var data arrInt
	var n, q, cari, indeks, langkah int

	// 1. Membaca banyaknya data (N) dan mengisi elemen array
	fmt.Scan(&n)
	inputData(&data, n)

	// 2. Mengurutkan array secara ascending menggunakan Insertion Sort
	insertionSortAsc(&data, n)

	// 3. Menampilkan hasil array yang sudah terurut
	printData(data, n)

	// 4. Membaca banyaknya pencarian (Q) dan melakukan Binary Search untuk tiap angka
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&cari)
		indeks = binarySearch(data, n, cari, &langkah)

		if indeks != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", cari, indeks, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", cari, langkah)
		}
	}
}

// Procedure untuk membaca n buah bilangan bulat ke dalam array A
// Parameter A menggunakan pointer (*arrInt) karena bersifat in/out
func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure untuk menampilkan isi array A[0..n-1]
// Parameter A tanpa pointer karena hanya dibaca (in)
func printData(A arrInt, n int) {
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}

// Procedure untuk mengurutkan array A[0..n-1] secara menaik (ascending)
func insertionSortAsc(A *arrInt, n int) {
	var pass, i, temp int

	// Mulai dari indeks ke-1 karena elemen indeks ke-0 dianggap sudah terurut
	for pass = 1; pass < n; pass++ {
		temp = A[pass] // Simpan nilai yang akan disisipkan
		i = pass

		// Geser elemen-elemen sebelumnya yang lebih besar dari temp ke kanan
		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}

		// Tempatkan temp pada posisi yang tepat
		A[i] = temp
	}
}

// Function untuk mencari nilai x pada array A yang sudah terurut menaik
// Mengembalikan indeks ditemukan atau -1 jika tidak ada, serta menghitung jumlah langkah
func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1
	*langkah = 0 // Inisialisasi jumlah langkah pencarian

	// Pencarian berlanjut selama batas kiri <= kanan dan data belum ditemukan
	for kiri <= kanan && ketemu == -1 {
		*langkah++ // Tambah 1 langkah setiap menghitung dan membandingkan nilai tengah
		tengah = (kiri + kanan) / 2

		if A[tengah] == x {
			ketemu = tengah // Data ditemukan pada indeks tengah
		} else if A[tengah] < x {
			kiri = tengah + 1 // Cari di bagian kanan
		} else {
			kanan = tengah - 1 // Cari di bagian kiri
		}
	}

	return ketemu
}
```

#### Deskripsi
Program mengurutkan n bilangan dengan Insertion Sort, lalu mencari tiap angka yang diminta dengan Binary Search dan menampilkan indeks beserta jumlah langkahnya, atau pesan tidak ditemukan

## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, NomorKursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

func main() {
	var T arrPenonton
	var n, q, k, idx int
	fmt.Scan(&n)
	inputData(&T, n)
	selectionSortKursi(&T, n)
	printData(T, n)
	fmt.Println("=== HASIL PENCARIAN ===")
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&k)
		idx = cariKursi(T, n, k)

		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", k)
		}
	}
}

func inputData(T *arrPenonton, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}
}

func printData(T arrPenonton, n int) {
	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}
}

func selectionSortKursi(T *arrPenonton, n int) {
	var pass, i, idxMin int
	var temp Penonton

	for pass = 0; pass < n-1; pass++ {
		idxMin = pass
		for i = pass + 1; i < n; i++ {
			if T[i].NomorKursi < T[idxMin].NomorKursi {
				idxMin = i
			}
		}
		temp = T[pass]
		T[pass] = T[idxMin]
		T[idxMin] = temp
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1

	for kiri <= kanan && ketemu == -1 {
		tengah = (kiri + kanan) / 2

		if T[tengah].NomorKursi == k {
			ketemu = tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return ketemu
}
```

##### Output
![Screenshot Output Unguided](unguided/output.png)

#### Deskripsi
Program mengurutkan data penonton berdasarkan nomor kursi dengan Selection Sort, menampilkan daftarnya, lalu mencari tiap nomor kursi yang ditanyakan dengan Binary Search untuk menampilkan penonton yang menempati atau kursi kosong

## Kesimpulan
Insertion Sort dan Selection Sort mengurutkan data, dan Binary Search mencari data pada array terurut dengan lebih cepat, termasuk pada array bertipe bentukan berdasarkan salah satu atributnya

## Referensi
1. The Go Authors. (2024). *The Go Programming Language Specification*. https://go.dev/ref/spec
2. Donovan, A. A., & Kernighan, B. W. (2015). *The Go Programming Language*. New York: Addison-Wesley
3. Laboratorium Praktikum Informatika. (2026). *Modul 14: Searching dan Sorting - Algoritma dan Pemrograman 2*. Bandung: Fakultas Informatika, Universitas Telkom