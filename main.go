package main

import (
	"fmt"
	"sync"

	"github.com/m16yusuf/w8d3-mtgo/internals/task1"
	"github.com/m16yusuf/w8d3-mtgo/internals/task2"
	"github.com/m16yusuf/w8d3-mtgo/internals/task3"
)

func main() {
	fmt.Println("=============================================================")
	fmt.Println("======================= { Task 1 } ==========================")
	var wg sync.WaitGroup
	wg.Add(1)
	go task1.BangunTidur(&wg)
	wg.Wait()
	wg.Add(1)
	go task1.MandiPagi(&wg)
	wg.Wait()
	wg.Add(1)
	go task1.Sarapan(&wg)
	wg.Wait()
	wg.Add(1)
	go task1.Ngopi(&wg)
	wg.Wait()
	wg.Add(1)
	go task1.Berangkat(&wg)
	wg.Wait()

	fmt.Println("=============================================================")
	fmt.Println("======================= { Task 2 } ==========================")
	dummy := []struct {
		Nama  string
		Pesan string
	}{{Nama: "Yusuf", Pesan: "Jangan lupa cucian..."},
		{Nama: "Anisa", Pesan: "jangan main game mulu"},
		{Nama: "Yusuf", Pesan: "Besok pagi gada dirumah, rapat sama pak rw"},
		{Nama: "Yusuf", Pesan: "Minggu service mesin cuci"},
		{Nama: "Anisa", Pesan: "Telur abis jangan lupa "},
	}
	var wg2 sync.WaitGroup
	Message := make(chan struct{ Nama, Pesan string })
	isClose := make(chan bool)

	wg2.Add(1)
	go task2.WriteOnBoard(Message, &wg2, isClose)

	for _, dataDummy := range dummy {
		// Message <- dataDummy
		task2.PengirimPesan(Message, dataDummy)
	}
	isClose <- true
	wg2.Wait()

	fmt.Println("=============================================================")
	fmt.Println("======================= { Task 3 } ==========================")
	antrianMicrowave := []struct {
		Nama    string
		Makanan string
	}{{Nama: "Andi", Makanan: "Pop-corn"}, {Nama: "Asep", Makanan: "Salad"},
		{Nama: "Alex", Makanan: "Ubi bakar"}, {Nama: "Andi", Makanan: "Tahu Sumedang"}}

	var wg3 sync.WaitGroup
	Antrian := make(chan struct{ Nama, Makanan string })
	isMatiksn := make(chan bool)

	wg3.Add(1)
	go task3.Microwave(Antrian, isMatiksn, &wg3)

	for _, dataAntrian := range antrianMicrowave {
		Antrian <- dataAntrian
	}
	isMatiksn <- true
	wg3.Wait()
}
