package main

import "fmt"

const NMAX = 100

type Monster struct {
	nama                       string
	hp, attack, defense, speed int
}

type TabMonster [NMAX]Monster

func analisis(T TabMonster, n int, x string, namaMax, namaMin, hasil *string) {
	iMax, iMin, iCari := 0, 0, -1

	for i := 0; i < n; i++ {
		if T[i].hp > T[iMax].hp {
			iMax = i
		}
		if T[i].hp < T[iMin].hp {
			iMin = i
		}
		if iCari == -1 && T[i].nama == x {
			iCari = i
		}
	}

	*namaMax = T[iMax].nama
	*namaMin = T[iMin].nama
	if iCari == -1 {
		*hasil = "Monster tidak ditemukan"
	} else {
		m := T[iCari]
		*hasil = fmt.Sprintf("%s %d %d %d %d", m.nama, m.hp, m.attack, m.defense, m.speed)
	}
}

func main() {
	var T TabMonster
	var n int
	var x, namaMax, namaMin, hasil string

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].hp, &T[i].attack, &T[i].defense, &T[i].speed)
	}
	fmt.Scan(&x)

	analisis(T, n, x, &namaMax, &namaMin, &hasil)
	fmt.Println(namaMax)
	fmt.Println(namaMin)
	fmt.Println(hasil)
}