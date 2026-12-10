package main

import "fmt"

const NMAX = 100

type Pembalap struct {
	nama     string
	waktuLap float64
	topSpeed int
	pitStop  int
	poin     int
}

type tabPembalap [NMAX]Pembalap

func cariEkstrim(T tabPembalap, n int) (namaMax, namaMin string, tercepat Pembalap) {
	var idxMax, idxMin, idxCepat int
	idxMax, idxMin, idxCepat = 0, 0, 0

	for i := 1; i < n; i++ {
		if T[i].topSpeed > T[idxMax].topSpeed {
			idxMax = i
		}
		if T[i].topSpeed < T[idxMin].topSpeed {
			idxMin = i
		}
		if T[i].waktuLap < T[idxCepat].waktuLap {
			idxCepat = i
		}
	}

	namaMax = T[idxMax].nama
	namaMin = T[idxMin].nama
	tercepat = T[idxCepat]
	return
}

func main() {
	var data tabPembalap
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].waktuLap, &data[i].topSpeed,
			&data[i].pitStop, &data[i].poin)
	}

	if n == 0 {
		fmt.Println("Data kosong")
	} else {
		maxSpeed, minSpeed, cepat := cariEkstrim(data, n)
		fmt.Println(maxSpeed)
		fmt.Println(minSpeed)
		fmt.Printf("%s %.2f %d %d %d\n", cepat.nama, cepat.waktuLap,
			cepat.topSpeed, cepat.pitStop, cepat.poin)
	}
}