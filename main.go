/*
Program Sistem Kasir & Stok Toko (Versi Final Sederhana)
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
		fmt.Println("\n=== KASIR TOKO ===")
		fmt.Println("1. Lihat Stok")
		fmt.Println("2. Tambah Stok")
		fmt.Println("3. Transaksi Kasir")
		fmt.Println("4. Laporan")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih (0-4): ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			fmt.Println("\n--- DAFTAR STOK ---")
			fmt.Printf("1. %s | Rp %.0f | Stok: %d\n", nama1, harga1, stok1)
			fmt.Printf("2. %s | Rp %.0f | Stok: %d\n", nama2, harga2, stok2)
			fmt.Printf("3. %s | Rp %.0f | Stok: %d\n", nama3, harga3, stok3)

		case 2:
			var nomor, tambah int
			fmt.Print("Pilih nomor barang (1-3): ")
			fmt.Scan(&nomor)
			fmt.Print("Jumlah tambah stok: ")
			fmt.Scan(&tambah)

			// Percabangan IF - ELSE IF - ELSE
			if tambah <= 0 {
				fmt.Println("Error: Jumlah harus lebih dari 0!")
			} else if nomor == 1 {
				stok1 = stok1 + tambah
				fmt.Println("Stok", nama1, "sekarang:", stok1)
			} else if nomor == 2 {
				stok2 = stok2 + tambah
				fmt.Println("Stok", nama2, "sekarang:", stok2)
			} else if nomor == 3 {
				stok3 = stok3 + tambah
				fmt.Println("Stok", nama3, "sekarang:", stok3)
			} else {
				fmt.Println("Error: Nomor barang hanya 1-3!")
			}

		case 3:
			var nomor, qty int
			var hargaPilih float64
			var stokCukup bool = false

			fmt.Print("Nomor barang dibeli (1-3): ")
			fmt.Scan(&nomor)
			fmt.Print("Jumlah beli: ")
			fmt.Scan(&qty)

			// Cek nomor dan stok barang
			if nomor == 1 && qty > 0 && qty <= stok1 {
				stok1 = stok1 - qty
				hargaPilih = harga1
				stokCukup = true
			} else if nomor == 2 && qty > 0 && qty <= stok2 {
				stok2 = stok2 - qty
				hargaPilih = harga2
				stokCukup = true
			} else if nomor == 3 && qty > 0 && qty <= stok3 {
				stok3 = stok3 - qty
				hargaPilih = harga3
				stokCukup = true
			}

			// Percabangan Bersarang (NESTED-IF)
			if !stokCukup {
				fmt.Println("Error: Nomor salah, jumlah tidak valid, atau stok habis!")
			} else {
				var subtotal float64 = hargaPilih * float64(qty)
				var diskon float64 = 0
				if subtotal >= 100000 { // IF-THEN di dalam ELSE
					diskon = subtotal * 0.10
				}
				var pajak float64 = (subtotal - diskon) * PPN
				var total float64 = (subtotal - diskon) + pajak

				fmt.Printf("Subtotal : Rp %.0f\n", subtotal)
				fmt.Printf("Diskon   : Rp %.0f\n", diskon)
				fmt.Printf("PPN 11%%  : Rp %.0f\n", pajak)
				fmt.Printf("TOTAL    : Rp %.0f\n", total)

				var bayar float64
				fmt.Print("Uang Tunai: Rp ")
				fmt.Scan(&bayar)

				if bayar < total { // IF-ELSE di dalam ELSE
					fmt.Println("Error: Uang kurang! Transaksi dibatalkan.")
				} else {
					fmt.Printf("Kembalian: Rp %.0f\n", bayar-total)
					totalOmzet = totalOmzet + total
					totalTransaksi++
				}
			}

		case 4:
			fmt.Println("\n--- LAPORAN ---")
			fmt.Println("Total Transaksi:", totalTransaksi)
			fmt.Printf("Total Omzet    : Rp %.0f\n", totalOmzet)

		case 0:
			var konfirmasi byte // Tipe data char (byte)
			fmt.Print("Yakin keluar? (y/n): ")
			fmt.Scanf("\n%c", &konfirmasi)
			if konfirmasi == 'y' || konfirmasi == 'Y' {
				fmt.Println("Selesai.")
				berjalan = false
			}

		default:
			fmt.Println("Error: Pilihan tidak valid!")
		}
	}
}