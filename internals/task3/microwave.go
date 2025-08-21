package task3

import (
	"fmt"
	"sync"
	"time"
)

func Microwave(Antrian chan struct{ Nama, Makanan string }, selesai chan bool, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case panaskan := <-Antrian:
			time.Sleep(1 * time.Second)
			fmt.Printf("Memanaskan %s Milik %s \n", panaskan.Makanan, panaskan.Nama)
			time.Sleep(1 * time.Second)
			fmt.Printf("%s Milik %s Selesai dipanaskan \n", panaskan.Makanan, panaskan.Nama)
		case <-selesai:
			time.Sleep(400 * time.Millisecond)
			fmt.Println("Mematikan microwave...")
			time.Sleep(400 * time.Millisecond)
			return
		}
	}
}
