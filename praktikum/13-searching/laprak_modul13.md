# <h1 align="center">Laporan Praktikum Modul 13 - “FIND MIN MAX”</h1>
<p align="center">[Rizky Fadlurrahman Ramadhan] - [109092630002]</p>

## Dasar Teori

### A. Nilai Ekstrim
Nilai ekstrim (terkecil atau terbesar) dicari dengan menelusuri array sekali jalan. Penampung diisi elemen pertama, lalu diperbarui setiap ada elemen yang lebih kecil atau lebih besar. Yang disimpan adalah indeksnya, sehingga posisi dan seluruh data elemen tetap bisa diakses

### B. Nilai Sama dan Elemen Bersyarat
Dengan `<` atau `>` murni, indeks yang pertama muncul dipertahankan saat ada nilai sama. Kriteria tambahan ditulis pada kondisi perbandingan. Jika hanya elemen tertentu yang dihitung, indeks diawali `-1` sebagai penanda belum ada elemen yang memenuhi syarat

### C. Nilai Kedua
Nilai terkecil kedua adalah nilai terkecil yang lebih besar dari minimum (terbesar kedua adalah yang lebih kecil dari maksimum), dicari tanpa mengurutkan array. Penanda boolean menunjukkan apakah nilai tersebut ada

## Guided

### 1. minmax.go

```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
```

#### Deskripsi
Program mencari nilai terkecil dan terbesar beserta indeksnya, lalu nilai terkecil kedua dan terbesar kedua tanpa mengurutkan array. Nilai kedua dikirim lewat pointer bersama penanda `ada`, dan jika semua elemen sama ditampilkan "tidak ada"

## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID, NomorKursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

// indeks penonton kursi ganjil dengan nomor terkecil, atau -1
func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 1 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

// indeks penonton kursi genap dengan nomor terbesar, atau -1
func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	g := idxGanjilMin(T, n)
	if g == -1 {
		fmt.Println("Tidak ada penonton kursi ganjil")
	} else {
		cetakPenonton(T[g])
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	e := idxGenapMax(T, n)
	if e == -1 {
		fmt.Println("Tidak ada penonton kursi genap")
	} else {
		cetakPenonton(T[e])
	}
}
```

##### Output
![Screenshot Output Unguided](unguided/output.png)

#### Deskripsi
Program mencari penonton kursi ganjil dengan nomor terkecil dan kursi genap dengan nomor terbesar. Indeks diawali `-1` sebagai penanda belum ada penonton, sehingga pesan "Tidak ada penonton" dapat ditampilkan

## Kesimpulan
Nilai ekstrim dicari dengan menelusuri array sambil menyimpan indeks elemen terbaik. Kondisi tambahan menangani nilai sama dan elemen bersyarat, sedangkan `-1` atau boolean menandai hasil yang tidak ada. Nilai kedua juga dapat dicari tanpa mengurutkan data

## Referensi
1. The Go Authors. (2024). *The Go Programming Language Specification*. https://go.dev/ref/spec
2. Donovan, A. A., & Kernighan, B. W. (2015). *The Go Programming Language*. New York: Addison-Wesley
3. Laboratorium Praktikum Informatika. (2026). *Modul 13: Find Min Max - Algoritma dan Pemrograman 2*. Bandung: Fakultas Informatika, Universitas Telkom