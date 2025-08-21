package task1

import (
	"fmt"
	"sync"
	"time"
)

func BangunTidur(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Bangun tidur...")
	time.Sleep(1 * time.Second)
	fmt.Println("Beranjak dari kasur...")
	time.Sleep(1 * time.Second)
	fmt.Println("Merapikan tempat tidur...")
	time.Sleep(1 * time.Second)
	fmt.Println("Selesai merapikan tempat tidur.")
}

func MandiPagi(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Bersiap-siap mandi...")
	time.Sleep(1 * time.Second)
	fmt.Println("Masuk kamar mandi...")
	time.Sleep(1 * time.Second)
	fmt.Println("Gosok gigi...")
	time.Sleep(1 * time.Second)
	fmt.Println("Buka baju")
	time.Sleep(1 * time.Second)
	fmt.Println("Keramas...")
	time.Sleep(1 * time.Second)
	fmt.Println("Cuci muka pake sabun...")
	time.Sleep(1 * time.Second)
	fmt.Println("Basuh seluruh badan dengan sabun")
	time.Sleep(1 * time.Second)
	fmt.Println("Bilas semua sabun")
	time.Sleep(1 * time.Second)
	fmt.Println("handukan")
	time.Sleep(1 * time.Second)
	fmt.Println("Pakai baju")
	time.Sleep(1 * time.Second)
	fmt.Println("selesai mandi")
}

func Sarapan(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Beli nasi uduk")
	time.Sleep(1 * time.Second)
	fmt.Println("Makan nasi uduk")
	time.Sleep(1 * time.Second)
	fmt.Println("Selesai")
}

func Ngopi(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Pingin ngopi")
	time.Sleep(1 * time.Second)
	fmt.Println("Masak aerrr...")
	time.Sleep(1 * time.Second)
	fmt.Println("masukan kopi bubuk")
	time.Sleep(1 * time.Second)
	fmt.Println("tuangkan air panas")
	time.Sleep(1 * time.Second)
	fmt.Println("aduk...")
	time.Sleep(1 * time.Second)
	fmt.Println("selesai bikin kopi")
}

func Berangkat(wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(1 * time.Second)
	fmt.Println("Berangkat kerja...")
}
