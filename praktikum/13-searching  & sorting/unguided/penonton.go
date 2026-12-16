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