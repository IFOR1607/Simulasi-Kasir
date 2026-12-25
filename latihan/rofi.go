package main
import "fmt"

func main() {
	var berjalan bool = true
	var opsi int

	// PRODUCT 
	var nama1, nama2, nama3 string = "Beras_5kg", "Minyak_2L", "Gula_1kg"
	var harga1, harga2, harga3 float64 = 68000, 34000, 17500
	var stok1, stok2, stok3 int = 10, 3, 0

	var totalOmzet float64 = 0
	var totalTransaksi int = 0
	


	var pilihan int

	for berjalan {
		fmt.Println("\n=== KASIR TOKO ===")
		fmt.Println("1. Lihat Stok")
		fmt.Println("2. Tambah Stok")
		fmt.Println("3. Transaksi Kasir")
		fmt.Println("4. Laporan")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih (0-4): ")
		fmt.Scan(&opsi)
		

		switch opsi {

			case 1:
				fmt.Println("\n====DAFTAR PRODUK====")
				fmt.Printf("1. %s | Rp. %.0f | %d\n",nama1,harga1,stok1)
				fmt.Printf("2. %s | Rp. %.0f | %d\n",nama2,harga2,stok2)
				fmt.Printf("3. %s | Rp. %.0f | %d\n",nama3,harga3,stok3)
			case 2:
				fmt.Print("Masukan nomor produk: ")
				fmt.Scan(&pilihan)

					if pilihan == 1 {
						var tambahProduk int
						fmt.Print("Masukan nomor produk: ")
						fmt.Scan(&tambahProduk)
						stok1 = stok1 + tambahProduk
					} else if pilihan == 2 {
						var tambahProduk int
						fmt.Scan(&tambahProduk)
						stok2 = stok2 + tambahProduk
					}else if pilihan == 3 {
						var tambahProduk int
						fmt.Scan(&tambahProduk)
						stok3 = stok3 + tambahProduk
					} else {
						fmt.Printf("barang tidak ditemukan")
					}

			case 3:
				var pilihan int
				fmt.Scan(&pilihan)
				
				if pilihan == 1 {
					var jumlahDibeli int
					fmt.Print(nama1," : ", harga1," x " ) 
					fmt.Scan(&jumlahDibeli)
					
						if stok1 >= jumlahDibeli {
							totalTransaksi = harga1 * float64(jumlahDibeli)
							fmt.Println("Total harga :", totalTransaksi) 
							
							var bayar float64
							fmt.Print("Masukan Uang : ")
							fmt.Scan(&bayar)
	
								if bayar >= totalTransaksi {
										
								} else {

								}
						
						} else {
							fmt.Println("Stok Habis!, sisa ",stok1) 
						}

				} else if pilihan == 2 {
					fmt.Println("produk 2")
				} else if pilihan == 3{
					fmt.Println("produk 3")
				} else {
					fmt.Println("produk tidak ditemukan")
				}

			case 4:
				fmt.Printf("\nini adalah Case 3")
			case 0:
				berjalan = false
			}
	}
}