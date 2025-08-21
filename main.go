package main

import (
	"sync"

	"github.com/m16yusuf/w8d3-mtgo/internals/task1"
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
}
