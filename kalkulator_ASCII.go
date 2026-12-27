package main

import "fmt"

func main() {

	var kode1, kode2 int
	var operasi string
	var ulang string

	for {
		fmt.Println("==== KAlKULATOR ASCII ====")
		fmt.Print("Masukan Kode Pertama: ")
		fmt.Scan(&kode1) //Input kode ASCII
		fmt.Print("Masukan Kode Kedua: ")
		fmt.Scan(&kode2) //Input kode ASCII
		fmt.Println()
		//Melakukan percabangan
		//Percabangan hexadecimal
		if kode1 >= 30 && kode1 <= 39 && kode2 >= 30 && kode2 <= 39 {
			//Konversi kode ASCII hexadecimal
			a := kode1 - 30
			b := kode2 - 30

			fmt.Println("==== OPERASI +, -, *, / ====")
			fmt.Print("Masukan Operasi: ") 
			fmt.Scan(&operasi)// Input operasi
			fmt.Println()
			//Melakukan operasi sesuai input user
			if operasi == "+" {
				fmt.Println("Hasil Konversi HEX 1: ", a)
				fmt.Println("Hasil Konversi HEX 2: ", b)
				fmt.Println("Hasil:", a + b)
			} else if operasi == "-" {
				fmt.Println("Hasil Konversi HEX 1: ", a)
				fmt.Println("Hasil Konversi HEX 2: ", b)
				fmt.Println("Hasil:", a - b)
			} else if operasi == "*" {
				fmt.Println("Hasil Konversi HEX 1: ", a)
				fmt.Println("Hasil Konversi HEX 2: ", b)
				fmt.Println("Hasil:", a * b)
			} else if operasi == "/" {
				fmt.Println("Hasil Konversi HEX 1: ", a)
				fmt.Println("Hasil Konversi HEX 2: ", b)
				if b == 0 {
					fmt.Println("EROR: Pembagian dengan nol tidak diperbolehkan!")
				} else {
					fmt.Printf("Hasil: %.2f\n ", float64(a) / float64(b))} //%.2f Dua angka di belakang koma /n untuk menambahkan line selanjutnya
			} else {
				fmt.Println("Operasi tidak valid")
			}

		//Percabangan decimal
		} else if kode1 >= 48 && kode1 <= 57 && kode2 >= 48 && kode2 <= 57 {
			//Konversi kode ASCII decimal
			a := kode1 - 48
			b := kode2 - 48

			fmt.Println("==== OPERASI +, -, *, / ====")
			fmt.Print("Masukan Operasi: ") 
			fmt.Scan(&operasi)// Input operasi
			fmt.Println()
			//Melakukan operasi sesuai input user
			if operasi == "+" {
				fmt.Println("Hasil Konversi DES 1: ", a)
				fmt.Println("Hasil Konversi DES 2: ", b)
				fmt.Println("Hasil:", a + b)
			} else if operasi == "-" {
				fmt.Println("Hasil Konversi DES 1: ", a)
				fmt.Println("Hasil Konversi DES 2: ", b)
				fmt.Println("Hasil:", a - b)
			} else if operasi == "*" {
				fmt.Println("Hasil Konversi DES 1: ", a)
				fmt.Println("Hasil Konversi DES 2: ", b)
				fmt.Println("Hasil:", a * b)
			} else if operasi == "/" {
				fmt.Println("Hasil Konversi DES 1: ", a)
				fmt.Println("Hasil Konversi DES 2: ", b)
				if b == 0 {
					fmt.Println("EROR: Pembagian dengan nol tidak diperbolehkan!")
				} else {
					fmt.Printf("Hasil: %.2f\n ", float64(a) / float64(b))}//%.2f Dua angka di belakang koma /n untuk menambahkan line selanjutnya
			} else {
				fmt.Println("Operasi tidak valid")
			}

		//Percabangan octal
		} else if kode1 >= 60 && kode1 <= 71 && kode2 >= 60 && kode2 <= 71 {
			//Konversi kode ASCII octal
			//Mengubah nilai octal ke decimal
			d1 := (kode1/10)*8 + kode1%10 
			d2 := (kode2/10)*8 + kode2%10 
			//Mengkonversi kode ASCII 
			a := d1 - 48 
			b := d2 - 48

			fmt.Println("==== OPERASI +, -, *, / ====")
			fmt.Print("Masukan Operasi: ") 
			fmt.Scan(&operasi)// Input operasi
			fmt.Println()
			if operasi == "+" {
				fmt.Println("Hasil Konversi OKT 1: ", a)
				fmt.Println("Hasil Konversi OKT 2: ", b)
				fmt.Println("Hasil:", a + b)
			} else if operasi == "-" {
				fmt.Println("Hasil Konversi OKT 1: ", a)
				fmt.Println("Hasil Konversi OKT 2: ", b)
				fmt.Println("Hasil:", a - b)
			} else if operasi == "*" {
				fmt.Println("Hasil Konversi OKT 1: ", a)
				fmt.Println("Hasil Konversi OKT 2: ", b)
				fmt.Println("Hasil:", a * b)
			} else if operasi == "/" {
				fmt.Println("Hasil Konversi OKT 1: ", a)
				fmt.Println("Hasil Konversi OKT 2: ", b)
				if b == 0 {
					fmt.Println("EROR: Pembagian dengan nol tidak diperbolehkan!")
				} else {
					fmt.Printf("Hasil: %.2f\n ", float64(a) / float64(b))}//%.2f Dua angka di belakang koma /n untuk menambahkan line selanjutnya
			} else {
				fmt.Println("Operasi tidak valid")
			}

		} else if kode1 >= 110000 && kode1 <= 111001 && kode2 >= 110000 && kode2 <= 111001 {
			//Konversi kode ASCII Biner
			//Melakukan perulangan kode1
			a := 0
			for nilai := 1; kode1 > 0; nilai *= 2 {
			a += kode1 % 10 * nilai
			kode1 /= 10
			}
			//Melakukan perulangan kode2
			b := 0
			for nilai := 1; kode2 > 0; nilai *= 2 {
			b += kode2 % 10 * nilai
			kode2 /= 10
			}
			//Menggunkan hasil a dan b untuk melakukan pengurangan
			a -= 48
			b -= 48

			fmt.Println("==== OPERASI +, -, *, / ====")
			fmt.Print("Masukan Operasi: ") 
			fmt.Scan(&operasi)// Input operasi
			fmt.Println()
			if operasi == "+" {
				fmt.Println("Hasil Konversi BIN 1: ", a)
				fmt.Println("Hasil Konversi BIN 2: ", b)
				fmt.Println("Hasil:", a + b)
			} else if operasi == "-" {
				fmt.Println("Hasil Konversi BIN 1: ", a)
				fmt.Println("Hasil Konversi BIN 2: ", b)
				fmt.Println("Hasil:", a - b)
			} else if operasi == "*" {
				fmt.Println("Hasil Konversi BIN 1: ", a)
				fmt.Println("Hasil Konversi BIN 2: ", b)
				fmt.Println("Hasil:", a * b)
			} else if operasi == "/" {
				fmt.Println("Hasil Konversi BIN 1: ", a)
				fmt.Println("Hasil Konversi BIN 2: ", b)
				if b == 0 {
					fmt.Println("EROR: Pembagian dengan nol tidak diperbolehkan!")
				} else {
					fmt.Printf("Hasil: %.2f\n ", float64(a) / float64(b))}//%.2f Dua angka di belakang koma /n untuk menambahkan line selanjutnya
			} else {
				fmt.Println("Operasi tidak valid")
			}
		
		} else {	
			fmt.Println("EROR: Kode ASCII tidak valid!")
		}
		
		//Melakukan perhitungan ulang 
		fmt.Println()
		fmt.Print("Mau melakukan perhitungan lagi? (Ya/Tidak) ")
		fmt.Scan(&ulang)
		
		if ulang != "ya" && ulang != "YA" && ulang != "Ya" {
			fmt.Println("Terima kasih!")
			break // keluar dari perulangan
		}
		fmt.Println()
	}
	
}