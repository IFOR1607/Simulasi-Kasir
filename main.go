/*
Program Sistem Kasir & Stok Toko (Versi Final Sederhana - Tampilan Terminal Rapi)
*/

package main

import "fmt"

const PPN float64 = 0.11

func main() {
	// Data 3 barang tetap (tanpa array)
	var nama1, nama2, nama3 string = "Beras_5kg", "Minyak_2L", "Gula_1kg"
	var harga1, harga2, harga3 float64 = 68000, 34000, 17500
	var stok1, stok2, stok3 int = 10, 3, 0

	var totalOmzet float64 = 0
	var totalTransaksi int = 0
	var pilihan int	
	var berjalan bool = true

	// Perulangan WHILE-DO (Menu Utama)
	for berjalan {
		fmt.Println("\n╔════════════════════════════════════╗")
		fmt.Println("║      SISTEM KASIR & STOK TOKO      ║")
		fmt.Println("╠════════════════════════════════════╣")
		fmt.Println("║  [1] Lihat Daftar Stok             ║")
		fmt.Println("║  [2] Tambah Stok Barang            ║")
		fmt.Println("║  [3] Transaksi Kasir               ║")
		fmt.Println("║  [4] Laporan Penjualan             ║")
		fmt.Println("║  [0] Keluar Program                ║")
		fmt.Println("╚════════════════════════════════════╝")

		pilihan = -1
		fmt.Print(" ➤ Pilih menu (0-4): ")
		_, err := fmt.Scan(&pilihan)
		var sisa string
		fmt.Scanln(&sisa)
		if err != nil || sisa != "" {
			pilihan = -1
		}

		switch pilihan {
		case 1:
			fmt.Println("\n┌──────────────────────────────────────────┐")
			fmt.Println("│               DAFTAR STOK                │")
			fmt.Println("├────┬─────────────┬──────────────┬────────┤")
			fmt.Println("│ No │ Nama Barang │ Harga        │  Stok  │")
			fmt.Println("├────┼─────────────┼──────────────┼────────┤")
			fmt.Printf("│  1 │ %-11s │ Rp %9.0f │ %6d │\n", nama1, harga1, stok1)
			fmt.Printf("│  2 │ %-11s │ Rp %9.0f │ %6d │\n", nama2, harga2, stok2)
			fmt.Printf("│  3 │ %-11s │ Rp %9.0f │ %6d │\n", nama3, harga3, stok3)
			fmt.Println("└────┴─────────────┴──────────────┴────────┘")

		case 2:
			fmt.Println("\n┌────────────────────────────────────┐")
			fmt.Println("│         TAMBAH STOK BARANG         │")
			fmt.Println("└────────────────────────────────────┘")
			var nomor, tambah int
			fmt.Print(" ➤ Pilih nomor barang (1-3): ")
			_, err := fmt.Scan(&nomor)
			var sisaNomor string
			fmt.Scanln(&sisaNomor)
			if err != nil || sisaNomor != "" {
				nomor = -1
			}

			if nomor < 1 || nomor > 3 {
				fmt.Println(" [!] Error: Nomor barang harus angka 1-3 (bukan huruf)!")
			} else {
				fmt.Print(" ➤ Jumlah tambah stok      : ")
				_, err = fmt.Scan(&tambah)
				var sisaTambah string
				fmt.Scanln(&sisaTambah)
				if err != nil || sisaTambah != "" {
					tambah = 0
				}

				if tambah <= 0 {
					fmt.Println(" [!] Error: Jumlah harus angka lebih dari 0 (bukan huruf)!")
				} else if nomor == 1 {
					stok1 = stok1 + tambah
					fmt.Printf(" [✓] Berhasil! Stok %s sekarang: %d\n", nama1, stok1)
				} else if nomor == 2 {
					stok2 = stok2 + tambah
					fmt.Printf(" [✓] Berhasil! Stok %s sekarang: %d\n", nama2, stok2)
				} else if nomor == 3 {
					stok3 = stok3 + tambah
					fmt.Printf(" [✓] Berhasil! Stok %s sekarang: %d\n", nama3, stok3)
				}
			}

		case 3:
			fmt.Println("\n┌────────────────────────────────────┐")
			fmt.Println("│          TRANSAKSI KASIR           │")
			fmt.Println("└────────────────────────────────────┘")
			var nomor, qty int
			var hargaPilih float64
			var stokCukup bool = false

			fmt.Print(" ➤ Nomor barang dibeli (1-3): ")
			_, err := fmt.Scan(&nomor)
			var sisaNomor string
			fmt.Scanln(&sisaNomor)
			if err != nil || sisaNomor != "" {
				nomor = -1
			}

			if nomor < 1 || nomor > 3 {
				fmt.Println(" [!] Error: Nomor barang harus angka 1-3 (bukan huruf)!")
			} else {
				fmt.Print(" ➤ Jumlah beli              : ")
				_, err = fmt.Scan(&qty)
				var sisaQty string
				fmt.Scanln(&sisaQty)
				if err != nil || sisaQty != "" {
					qty = 0
				}

				if qty <= 0 {
					fmt.Println(" [!] Error: Jumlah beli harus angka lebih dari 0 (bukan huruf)!")
				} else {
					// 1. Cek stok saja dulu (jangan kurangi stok sebelum bayar berhasil)
					if nomor == 1 && qty <= stok1 {
						hargaPilih = harga1
						stokCukup = true
					} else if nomor == 2 && qty <= stok2 {
						hargaPilih = harga2
						stokCukup = true
					} else if nomor == 3 && qty <= stok3 {
						hargaPilih = harga3
						stokCukup = true
					}

					// Percabangan Bersarang (NESTED-IF)
					if !stokCukup {
						fmt.Println(" [!] Error: Stok barang tidak mencukupi atau habis!")
					} else {
						var subtotal float64 = hargaPilih * float64(qty)
						var diskon float64 = 0
						if subtotal >= 100000 { // IF-THEN di dalam ELSE
							diskon = subtotal * 0.10
						}
						var pajak float64 = (subtotal - diskon) * PPN
						var total float64 = (subtotal - diskon) + pajak

						fmt.Println("\n┌────────── RINCIAN BELANJA ─────────┐")
						fmt.Printf("│  Subtotal   : Rp %14.0f    │\n", subtotal)
						fmt.Printf("│  Diskon 10%% : Rp %14.0f    │\n", diskon)
						fmt.Printf("│  PPN 11%%    : Rp %14.0f    │\n", pajak)
						fmt.Println("├────────────────────────────────────┤")
						fmt.Printf("│  TOTAL      : Rp %14.0f    │\n", total)
						fmt.Println("└────────────────────────────────────┘")

						var bayar float64
						fmt.Print(" ➤ Uang Tunai: Rp ")
						_, err = fmt.Scan(&bayar)
						var sisaBayar string
						fmt.Scanln(&sisaBayar)
						if err != nil || sisaBayar != "" {
							bayar = -1
						}

						if bayar < total { // IF-ELSE di dalam ELSE
							fmt.Println(" [!] Error: Uang kurang atau bukan angka valid! Transaksi dibatalkan.")
						} else {
							// 2. Pembayaran sukses -> baru kurangi stok di sini
							if nomor == 1 {
								stok1 = stok1 - qty
							} else if nomor == 2 {
								stok2 = stok2 - qty
							} else if nomor == 3 {
								stok3 = stok3 - qty
							}

							fmt.Println(" ────────────────────────────────────")
							fmt.Printf(" [✓] Kembalian : Rp %.0f\n", bayar-total)
							fmt.Println(" [✓] Transaksi berhasil dicatat!")
							totalOmzet = totalOmzet + total
							totalTransaksi++
						}
					}
				}
			}

		case 4:
			fmt.Println("\n┌────────────────────────────────────┐")
			fmt.Println("│         LAPORAN PENJUALAN          │")
			fmt.Println("├────────────────────────────────────┤")
			fmt.Printf("│  Total Transaksi : %-14d  │\n", totalTransaksi)
			fmt.Printf("│  Total Omzet     : Rp %-11.0f  │\n", totalOmzet)
			fmt.Println("└────────────────────────────────────┘")

		case 0:
			var inputStr string
			var konfirmasi byte // Tipe data char (tetap ada!)

			fmt.Print("\n ➤ Yakin keluar? (y/n): ")
			fmt.Scan(&inputStr)

			// Cek panjang input agar tidak salah baca "yaaa" atau "abcd"
			if len(inputStr) == 1 {
				konfirmasi = inputStr[0]
			} else {
				konfirmasi = 'x' // Selain y atau n
			}

			if konfirmasi == 'y' || konfirmasi == 'Y' {
				fmt.Println("\n╔════════════════════════════════════╗")
				fmt.Println("║  Terima kasih! Program selesai.    ║")
				fmt.Println("╚════════════════════════════════════╝")
				berjalan = false
			} else if konfirmasi == 'n' || konfirmasi == 'N' {
				fmt.Println(" [i] Batal keluar. Kembali ke menu utama.")
			} else {
				fmt.Println(" [!] Error: Input tidak valid! Masukkan hanya 'y' atau 'n'.")
			}

		default:
			fmt.Println(" [!] Error: Pilihan tidak valid!")
		}
	}
}