package main

import "fmt"

const NMAX = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rata := float64(total) / float64(n)

	count := 0
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rata {
			count++
		}
	}
	return count
}

func main() {
	var T TabPeserta
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	b := idxTerbaik(T, n)
	r := idxTerendah(T, n)

	fmt.Println("Peserta terbaik:")
	fmt.Println(T[b].id, T[b].nama, T[b].nilai, T[b].durasi)
	fmt.Println("Peserta dengan nilai terendah:")
	fmt.Println(T[r].id, T[r].nama, T[r].nilai, T[r].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:", diAtasRata(T, n))
}