<<<<<<< HEAD
package main 
import "fmt"


const MAX int = 50
const PPN float64 = 0.11

func main() {
	fmt.Println("=== PILIH OPSI YANG ADA ===")
	fmt.Println(" === 1 / 2 / 3 / 4 ===")

	var kode [MAX] string
	var nama [MAX] string
	var harga[MAX] int
	var stok[MAX] int
	var jumlahBarang int = 3

	kode[0], nama[0], harga[0], stok[0] = "ABC01", "Mouse Gemink", 120000, 54
	kode[1], nama[1], harga[1], stok[1] = "ABC02", "Mouse ergonomis", 120000, 92
	kode[2], nama[2], harga[2], stok[2] = "ABC03", "Mouse butut", 120000, 112
	

	var berjalan bool = true
	for berjalan {
		var opsi int
		fmt.Scan(&opsi)
		
		switch opsi {
			case 1: 
				fmt.Println("anda memilih opsi 1")
				for i:= 0; i < jumlahBarang - 1; i++ {
					var minIdx = i
					
				}
				
			case 2: 
				fmt.Println("anda memilih opsi 2")
				
			case 3: 
				fmt.Println("anda memilih opsi 3")
				
			case 4: 
				fmt.Println("anda memilih opsi 4")
				
			case 5: 
				fmt.Println("program selesai")
				berjalan = false
			
		}
	}
}

