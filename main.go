/*
Program Sistem Kasir dan Inventori Barang (Versi Ringkas)
Mata Kuliah: Berpikir Komputasional dan Pengenalan Pemrograman
*/

package main

import "fmt"

const MAX int = 50
const PPN float64 = 0.11

func main() {
	// Array paralel untuk data inventori
	var kode [MAX]string
	var nama [MAX]string
	var harga [MAX]float64
	var stok [MAX]int
	var jumlahBarang int = 3

	// Inisialisasi 3 data barang awal
	kode[0], nama[0], harga[0], stok[0] = "BRG01", "Beras_5kg", 68000, 10
	kode[1], nama[1], harga[1], stok[1] = "BRG02", "Minyak_2L", 34000, 3
	kode[2], nama[2], harga[2], stok[2] = "BRG03", "Gula_1kg", 17500, 0

	// Variabel rekapitulasi & kontrol
	var totalOmzet float64 = 0
	var totalTransaksi int = 0
	var pilihan int
	var berjalan bool = true

	// 1. Perulangan WHILE-DO (Menu Utama)
	for berjalan {
		fmt.Println("\n=== KASIR & INVENTORI TOKO ===")
		fmt.Println("1. Lihat & Urutkan Stok")
		fmt.Println("2. Tambah / Restock Barang")
		fmt.Println("3. Transaksi Kasir")
		fmt.Println("4. Laporan Penjualan")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu (0-4): ")
		fmt.Scan(&pilihan)

		// 2. Percabangan SWITCH-CASE
		switch pilihan {
		case 1:
			// Urutkan stok terkecil ke terbesar (Nested Loop - Selection Sort)
			for i := 0; i < jumlahBarang-1; i++ {
				var minIdx int = i
				for j := i + 1; j < jumlahBarang; j++ {
					if stok[j] < stok[minIdx] {
						minIdx = j
					}
				}
				kode[i], kode[minIdx] = kode[minIdx], kode[i]
				nama[i], nama[minIdx] = nama[minIdx], nama[i]
				harga[i], harga[minIdx] = harga[minIdx], harga[i]
				stok[i], stok[minIdx] = stok[minIdx], stok[i]
			}

			// Tampilkan tabel stok (Perulangan FOR-TO-DO)
			fmt.Println("\n--- DAFTAR STOK (URUT STOK TERSEDIKIT) ---")
			for i := 0; i < jumlahBarang; i++ {
				var status string
				// Percabangan IF - ELSE IF - ELSE
				if stok[i] == 0 {
					status = "HABIS"
				} else if stok[i] < 5 {
					status = "MENIPIS"
				} else {
					status = "AMAN"
				}
				fmt.Printf("%s | %-12s | Rp %-7.0f | Stok: %-2d (%s)\n", kode[i], nama[i], harga[i], stok[i], status)
			}

		case 2:
			var inKode string
			var idx int = -1
			fmt.Print("\nMasukkan Kode Barang: ")
			fmt.Scan(&inKode)

			// Cari kode dari indeks belakang ke depan (Perulangan FOR-DOWNTO-DO)
			for i := jumlahBarang - 1; i >= 0; i-- {
				if kode[i] == inKode {
					idx = i
				}
			}

			// Percabangan Bersarang (NESTED-IF)
			if idx != -1 {
				var tambah int
				// Perulangan REPEAT-UNTIL untuk validasi
				for {
					fmt.Printf("Restock %s (Stok: %d). Tambah jumlah (> 0): ", nama[idx], stok[idx])
					fmt.Scan(&tambah)
					if tambah > 0 {
						break
					}
					fmt.Println("Error: Jumlah harus lebih dari 0!")
				}
				stok[idx] += tambah
				fmt.Println("Stok berhasil diperbarui!")
			} else {
				if jumlahBarang >= MAX {
					fmt.Println("Error: Kapasitas penuh!")
				} else {
					kode[jumlahBarang] = inKode
					fmt.Print("Nama Barang (tanpa spasi): ")
					fmt.Scan(&nama[jumlahBarang])
					fmt.Print("Harga Jual: ")
					fmt.Scan(&harga[jumlahBarang])
					fmt.Print("Stok Awal: ")
					fmt.Scan(&stok[jumlahBarang])
					jumlahBarang++
					fmt.Println("Barang baru berhasil disimpan!")
				}
			}

		case 3:
			var subtotal float64 = 0
			var adaItem bool = false
			var lagi byte = 'y' // Tipe data karakter (char/byte)

			// Loop keranjang belanja menggunakan operator logika OR (||)
			for lagi == 'y' || lagi == 'Y' {
				var beliKode string
				var qty int
				var idx int = -1

				fmt.Print("\nKode Barang dibeli: ")
				fmt.Scan(&beliKode)

				for i := 0; i < jumlahBarang; i++ {
					if kode[i] == beliKode {
						idx = i
					}
				}

				if idx == -1 {
					fmt.Println("Error: Kode tidak ditemukan!")
				} else {
					fmt.Printf("%s - Rp %.0f (Stok: %d) | Jumlah beli: ", nama[idx], harga[idx], stok[idx])
					fmt.Scan(&qty)

					// Operator logika AND (&&) untuk validasi stok
					if qty > 0 && qty <= stok[idx] {
						stok[idx] -= qty
						subtotal += harga[idx] * float64(qty)
						adaItem = true
						fmt.Println("Item masuk keranjang.")
					} else {
						fmt.Println("Error: Jumlah tidak valid atau stok kurang!")
					}
				}

				fmt.Print("Tambah barang lagi? (y/n): ")
				fmt.Scanf("\n%c", &lagi)
			}

			// Operator logika NOT (!) & percabangan pembayaran
			if !adaItem {
				fmt.Println("Transaksi dibatalkan.")
			} else {
				var diskon float64 = 0
				if subtotal >= 100000 {
					diskon = subtotal * 0.10
				}
				var pajak float64 = (subtotal - diskon) * PPN
				var totalBayar float64 = (subtotal - diskon) + pajak

				// Operator DIV (/) dan MODULO (%) untuk hitung poin (1 poin tiap Rp 25.000)
				var poin int = int(totalBayar) / 25000
				var sisaPoin int = 25000 - (int(totalBayar) % 25000)

				fmt.Printf("\nSubtotal: Rp %.0f | Diskon: Rp %.0f | PPN: Rp %.0f\n", subtotal, diskon, pajak)
				fmt.Printf("TOTAL BAYAR: Rp %.0f (Dapat %d poin, kurang Rp %d untuk +1 poin)\n", totalBayar, poin, sisaPoin)

				var bayar float64
				for {
					fmt.Print("Uang Tunai: Rp ")
					fmt.Scan(&bayar)
					if bayar >= totalBayar {
						break
					}
					fmt.Println("Error: Uang pembayaran kurang!")
				}

				fmt.Printf("Kembalian: Rp %.0f\n", bayar-totalBayar)
				totalOmzet += totalBayar
				totalTransaksi++
			}

		case 4:
			fmt.Println("\n--- LAPORAN PENJUALAN ---")
			fmt.Println("Total Transaksi :", totalTransaksi)
			fmt.Printf("Total Omzet     : Rp %.0f\n", totalOmzet)

		case 0:
			fmt.Println("Program selesai.")
			berjalan = false

		default:
			fmt.Println("Error: Menu tidak valid!")
		}
	}
}