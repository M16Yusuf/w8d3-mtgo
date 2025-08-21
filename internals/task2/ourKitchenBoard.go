package task2

import (
	"fmt"
	"sync"
	"time"
)

// Tampung semua pesan disini sebelum di print
var MessageBoard []struct {
	Nama  string
	Pesan string
}

func WriteOnBoard(channel chan struct{ Nama, Pesan string }, wg *sync.WaitGroup, isclose chan bool) {
	defer wg.Done()
	// setelah perulangan pengiriman channel print semua data yang sudah di tampung
	defer func() {
		for i := range MessageBoard {
			fmt.Printf("Dari : %s Pesan : %s\n", MessageBoard[i].Nama, MessageBoard[i].Pesan)
		}
	}()
	// perulangan pengiriman dari channel
	for {
		select {
		case data := <-channel:
			MessageBoard = append(MessageBoard, data)
			time.Sleep(200 * time.Millisecond)
		case <-isclose:
			fmt.Println("Semua pesan telah diload...")
			time.Sleep(1 * time.Second)
			fmt.Println("Menampilkan semua pesan...")
			time.Sleep(1 * time.Second)
			return
		}
	}
}

func PengirimPesan(channel chan struct{ Nama, Pesan string }, data struct{ Nama, Pesan string }) {
	channel <- data
}
