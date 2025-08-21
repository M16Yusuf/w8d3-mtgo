package main

import (
	"sync"

	"github.com/m16yusuf/w8d3-mtgo/internals/task1"
	"github.com/m16yusuf/w8d3-mtgo/internals/task2"
)

func main() {
	// =============================================================
	// ======================= { TaSK 1 } ==========================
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

	// =============================================================
	// ======================= { TaSK 2 } ==========================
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
}
