package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

// Pemain menyimpan data profil dan urutan tier performa pemain FIFA
type Pemain struct {
	Nama       string
	Klub       string
	Posisi     string
	StatAsli   []int
	UrutanTier []string
}

// HasilUji menyimpan satu baris data hasil benchmark untuk tabel, grafik, dan CSV
type HasilUji struct {
	UkuranN       int
	Skenario      string
	PanjangLCS    int
	OpsIter       int64
	WaktuIter     float64
	OpsMemo       int64
	WaktuMemo     float64
	OpsMurni      int64
	WaktuMurni    float64
	MurniDilewati bool
}

// Nama kolom statistik yang dicari di file CSV dataset FIFA Kaggle
var labelStatistik = []string{
	"Overall", "Finishing", "ShortPassing", "Dribbling", "SprintSpeed",
	"Agility", "Reactions", "ShotPower", "Stamina", "Strength",
	"Vision", "Composure", "Interceptions", "StandingTackle", "GKReflexes",
}

// Batas aman ukuran input n untuk rekursif murni agar program tidak hang
const batasRekursifMurni = 15

// Mengubah nilai statistik FIFA (0-99) menjadi 5 tingkat performa
func nilaiKeTier(nilai int) string {
	switch {
	case nilai >= 85:
		return "S" // Elite (85-99)
	case nilai >= 75:
		return "A" // Tinggi (75-84)
	case nilai >= 65:
		return "B" // Menengah (65-74)
	case nilai >= 50:
		return "C" // Cukup (50-64)
	default:
		return "D" // Rendah (<50)
	}
}

func buatUrutanTier(statAsli []int) []string {
	urutan := make([]string, len(statAsli))
	for i, nilai := range statAsli {
		urutan[i] = nilaiKeTier(nilai)
	}
	return urutan
}

// Data sampel pemain FIFA bawaan agar program bisa langsung dijalankan tanpa CSV
func daftarPemainBawaan() []Pemain {
	daftarMentah := []struct {
		nama, klub, posisi string
		stat               []int
	}{
		{"L. Messi", "Paris SG / Inter Miami", "RW", []int{91, 90, 91, 95, 76, 91, 92, 86, 70, 68, 94, 96, 40, 35, 8}},
		{"Cristiano Ronaldo", "Al Nassr", "ST", []int{90, 93, 80, 85, 83, 77, 94, 93, 76, 77, 76, 95, 29, 32, 11}},
		{"K. Mbappe", "Paris SG / Real Madrid", "ST", []int{91, 93, 85, 93, 97, 93, 93, 88, 87, 76, 83, 88, 38, 34, 6}},
		{"E. Haaland", "Manchester City", "ST", []int{88, 94, 65, 78, 94, 76, 88, 94, 82, 93, 71, 83, 43, 47, 7}},
		{"K. De Bruyne", "Manchester City", "CM", []int{91, 85, 93, 86, 73, 76, 91, 92, 88, 74, 94, 89, 66, 65, 13}},
		{"L. Modric", "Real Madrid", "CM", []int{88, 73, 91, 88, 71, 88, 88, 79, 82, 58, 90, 92, 76, 75, 9}},
		{"Rodri", "Manchester City", "CDM", []int{87, 64, 86, 78, 66, 66, 86, 84, 88, 86, 84, 85, 84, 86, 8}},
		{"V. van Dijk", "Liverpool", "CB", []int{90, 52, 79, 70, 91, 61, 89, 81, 74, 93, 65, 90, 90, 92, 11}},
		{"T. Courtois", "Real Madrid", "GK", []int{90, 14, 33, 13, 52, 63, 88, 56, 38, 70, 44, 66, 15, 18, 90}},
		{"M. Neuer", "Bayern Munich", "GK", []int{90, 13, 60, 30, 60, 51, 87, 68, 43, 80, 70, 70, 30, 10, 88}},
	}

	daftar := make([]Pemain, 0, len(daftarMentah))
	for _, p := range daftarMentah {
		daftar = append(daftar, Pemain{
			Nama:       p.nama,
			Klub:       p.klub,
			Posisi:     p.posisi,
			StatAsli:   p.stat,
			UrutanTier: buatUrutanTier(p.stat),
		})
	}
	return daftar
}

// Mengambil angka bulat dari isi sel CSV (misal "85", "85.0", atau "85+2")
func ambilAngkaStat(teks string) (int, bool) {
	teks = strings.TrimSpace(teks)
	if teks == "" {
		return 0, false
	}
	for _, pemisah := range []string{"+", "-", "."} {
		if posisi := strings.Index(teks, pemisah); posisi != -1 {
			teks = teks[:posisi]
		}
	}
	angka, gagal := strconv.Atoi(teks)
	if gagal != nil {
		return 0, false
	}
	return angka, true
}

// Membaca daftar pemain dari file CSV dataset FIFA Kaggle
func bacaDataCSV(namaFile string, batas int) ([]Pemain, error) {
	berkas, gagal := os.Open(namaFile)
	if gagal != nil {
		return nil, gagal
	}
	defer berkas.Close()

	pembacaCSV := csv.NewReader(berkas)
	pembacaCSV.FieldsPerRecord = -1

	judulKolom, gagal := pembacaCSV.Read()
	if gagal != nil {
		return nil, gagal
	}

	indeksKolom := make(map[string]int)
	for i, judul := range judulKolom {
		bersih := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(judul, "\ufeff")))
		indeksKolom[bersih] = i
	}

	indeksNama, adaNama := indeksKolom["name"]
	if !adaNama {
		return nil, fmt.Errorf("kolom 'Name' tidak ditemukan pada file CSV")
	}
	indeksKlub, adaKlub := indeksKolom["club"]
	indeksPosisi, adaPosisi := indeksKolom["best position"]
	if !adaPosisi {
		indeksPosisi, adaPosisi = indeksKolom["position"]
	}

	var daftarIndeksStat []int
	for _, label := range labelStatistik {
		kunci := strings.ToLower(label)
		if idx, ada := indeksKolom[kunci]; ada {
			daftarIndeksStat = append(daftarIndeksStat, idx)
		}
	}

	pakaiKolomCadangan := len(daftarIndeksStat) < 5

	var daftarPemain []Pemain
	for len(daftarPemain) < batas {
		barisCSV, gagal := pembacaCSV.Read()
		if gagal != nil {
			break
		}
		if indeksNama >= len(barisCSV) {
			continue
		}

		nama := strings.TrimSpace(barisCSV[indeksNama])
		if nama == "" {
			continue
		}

		klub := "-"
		if adaKlub && indeksKlub < len(barisCSV) && strings.TrimSpace(barisCSV[indeksKlub]) != "" {
			klub = strings.TrimSpace(barisCSV[indeksKlub])
		}
		posisi := "-"
		if adaPosisi && indeksPosisi < len(barisCSV) && strings.TrimSpace(barisCSV[indeksPosisi]) != "" {
			posisi = strings.TrimSpace(barisCSV[indeksPosisi])
		}

		var statAsli []int
		if !pakaiKolomCadangan {
			for _, idx := range daftarIndeksStat {
				if idx < len(barisCSV) {
					if nilai, valid := ambilAngkaStat(barisCSV[idx]); valid {
						statAsli = append(statAsli, nilai)
					} else {
						statAsli = append(statAsli, 50)
					}
				}
			}
		} else {
			for i := 0; i < len(barisCSV); i++ {
				if i == indeksNama || i == indeksKlub || i == indeksPosisi {
					continue
				}
				if nilai, valid := ambilAngkaStat(barisCSV[i]); valid && nilai >= 0 && nilai <= 99 {
					statAsli = append(statAsli, nilai)
					if len(statAsli) == 15 {
						break
					}
				}
			}
		}

		if len(statAsli) >= 5 {
			daftarPemain = append(daftarPemain, Pemain{
				Nama:       nama,
				Klub:       klub,
				Posisi:     posisi,
				StatAsli:   statAsli,
				UrutanTier: buatUrutanTier(statAsli),
			})
		}
	}

	if len(daftarPemain) == 0 {
		return nil, fmt.Errorf("tidak ada data pemain yang valid di file CSV")
	}
	return daftarPemain, nil
}

// 1. Algoritma LCS Iteratif (Bottom-Up Dynamic Programming) - Kompleksitas O(n*m)
func lcsIteratif(urutanA, urutanB []string) (int, int64, [][]int) {
	n, m := len(urutanA), len(urutanB)
	tabelDP := make([][]int, n+1)
	for i := range tabelDP {
		tabelDP[i] = make([]int, m+1)
	}

	var jumlahOps int64 // Operasi dasar: perbandingan elemen urutanA[i-1] == urutanB[j-1]
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			jumlahOps++
			if urutanA[i-1] == urutanB[j-1] {
				tabelDP[i][j] = tabelDP[i-1][j-1] + 1
			} else if tabelDP[i-1][j] >= tabelDP[i][j-1] {
				tabelDP[i][j] = tabelDP[i-1][j]
			} else {
				tabelDP[i][j] = tabelDP[i][j-1]
			}
		}
	}
	return tabelDP[n][m], jumlahOps, tabelDP
}

// Melacak kembali pola subsequence terpanjang dari tabel DP
func lacakPolaLCS(urutanA, urutanB []string, tabelDP [][]int) []string {
	i, j := len(urutanA), len(urutanB)
	var terbalik []string
	for i > 0 && j > 0 {
		if urutanA[i-1] == urutanB[j-1] {
			terbalik = append(terbalik, urutanA[i-1])
			i--
			j--
		} else if tabelDP[i-1][j] >= tabelDP[i][j-1] {
			i--
		} else {
			j--
		}
	}

	// Balik urutan hasil agar sesuai dari indeks awal ke akhir
	for kiri, kanan := 0, len(terbalik)-1; kiri < kanan; kiri, kanan = kiri+1, kanan-1 {
		terbalik[kiri], terbalik[kanan] = terbalik[kanan], terbalik[kiri]
	}
	return terbalik
}

// 2. Algoritma LCS Rekursif dengan Memoisasi (Top-Down DP) - Kompleksitas O(n*m)
func lcsRekursifMemo(urutanA, urutanB []string) (int, int64) {
	n, m := len(urutanA), len(urutanB)
	catatan := make([][]int, n+1)
	for i := range catatan {
		catatan[i] = make([]int, m+1)
		for j := range catatan[i] {
			catatan[i][j] = -1
		}
	}

	var jumlahOps int64
	var hitung func(i, j int) int
	hitung = func(i, j int) int {
		if i == 0 || j == 0 {
			return 0
		}
		if catatan[i][j] != -1 {
			return catatan[i][j]
		}
		jumlahOps++
		if urutanA[i-1] == urutanB[j-1] {
			catatan[i][j] = 1 + hitung(i-1, j-1)
		} else {
			atas := hitung(i-1, j)
			kiri := hitung(i, j-1)
			if atas >= kiri {
				catatan[i][j] = atas
			} else {
				catatan[i][j] = kiri
			}
		}
		return catatan[i][j]
	}

	return hitung(n, m), jumlahOps
}

// 3. Algoritma LCS Rekursif Murni (Tanpa Memoisasi) - Kompleksitas O(2^(n+m))
func lcsRekursifMurni(urutanA, urutanB []string) (int, int64) {
	var jumlahOps int64
	var hitung func(i, j int) int
	hitung = func(i, j int) int {
		if i == 0 || j == 0 {
			return 0
		}
		jumlahOps++
		if urutanA[i-1] == urutanB[j-1] {
			return 1 + hitung(i-1, j-1)
		}
		atas := hitung(i-1, j)
		kiri := hitung(i, j-1)
		if atas >= kiri {
			return atas
		}
		return kiri
	}

	return hitung(len(urutanA), len(urutanB)), jumlahOps
}

// Membangkitkan 2 urutan tier performa sepanjang n sesuai skenario uji
func buatDataUji(n int, skenario string) ([]string, []string) {
	daftarTier := []string{"S", "A", "B", "C", "D"}
	acak := rand.New(rand.NewSource(42 + int64(n)))

	urutanA := make([]string, n)
	urutanB := make([]string, n)

	switch skenario {
	case "terbaik":
		// Kasus terbaik: kedua urutan 100% identik
		for i := 0; i < n; i++ {
			t := daftarTier[i%len(daftarTier)]
			urutanA[i] = t
			urutanB[i] = t
		}
	case "terburuk":
		// Kasus terburuk: tidak ada elemen yang cocok sama sekali
		for i := 0; i < n; i++ {
			urutanA[i] = "S"
			urutanB[i] = "D"
		}
	default:
		// Kasus rata-rata: urutan tier acak
		for i := 0; i < n; i++ {
			urutanA[i] = daftarTier[acak.Intn(len(daftarTier))]
			urutanB[i] = daftarTier[acak.Intn(len(daftarTier))]
		}
	}
	return urutanA, urutanB
}

// Mengukur rata-rata waktu eksekusi dalam satuan mikrodetik (us)
func ukurWaktuMikro(pengulangan int, jalankan func() (int, int64)) (int, int64, float64) {
	if pengulangan < 1 {
		pengulangan = 1
	}
	var hasilAkhir int
	var opsAkhir int64

	mulai := time.Now()
	for i := 0; i < pengulangan; i++ {
		hasilAkhir, opsAkhir = jalankan()
	}
	durasi := time.Since(mulai)
	rataMikro := float64(durasi.Nanoseconds()) / float64(pengulangan) / 1000.0
	return hasilAkhir, opsAkhir, rataMikro
}

func jumlahPengulangan(n int, rekursifMurni bool, skenario string) int {
	if rekursifMurni {
		if skenario == "terbaik" && n <= 200 {
			return 50
		}
		if n <= 10 {
			return 20
		}
		return 1
	}
	switch {
	case n <= 50:
		return 100
	case n <= 200:
		return 20
	case n <= 600:
		return 5
	default:
		return 1
	}
}

func cetakTabelHasil(daftarHasil []HasilUji) {
	fmt.Println("\n==========================================================================================================")
	fmt.Println("                      TABEL PERBANDINGAN RUNNING TIME ALGORITMA LCS (FIFA STATS)                          ")
	fmt.Println("==========================================================================================================")
	fmt.Printf("%-6s | %-9s | %-5s | %-12s | %-12s | %-12s | %-12s | %-15s\n",
		"n", "Skenario", "LCS", "Iteratif(us)", "Ops Iter", "RekMemo(us)", "Ops Memo", "RekMurni(us)")
	fmt.Println("----------------------------------------------------------------------------------------------------------")
	for _, baris := range daftarHasil {
		teksMurni := fmt.Sprintf("%.2f", baris.WaktuMurni)
		if baris.MurniDilewati {
			teksMurni = "> batas (exp)"
		}
		fmt.Printf("%-6d | %-9s | %-5d | %-12.2f | %-12d | %-12.2f | %-12d | %-15s\n",
			baris.UkuranN, baris.Skenario, baris.PanjangLCS,
			baris.WaktuIter, baris.OpsIter,
			baris.WaktuMemo, baris.OpsMemo,
			teksMurni)
	}
	fmt.Println("==========================================================================================================")
	fmt.Println("Catatan: 1 ms = 1.000 us (mikrodetik). Ops = jumlah eksekusi operasi dasar C(n).")
}

func buatBatang(nilai, nilaiMaks float64, lebarMaks int) string {
	if nilaiMaks <= 0 || nilai <= 0 {
		return ""
	}
	panjang := int(math.Round((nilai / nilaiMaks) * float64(lebarMaks)))
	if panjang < 1 {
		panjang = 1
	}
	if panjang > lebarMaks {
		panjang = lebarMaks
	}
	return strings.Repeat("#", panjang)
}

func cetakGrafik(daftarHasil []HasilUji) {
	const lebarBatang = 42

	maksDP := 0.0
	for _, baris := range daftarHasil {
		if baris.WaktuIter > maksDP {
			maksDP = baris.WaktuIter
		}
		if baris.WaktuMemo > maksDP {
			maksDP = baris.WaktuMemo
		}
	}

	fmt.Println("\n-------------------------------------------------------------------------")
	fmt.Println("  GRAFIK 1: RUNNING TIME ITERATIF (DP) vs REKURSIF MEMOISASI (mikrodetik)")
	fmt.Println("-------------------------------------------------------------------------")
	for _, baris := range daftarHasil {
		fmt.Printf("n = %-5d | Iteratif : %-42s (%.2f us)\n",
			baris.UkuranN, buatBatang(baris.WaktuIter, maksDP, lebarBatang), baris.WaktuIter)
		fmt.Printf("          | Rek-Memo : %-42s (%.2f us)\n",
			buatBatang(baris.WaktuMemo, maksDP, lebarBatang), baris.WaktuMemo)
		fmt.Println("          |")
	}

	adaMurni := false
	maksMurni := 0.0
	for _, baris := range daftarHasil {
		if !baris.MurniDilewati {
			adaMurni = true
			if baris.WaktuIter > maksMurni {
				maksMurni = baris.WaktuIter
			}
			if baris.WaktuMurni > maksMurni {
				maksMurni = baris.WaktuMurni
			}
		}
	}

	if adaMurni {
		fmt.Println("-------------------------------------------------------------------------")
		fmt.Println("  GRAFIK 2: RUNNING TIME ITERATIF (DP) vs REKURSIF MURNI (mikrodetik)")
		fmt.Println("-------------------------------------------------------------------------")
		for _, baris := range daftarHasil {
			if baris.MurniDilewati {
				continue
			}
			fmt.Printf("n = %-5d | Iteratif : %-42s (%.2f us)\n",
				baris.UkuranN, buatBatang(baris.WaktuIter, maksMurni, lebarBatang), baris.WaktuIter)
			fmt.Printf("          | Rek-Murni: %-42s (%.2f us)\n",
				buatBatang(baris.WaktuMurni, maksMurni, lebarBatang), baris.WaktuMurni)
			fmt.Println("          |")
		}
	}
}

func simpanKeCSV(namaFile string, daftarHasil []HasilUji) error {
	berkas, gagal := os.Create(namaFile)
	if gagal != nil {
		return gagal
	}
	defer berkas.Close()

	penulis := csv.NewWriter(berkas)
	defer penulis.Flush()

	kepala := []string{
		"Ukuran_Input_n", "Skenario", "Panjang_LCS",
		"Iteratif_us", "Iteratif_Ops",
		"Rekursif_Memo_us", "Rekursif_Memo_Ops",
		"Rekursif_Murni_us", "Rekursif_Murni_Ops",
	}
	if gagal := penulis.Write(kepala); gagal != nil {
		return gagal
	}

	for _, baris := range daftarHasil {
		waktuMurni := fmt.Sprintf("%.4f", baris.WaktuMurni)
		opsMurni := strconv.FormatInt(baris.OpsMurni, 10)
		if baris.MurniDilewati {
			waktuMurni = "DILEWATI"
			opsMurni = "DILEWATI"
		}
		barisData := []string{
			strconv.Itoa(baris.UkuranN),
			baris.Skenario,
			strconv.Itoa(baris.PanjangLCS),
			fmt.Sprintf("%.4f", baris.WaktuIter),
			strconv.FormatInt(baris.OpsIter, 10),
			fmt.Sprintf("%.4f", baris.WaktuMemo),
			strconv.FormatInt(baris.OpsMemo, 10),
			waktuMurni,
			opsMurni,
		}
		if gagal := penulis.Write(barisData); gagal != nil {
			return gagal
		}
	}
	return nil
}

// Fungsi bantu untuk membaca input dari terminal
func bacaTeks(pembaca *bufio.Reader, pesan string) string {
	fmt.Print(pesan)
	teks, _ := pembaca.ReadString('\n')
	return strings.TrimSpace(teks)
}

func bacaAngka(pembaca *bufio.Reader, pesan string) int {
	for {
		teks := bacaTeks(pembaca, pesan)
		nilai, gagal := strconv.Atoi(teks)
		if gagal == nil {
			return nilai
		}
		fmt.Println("Input tidak valid. Masukkan angka bulat.")
	}
}

func pilihSkenario(pembaca *bufio.Reader) string {
	fmt.Println("\nPilih Skenario Pengujian:")
	fmt.Println("1. Best Case    (Urutan statistik 100% sama)")
	fmt.Println("2. Average Case (Urutan statistik acak / profil umum FIFA)")
	fmt.Println("3. Worst Case   (Urutan statistik 0% sama / tidak ada irisan)")
	switch bacaAngka(pembaca, "Pilihan skenario (1-3): ") {
	case 1:
		return "terbaik"
	case 3:
		return "terburuk"
	default:
		return "rata-rata"
	}
}

// Menu 1: Bandingkan kemiripan gaya permainan 2 pemain FIFA
func menuBandingkanPemain(pembaca *bufio.Reader, daftarPemain []Pemain) {
	fmt.Println("\n=== DAFTAR PEMAIN FIFA TERSEDIA ===")
	for i, p := range daftarPemain {
		fmt.Printf("%2d. %-22s | Posisi: %-4s | Klub: %s\n", i+1, p.Nama, p.Posisi, p.Klub)
	}

	idx1 := bacaAngka(pembaca, "\nPilih nomor Pemain 1: ") - 1
	idx2 := bacaAngka(pembaca, "Pilih nomor Pemain 2: ") - 1
	if idx1 < 0 || idx1 >= len(daftarPemain) || idx2 < 0 || idx2 >= len(daftarPemain) {
		fmt.Println("Nomor pemain di luar jangkauan.")
		return
	}

	p1, p2 := daftarPemain[idx1], daftarPemain[idx2]
	fmt.Println("\nPilih Metode Algoritma:")
	fmt.Println("1. Iteratif (Bottom-Up DP)")
	fmt.Println("2. Rekursif dengan Memoisasi (Top-Down DP)")
	fmt.Println("3. Rekursif Murni (Tanpa Memoisasi)")
	fmt.Println("4. Bandingkan Semua Metode")
	metode := bacaAngka(pembaca, "Pilihan metode (1-4): ")

	fmt.Printf("\nPemain 1: %s (%s)\nUrutan Tier: %v\n", p1.Nama, p1.Posisi, p1.UrutanTier)
	fmt.Printf("Pemain 2: %s (%s)\nUrutan Tier: %v\n", p2.Nama, p2.Posisi, p2.UrutanTier)

	panjangLCS, _, tabelDP := lcsIteratif(p1.UrutanTier, p2.UrutanTier)
	polaCocok := lacakPolaLCS(p1.UrutanTier, p2.UrutanTier, tabelDP)
	persenMirip := (2.0 * float64(panjangLCS) / float64(len(p1.UrutanTier)+len(p2.UrutanTier))) * 100.0

	fmt.Printf("\nPanjang LCS       : %d dari %d atribut\n", panjangLCS, len(p1.UrutanTier))
	fmt.Printf("Pola LCS Cocok    : %v\n", polaCocok)
	fmt.Printf("Kemiripan Gaya    : %.2f%%\n", persenMirip)

	fmt.Println("\nHasil Pengukuran Running Time:")
	fmt.Printf("%-26s | %-10s | %-12s | %-14s\n", "Metode", "Hasil LCS", "Operasi C(n)", "Running Time")
	fmt.Println("-----------------------------------------------------------------------")

	if metode == 1 || metode == 4 {
		hasil, ops, waktu := ukurWaktuMikro(100, func() (int, int64) {
			l, o, _ := lcsIteratif(p1.UrutanTier, p2.UrutanTier)
			return l, o
		})
		fmt.Printf("%-26s | %-10d | %-12d | %.2f us\n", "Iteratif (Bottom-Up DP)", hasil, ops, waktu)
	}
	if metode == 2 || metode == 4 {
		hasil, ops, waktu := ukurWaktuMikro(100, func() (int, int64) {
			return lcsRekursifMemo(p1.UrutanTier, p2.UrutanTier)
		})
		fmt.Printf("%-26s | %-10d | %-12d | %.2f us\n", "Rekursif Memo (Top-Down)", hasil, ops, waktu)
	}
	if metode == 3 || metode == 4 {
		if len(p1.UrutanTier) <= batasRekursifMurni {
			hasil, ops, waktu := ukurWaktuMikro(1, func() (int, int64) {
				return lcsRekursifMurni(p1.UrutanTier, p2.UrutanTier)
			})
			fmt.Printf("%-26s | %-10d | %-12d | %.2f us\n", "Rekursif Murni", hasil, ops, waktu)
		} else {
			fmt.Printf("%-26s | %-10s | %-12s | %s\n", "Rekursif Murni", "-", "-", "Dilewati (n > 15)")
		}
	}
}

// Menu 2: Uji satuan dengan pilihan metode dan ukuran input n
func menuUjiSatuan(pembaca *bufio.Reader) {
	fmt.Println("\n=== UJI SATUAN ALGORITMA LCS ===")
	fmt.Println("1. Iteratif (Bottom-Up DP) - O(n*m)")
	fmt.Println("2. Rekursif dengan Memoisasi (Top-Down DP) - O(n*m)")
	fmt.Println("3. Rekursif Murni (Tanpa Memoisasi) - O(2^(n+m))")
	metode := bacaAngka(pembaca, "Pilih metode (1-3): ")
	if metode < 1 || metode > 3 {
		fmt.Println("Pilihan metode tidak valid.")
		return
	}

	skenario := pilihSkenario(pembaca)
	n := bacaAngka(pembaca, "\nMasukkan ukuran input (n, misal 10 / 100 / 1000): ")
	if n <= 0 {
		fmt.Println("Ukuran input harus lebih besar dari 0.")
		return
	}
	if n > 5000 {
		fmt.Println("Peringatan: n > 5000 membutuhkan RAM besar untuk tabel DP n*n. Gunakan n <= 5000.")
		return
	}
	if metode == 3 && skenario != "terbaik" && n > batasRekursifMurni {
		fmt.Printf("Peringatan: Rekursif Murni pada skenario %s dengan n=%d akan berjalan sangat lama (eksponensial).\n", skenario, n)
		fmt.Printf("Gunakan n <= %d atau pilih metode Rekursif Memoisasi.\n", batasRekursifMurni)
		return
	}

	urutanA, urutanB := buatDataUji(n, skenario)

	var panjangLCS int
	var ops int64
	var waktu float64
	var namaMetode string

	switch metode {
	case 1:
		namaMetode = "Iteratif (Bottom-Up DP)"
		ulang := jumlahPengulangan(n, false, skenario)
		panjangLCS, ops, waktu = ukurWaktuMikro(ulang, func() (int, int64) {
			l, o, _ := lcsIteratif(urutanA, urutanB)
			return l, o
		})
	case 2:
		namaMetode = "Rekursif Memoisasi (Top-Down DP)"
		ulang := jumlahPengulangan(n, false, skenario)
		panjangLCS, ops, waktu = ukurWaktuMikro(ulang, func() (int, int64) {
			return lcsRekursifMemo(urutanA, urutanB)
		})
	case 3:
		namaMetode = "Rekursif Murni (Tanpa Memoisasi)"
		ulang := jumlahPengulangan(n, true, skenario)
		panjangLCS, ops, waktu = ukurWaktuMikro(ulang, func() (int, int64) {
			return lcsRekursifMurni(urutanA, urutanB)
		})
	}

	fmt.Printf("\n[Hasil Uji] %s | Skenario: %s | n = %d\n", namaMetode, skenario, n)
	fmt.Printf("Panjang LCS     : %d\n", panjangLCS)
	fmt.Printf("Operasi Dasar   : %d perbandingan\n", ops)
	fmt.Printf("Running Time    : %.2f us (%.5f ms)\n", waktu, waktu/1000.0)
}

// Menu 3: Pengujian multi input size (tabel, grafik terminal, dan simpan CSV)
func menuUjiBanyak(pembaca *bufio.Reader) {
	fmt.Println("\n=== BENCHMARK MULTI INPUT SIZE (TABEL & GRAFIK) ===")
	skenario := pilihSkenario(pembaca)

	fmt.Println("\nPilih Skala Ukuran Input (n):")
	fmt.Println("1. Skala Kecil (Uji Lonjakan Eksponensial) : 4, 6, 8, 10, 12, 14, 15")
	fmt.Println("2. Skala Besar (Uji O(n*m) DP vs Memo)     : 10, 50, 100, 250, 500, 1000, 1500")
	fmt.Println("3. Input Manual (pisahkan dengan koma, misal: 5,10,15,50,100)")
	mode := bacaAngka(pembaca, "Pilihan skala (1-3): ")

	var daftarUkuran []int
	switch mode {
	case 1:
		daftarUkuran = []int{4, 6, 8, 10, 12, 14, 15}
	case 2:
		daftarUkuran = []int{10, 50, 100, 250, 500, 1000, 1500}
	case 3:
		teks := bacaTeks(pembaca, "Masukkan daftar n (pisahkan koma): ")
		potongan := strings.Split(teks, ",")
		for _, bagian := range potongan {
			nilai, gagal := strconv.Atoi(strings.TrimSpace(bagian))
			if gagal == nil && nilai > 0 && nilai <= 5000 {
				daftarUkuran = append(daftarUkuran, nilai)
			}
		}
		if len(daftarUkuran) == 0 {
			fmt.Println("Tidak ada ukuran input yang valid.")
			return
		}
	default:
		fmt.Println("Pilihan tidak valid.")
		return
	}

	fmt.Println("\nMenjalankan pengujian, harap tunggu...")
	daftarHasil := make([]HasilUji, 0, len(daftarUkuran))

	for _, n := range daftarUkuran {
		urutanA, urutanB := buatDataUji(n, skenario)

		ulangDP := jumlahPengulangan(n, false, skenario)
		panjangLCS, opsIter, waktuIter := ukurWaktuMikro(ulangDP, func() (int, int64) {
			l, o, _ := lcsIteratif(urutanA, urutanB)
			return l, o
		})

		_, opsMemo, waktuMemo := ukurWaktuMikro(ulangDP, func() (int, int64) {
			return lcsRekursifMemo(urutanA, urutanB)
		})

		baris := HasilUji{
			UkuranN:    n,
			Skenario:   skenario,
			PanjangLCS: panjangLCS,
			OpsIter:    opsIter,
			WaktuIter:  waktuIter,
			OpsMemo:    opsMemo,
			WaktuMemo:  waktuMemo,
		}

		if skenario == "terbaik" || n <= batasRekursifMurni {
			ulangMurni := jumlahPengulangan(n, true, skenario)
			_, opsMurni, waktuMurni := ukurWaktuMikro(ulangMurni, func() (int, int64) {
				return lcsRekursifMurni(urutanA, urutanB)
			})
			baris.OpsMurni = opsMurni
			baris.WaktuMurni = waktuMurni
		} else {
			baris.MurniDilewati = true
		}

		daftarHasil = append(daftarHasil, baris)
	}

	cetakTabelHasil(daftarHasil)
	cetakGrafik(daftarHasil)

	namaCSV := fmt.Sprintf("hasil_uji_lcs_%s.csv", skenario)
	if gagal := simpanKeCSV(namaCSV, daftarHasil); gagal == nil {
		fmt.Printf("\n[OK] Data hasil pengujian disimpan ke '%s' (siap dibuka di Excel untuk grafik laporan).\n", namaCSV)
	}
}

// Menu 4: Muat dataset CSV FIFA dari Kaggle (opsional)
func menuMuatCSV(pembaca *bufio.Reader, dataLama []Pemain) []Pemain {
	fmt.Println("\n=== MUAT DATASET CSV FIFA (KAGGLE) ===")
	fmt.Println("Dataset: https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database")
	fmt.Println("Letakkan file CSV di folder yang sama dengan tubes.go.")
	namaFile := bacaTeks(pembaca, "Masukkan nama file CSV: ")
	batas := bacaAngka(pembaca, "Jumlah pemain maksimal yang dimuat (misal 20): ")
	if batas <= 0 {
		batas = 20
	}

	dataMuat, gagal := bacaDataCSV(namaFile, batas)
	if gagal != nil {
		fmt.Printf("[Gagal] %v. Tetap menggunakan %d data pemain bawaan.\n", gagal, len(dataLama))
		return dataLama
	}
	fmt.Printf("[Sukses] Berhasil memuat %d pemain dari '%s'!\n", len(dataMuat), namaFile)
	return dataMuat
}

func main() {
	pembaca := bufio.NewReader(os.Stdin)
	daftarPemain := daftarPemainBawaan()

	for {
		fmt.Println("\n=================================================================")
		fmt.Println("   TUGAS BESAR ANALISIS KOMPLEKSITAS ALGORITMA (AKA) - TOPIK 76  ")
		fmt.Println("   Kemiripan Gaya Pemain FIFA Menggunakan Algoritma LCS          ")
		fmt.Println("=================================================================")
		fmt.Printf("Dataset aktif: %d pemain FIFA (Tier: S=85+, A=75-84, B=65-74, C=50-64, D=<50)\n", len(daftarPemain))
		fmt.Println("-----------------------------------------------------------------")
		fmt.Println("1. Bandingkan Kemiripan Gaya 2 Pemain FIFA (Studi Kasus)")
		fmt.Println("2. Uji Satuan (Pilih Metode Iteratif/Rekursif & Input Size n)")
		fmt.Println("3. Benchmark Multi Input Size (Tabel + Grafik + Export CSV)")
		fmt.Println("4. Muat Dataset CSV FIFA Kaggle (Opsional)")
		fmt.Println("0. Keluar")
		fmt.Println("-----------------------------------------------------------------")

		pilihan := bacaAngka(pembaca, "Pilih menu (0-4): ")
		switch pilihan {
		case 1:
			menuBandingkanPemain(pembaca, daftarPemain)
		case 2:
			menuUjiSatuan(pembaca)
		case 3:
			menuUjiBanyak(pembaca)
		case 4:
			daftarPemain = menuMuatCSV(pembaca, daftarPemain)
		case 0:
			fmt.Println("Program selesai. Terima kasih.")
			return
		default:
			fmt.Println("Menu tidak valid. Silakan pilih 0-4.")
		}
	}
}
