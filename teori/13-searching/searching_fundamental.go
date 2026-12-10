package main

const nMax = 1000

type TabInt [nMax]int

func main() {
	var data := TabInt{18, 7, 25, 7, 12, 31}
	n := 6
	aktif := data[:n]

	fmt.Println("Jumlah Data pada Variabel Aktif Adalah : ", len(aktif))
}