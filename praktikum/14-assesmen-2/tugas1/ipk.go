package main

import "fmt"

type Mahasiswa struct {
	nama                   string
	mk1, mk2, mk3          string
	nilai1, nilai2, nilai3 float64
	ipk                    float64
}

type tabMahasiswa [10]Mahasiswa

func urutBerdasarkanNama(D *tabMahasiswa, n int) {
	for i := 1; i < n; i++ {
		simpan := D[i]
		j := i - 1
		for j >= 0 && D[j].nama > simpan.nama {
			D[j+1] = D[j]
			j = j - 1
		}
		D[j+1] = simpan
	}
}

func cariIpkTertinggi(D tabMahasiswa, n int) int {
	tertinggi := 0
	for i := 1; i < n; i++ {
		if D[i].ipk > D[tertinggi].ipk {
			tertinggi = i
		}
	}
	return tertinggi
}

func cetakData(D tabMahasiswa, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("Mahasiswa ke-%d\n", i+1)
		fmt.Println("Nama :", D[i].nama)
		fmt.Println("Mata Kuliah 1 :", D[i].mk1)
		fmt.Printf("Nilai : %.2f\n", D[i].nilai1)
		fmt.Println("Mata Kuliah 2 :", D[i].mk2)
		fmt.Printf("Nilai : %.2f\n", D[i].nilai2)
		fmt.Println("Mata Kuliah 3 :", D[i].mk3)
		fmt.Printf("Nilai : %.2f\n", D[i].nilai3)
		fmt.Printf("IPK : %.2f\n", D[i].ipk)
		fmt.Println("------------------------------")
	}
}

func main() {
	var data tabMahasiswa
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nama)
		fmt.Scan(&data[i].mk1, &data[i].nilai1)
		fmt.Scan(&data[i].mk2, &data[i].nilai2)
		fmt.Scan(&data[i].mk3, &data[i].nilai3)
		total := data[i].nilai1 + data[i].nilai2 + data[i].nilai3
		data[i].ipk = total / 3
	}

	urutBerdasarkanNama(&data, n)
	cetakData(data, n)

	posisi := cariIpkTertinggi(data, n)
	fmt.Println("===== Mahasiswa dengan IPK Tertinggi =====")
	fmt.Println("Posisi di Daftar ke :", posisi+1)
	fmt.Println("Nama :", data[posisi].nama)
	fmt.Printf("IPK : %.2f\n", data[posisi].ipk)
}