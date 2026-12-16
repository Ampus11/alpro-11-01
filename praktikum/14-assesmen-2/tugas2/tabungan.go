package main

import "fmt"

const NMAX = 366

type tabSaldo [NMAX]int

func bacaData(A *tabSaldo, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cariPerubahan(A tabSaldo, n int, naik, hariNaik, turun, hariTurun *int) {
	*naik = 0
	*hariNaik = -1
	*turun = 0
	*hariTurun = -1

	for i := 1; i < n; i++ {
		selisih := A[i] - A[i-1]

		if selisih > *naik {
			*naik = selisih
			*hariNaik = i + 1
		} else if -selisih > *turun {
			*turun = -selisih
			*hariTurun = i + 1
		}
	}
}

func main() {
	var A tabSaldo
	var n, naik, hariNaik, turun, hariTurun int

	fmt.Scan(&n)
	bacaData(&A, n)
	cariPerubahan(A, n, &naik, &hariNaik, &turun, &hariTurun)

	if hariNaik == -1 {
		fmt.Println("Tidak ada kenaikan saldo")
	} else {
		fmt.Printf("Kenaikan terbesar: %d pada hari ke-%d\n", naik, hariNaik)
	}
	if hariTurun == -1 {
		fmt.Println("Tidak ada penurunan saldo sama sekali")
	} else {
		fmt.Printf("Penurunan terbesar: %d pada hari ke-%d\n", turun, hariTurun)
	}
}