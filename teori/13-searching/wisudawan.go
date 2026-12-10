package main

import "fmt"

const NMAX = 1000

type wisudawan struct {
	nim, nama      string
	eprt, semester int
	ipk            float64
}

type tabWisudawan [NMAX]wisudawan

func bacaData(T *tabWisudawan, n *int) {
	for *n < NMAX {
		w := &T[*n]
		if _, err := fmt.Scan(&w.nim); err != nil || w.nim == "none" {
			return
		}
		fmt.Scan(&w.nama, &w.eprt, &w.semester, &w.ipk)
		*n++
	}
}

func hitung(T tabWisudawan, n int, eprt *int, ipk, rata *float64) {
	*eprt, *ipk = T[0].eprt, T[0].ipk
	total := 0
	for i := 0; i < n; i++ {
		if T[i].eprt > *eprt {
			*eprt = T[i].eprt
		}
		if T[i].ipk < *ipk {
			*ipk = T[i].ipk
		}
		total += T[i].semester
	}
	*rata = float64(total) / float64(n)
}

func main() {
	var T tabWisudawan
	var n, eprt int
	var ipk, rata float64

	bacaData(&T, &n)
	if n == 0 {
		fmt.Println("Tidak ada data")
		return
	}
	hitung(T, n, &eprt, &ipk, &rata)
	fmt.Printf("EPRT tertinggi: %d\nIPK terendah: %.2f\nRata-rata semester: %.2f\n", eprt, ipk, rata)
}