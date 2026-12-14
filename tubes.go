package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Pemain menyimpan profil serta urutan 15 atribut performa pemain FIFA
type Pemain struct {
	Indeks     int      `json:"indeks"`
	Nama       string   `json:"nama"`
	Klub       string   `json:"klub"`
	Posisi     string   `json:"posisi"`
	Overall    int      `json:"overall"`
	StatAsli   []int    `json:"statAsli"`
	UrutanTier []string `json:"urutanTier"`
}

// ResponInfo dikirim saat halaman web pertama kali dimuat
type ResponInfo struct {
	SumberData    string   `json:"sumberData"`
	TotalPemain   int      `json:"totalPemain"`
	DaftarAtribut []string `json:"daftarAtribut"`
}

// PermintaanBenchmark menerima konfigurasi uji variasi n baris CSV
type PermintaanBenchmark struct {
	IndeksAcuan   int    `json:"indeksAcuan"`
	DaftarN       []int  `json:"daftarN"`
	Metode        string `json:"metode"` // "keduanya", "iteratif", "rekursif"
	JumlahAtribut int    `json:"jumlahAtribut"`
}

// BarisBenchmark menyimpan hasil pengujian pada satu input size n baris
type BarisBenchmark struct {
	UkuranN    int     `json:"ukuranN"`
	IterAktif  bool    `json:"iterAktif"`
	IterMikro  float64 `json:"iterMikro"`
	IterMs     float64 `json:"iterMs"`
	IterOps    int64   `json:"iterOps"`
	RekAktif   bool    `json:"rekAktif"`
	RekMikro   float64 `json:"rekMikro"`
	RekMs      float64 `json:"rekMs"`
	RekOps     int64   `json:"rekOps"`
	RasioRek   float64 `json:"rasioRek"`
	LebihCepat string  `json:"lebihCepat"`
}

// PemainMirip menyimpan hasil ranking kemiripan gaya permainan dari n baris
type PemainMirip struct {
	Peringkat   int      `json:"peringkat"`
	Indeks      int      `json:"indeks"`
	Nama        string   `json:"nama"`
	Klub        string   `json:"klub"`
	Posisi      string   `json:"posisi"`
	Overall     int      `json:"overall"`
	PanjangLCS  int      `json:"panjangLCS"`
	PersenMirip float64  `json:"persenMirip"`
	PolaCocok   []string `json:"polaCocok"`
}

// ResponBenchmark berisi tabel uji, data grafik, top pemain mirip, dan ringkasan
type ResponBenchmark struct {
	Acuan         Pemain           `json:"acuan"`
	Metode        string           `json:"metode"`
	JumlahAtribut int              `json:"jumlahAtribut"`
	MaksBarisUji  int              `json:"maksBarisUji"`
	Hasil         []BarisBenchmark `json:"hasil"`
	TopMirip      []PemainMirip    `json:"topMirip"`
	Ringkasan     string           `json:"ringkasan"`
}

// PermintaanBandingkan menerima indeks 2 pemain untuk analisis LCS mendetail
type PermintaanBandingkan struct {
	Indeks1       int `json:"indeks1"`
	Indeks2       int `json:"indeks2"`
	JumlahAtribut int `json:"jumlahAtribut"`
}

// ResponBandingkan berisi detail pencocokan urutan LCS antar 2 pemain
type ResponBandingkan struct {
	Pemain1       Pemain   `json:"pemain1"`
	Pemain2       Pemain   `json:"pemain2"`
	AtributDipake []string `json:"atributDipake"`
	PanjangLCS    int      `json:"panjangLCS"`
	PersenMirip   float64  `json:"persenMirip"`
	Kategori      string   `json:"kategori"`
	PolaCocok     []string `json:"polaCocok"`
	IndeksCocok1  []int    `json:"indeksCocok1"`
	IndeksCocok2  []int    `json:"indeksCocok2"`
	IterMikro     float64  `json:"iterMikro"`
	IterOps       int64    `json:"iterOps"`
	RekMikro      float64  `json:"rekMikro"`
	RekOps        int64    `json:"rekOps"`
}

var labelAtributFIFA = []string{
	"Overall", "Finishing", "ShortPassing", "Dribbling", "SprintSpeed",
	"Agility", "Reactions", "ShotPower", "Stamina", "Strength",
	"Vision", "Composure", "Interceptions", "StandingTackle", "GKReflexes",
}

var (
	sekaliMuat        sync.Once
	daftarPemainAktif []Pemain
	sumberDataset     string
)

// ============================================================================
// PEMUATAN DATASET CSV FIFA 17
// ============================================================================

func inisialisasiDataset() {
	sekaliMuat.Do(func() {
		daftarPemainAktif, sumberDataset = muatDatasetFIFA()
	})
}

func nilaiKeTier(nilai int) string {
	switch {
	case nilai >= 85:
		return "S"
	case nilai >= 75:
		return "A"
	case nilai >= 65:
		return "B"
	case nilai >= 50:
		return "C"
	default:
		return "D"
	}
}

func buatUrutanTier(stat []int) []string {
	hasil := make([]string, len(stat))
	for i, v := range stat {
		hasil[i] = nilaiKeTier(v)
	}
	return hasil
}

func ambilAngkaBulat(teks string) (int, bool) {
	teks = strings.TrimSpace(teks)
	if teks == "" {
		return 0, false
	}
	for _, pemisah := range []string{".", "+", "-"} {
		if idx := strings.Index(teks, pemisah); idx != -1 {
			teks = teks[:idx]
		}
	}
	angka, err := strconv.Atoi(teks)
	if err != nil {
		return 0, false
	}
	return angka, true
}

func muatDatasetFIFA() ([]Pemain, string) {
	kandidat := []string{
		"FIFA17_official_data.csv",
		"FIFA22_official_data.csv",
	}

	for _, namaFile := range kandidat {
		if _, err := os.Stat(namaFile); err == nil {
			pemain, errBaca := bacaCSVFIFA(namaFile)
			if errBaca == nil && len(pemain) > 0 {
				return pemain, namaFile
			}
		}
	}
	return buatPemainCadangan(), "Sampel Cadangan (10 Pemain)"
}

func bacaCSVFIFA(namaFile string) ([]Pemain, error) {
	berkas, err := os.Open(namaFile)
	if err != nil {
		return nil, err
	}
	defer berkas.Close()

	pembaca := csv.NewReader(berkas)
	pembaca.FieldsPerRecord = -1

	kepala, err := pembaca.Read()
	if err != nil {
		return nil, err
	}

	petaKolom := make(map[string]int, len(kepala))
	for i, kolom := range kepala {
		kunci := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(kolom, "\ufeff")))
		petaKolom[kunci] = i
	}

	idxNama, adaNama := petaKolom["name"]
	if !adaNama {
		return nil, fmt.Errorf("kolom Name tidak ditemukan")
	}
	idxKlub, adaKlub := petaKolom["club"]
	idxPosisi, adaPosisi := petaKolom["best position"]
	if !adaPosisi {
		idxPosisi, adaPosisi = petaKolom["position"]
	}
	idxOverall, adaOverall := petaKolom["overall"]

	indeksStat := make([]int, 0, len(labelAtributFIFA))
	for _, label := range labelAtributFIFA {
		if idx, ada := petaKolom[strings.ToLower(label)]; ada {
			indeksStat = append(indeksStat, idx)
		}
	}
	if len(indeksStat) < len(labelAtributFIFA) {
		return nil, fmt.Errorf("kolom statistik tidak lengkap")
	}

	hasil := make([]Pemain, 0, 18000)
	for {
		baris, errBaris := pembaca.Read()
		if errBaris != nil {
			break
		}
		if idxNama >= len(baris) {
			continue
		}
		nama := strings.TrimSpace(baris[idxNama])
		if nama == "" {
			continue
		}

		klub := "-"
		if adaKlub && idxKlub < len(baris) {
			if k := strings.TrimSpace(baris[idxKlub]); k != "" {
				klub = k
			}
		}

		posisi := "-"
		if adaPosisi && idxPosisi < len(baris) {
			p := strings.TrimSpace(baris[idxPosisi])
			if tutup := strings.LastIndex(p, ">"); tutup != -1 && tutup+1 < len(p) {
				p = strings.TrimSpace(p[tutup+1:])
			}
			if p != "" {
				posisi = p
			}
		}

		overall := 70
		if adaOverall && idxOverall < len(baris) {
			if v, ok := ambilAngkaBulat(baris[idxOverall]); ok {
				overall = v
			}
		}

		statAsli := make([]int, len(indeksStat))
		for i, col := range indeksStat {
			if col < len(baris) {
				if v, ok := ambilAngkaBulat(baris[col]); ok {
					statAsli[i] = v
				} else {
					statAsli[i] = 50
				}
			} else {
				statAsli[i] = 50
			}
		}

		hasil = append(hasil, Pemain{
			Indeks:     len(hasil),
			Nama:       nama,
			Klub:       klub,
			Posisi:     posisi,
			Overall:    overall,
			StatAsli:   statAsli,
			UrutanTier: buatUrutanTier(statAsli),
		})
	}
	return hasil, nil
}

func buatPemainCadangan() []Pemain {
	contoh := []struct {
		nama, klub, posisi string
		stat               []int
	}{
		{"L. Messi", "FC Barcelona", "CAM", []int{93, 95, 88, 97, 87, 90, 95, 85, 74, 59, 90, 94, 22, 28, 8}},
		{"Cristiano Ronaldo", "Real Madrid", "ST", []int{94, 93, 83, 92, 92, 90, 96, 92, 92, 80, 85, 86, 29, 31, 11}},
		{"L. Suárez", "FC Barcelona", "ST", []int{92, 94, 83, 86, 77, 86, 93, 87, 89, 80, 84, 83, 41, 45, 37}},
		{"Neymar", "FC Barcelona", "LW", []int{92, 89, 81, 96, 90, 96, 88, 78, 79, 53, 80, 80, 36, 24, 11}},
		{"G. Bale", "Real Madrid", "ST", []int{90, 87, 86, 89, 95, 77, 87, 91, 78, 80, 79, 85, 59, 55, 6}},
		{"L. Modrić", "Real Madrid", "CM", []int{89, 71, 92, 86, 71, 93, 88, 73, 83, 58, 90, 76, 76, 80, 9}},
		{"P. Pogba", "Manchester United", "CAM", []int{88, 71, 85, 89, 79, 79, 86, 90, 91, 91, 87, 83, 70, 73, 3}},
		{"A. Vidal", "FC Bayern München", "CDM", []int{87, 77, 84, 76, 74, 75, 89, 84, 93, 79, 80, 86, 89, 89, 4}},
		{"Sergio Ramos", "Real Madrid", "CB", []int{89, 60, 76, 61, 78, 80, 82, 79, 84, 81, 63, 76, 88, 89, 11}},
		{"M. Neuer", "FC Bayern München", "GK", []int{92, 13, 55, 30, 61, 52, 85, 25, 44, 83, 70, 70, 30, 10, 89}},
	}

	hasil := make([]Pemain, 0, len(contoh))
	for i, c := range contoh {
		hasil = append(hasil, Pemain{
			Indeks:     i,
			Nama:       c.nama,
			Klub:       c.klub,
			Posisi:     c.posisi,
			Overall:    c.stat[0],
			StatAsli:   c.stat,
			UrutanTier: buatUrutanTier(c.stat),
		})
	}
	return hasil
}

// ============================================================================
// INTI ALGORITMA LONGEST COMMON SUBSEQUENCE (1 ITERATIF & 1 REKURSIF)
// ============================================================================

// lcsIteratif menyelesaikan LCS dengan pendekatan Iteratif (Bottom-Up DP).
// Kompleksitas per pasang pemain: Theta(m^2), untuk n baris: Theta(n * m^2).
func lcsIteratif(urutanA, urutanB []string) (int, int64, [][]int) {
	m1, m2 := len(urutanA), len(urutanB)
	dp := make([][]int, m1+1)
	for i := range dp {
		dp[i] = make([]int, m2+1)
	}

	var operasi int64
	for i := 1; i <= m1; i++ {
		for j := 1; j <= m2; j++ {
			operasi++
			if urutanA[i-1] == urutanB[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else if dp[i-1][j] >= dp[i][j-1] {
				dp[i][j] = dp[i-1][j]
			} else {
				dp[i][j] = dp[i][j-1]
			}
		}
	}
	return dp[m1][m2], operasi, dp
}

// lcsRekursif menyelesaikan LCS dengan pendekatan Rekursif (Top-Down Memoisasi).
// Kompleksitas per pasang pemain: O(m^2), untuk n baris: O(n * m^2).
func lcsRekursif(urutanA, urutanB []string) (int, int64) {
	m1, m2 := len(urutanA), len(urutanB)
	memo := make([][]int, m1+1)
	for i := range memo {
		memo[i] = make([]int, m2+1)
		for j := range memo[i] {
			memo[i][j] = -1
		}
	}

	var operasi int64
	var hitung func(i, j int) int
	hitung = func(i, j int) int {
		if i == 0 || j == 0 {
			return 0
		}
		if memo[i][j] != -1 {
			return memo[i][j]
		}
		operasi++
		if urutanA[i-1] == urutanB[j-1] {
			memo[i][j] = 1 + hitung(i-1, j-1)
		} else {
			atas := hitung(i-1, j)
			kiri := hitung(i, j-1)
			if atas >= kiri {
				memo[i][j] = atas
			} else {
				memo[i][j] = kiri
			}
		}
		return memo[i][j]
	}

	return hitung(m1, m2), operasi
}

// lacakDetailLCS melacak pola subsequence dan indeks atribut yang cocok
func lacakDetailLCS(urutanA, urutanB []string, dp [][]int) ([]string, []int, []int) {
	i, j := len(urutanA), len(urutanB)
	var pola []string
	var idx1, idx2 []int

	for i > 0 && j > 0 {
		if urutanA[i-1] == urutanB[j-1] {
			pola = append(pola, urutanA[i-1])
			idx1 = append(idx1, i-1)
			idx2 = append(idx2, j-1)
			i--
			j--
		} else if dp[i-1][j] >= dp[i][j-1] {
			i--
		} else {
			j--
		}
	}

	for kiri, kanan := 0, len(pola)-1; kiri < kanan; kiri, kanan = kiri+1, kanan-1 {
		pola[kiri], pola[kanan] = pola[kanan], pola[kiri]
		idx1[kiri], idx1[kanan] = idx1[kanan], idx1[kiri]
		idx2[kiri], idx2[kanan] = idx2[kanan], idx2[kiri]
	}
	return pola, idx1, idx2
}

// ============================================================================
// PENGUKURAN RUNNING TIME UNTUK N BARIS DATA CSV
// ============================================================================

func jumlahPengulangan(n int) int {
	switch {
	case n <= 20:
		return 20
	case n <= 100:
		return 10
	case n <= 500:
		return 3
	default:
		return 1
	}
}

func jalankanBatchIteratif(acuan []string, barisPemain []Pemain, m int) (int64, float64) {
	ulang := jumlahPengulangan(len(barisPemain))
	runtime.GC()

	var totalOps int64
	mulai := time.Now()
	for r := 0; r < ulang; r++ {
		totalOps = 0
		for _, p := range barisPemain {
			_, ops, _ := lcsIteratif(acuan, p.UrutanTier[:m])
			totalOps += ops
		}
	}
	durasi := time.Since(mulai)
	mikro := float64(durasi.Nanoseconds()) / float64(ulang) / 1000.0
	return totalOps, mikro
}

func jalankanBatchRekursif(acuan []string, barisPemain []Pemain, m int) (int64, float64) {
	ulang := jumlahPengulangan(len(barisPemain))
	runtime.GC()

	var totalOps int64
	mulai := time.Now()
	for r := 0; r < ulang; r++ {
		totalOps = 0
		for _, p := range barisPemain {
			_, ops := lcsRekursif(acuan, p.UrutanTier[:m])
			totalOps += ops
		}
	}
	durasi := time.Since(mulai)
	mikro := float64(durasi.Nanoseconds()) / float64(ulang) / 1000.0
	return totalOps, mikro
}

func cariTopPemainMirip(acuan Pemain, barisPemain []Pemain, m int, batas int) []PemainMirip {
	urutanAcuan := acuan.UrutanTier[:m]
	kandidat := make([]PemainMirip, 0, len(barisPemain))

	for _, p := range barisPemain {
		if p.Indeks == acuan.Indeks {
			continue
		}
		panjang, _, dp := lcsIteratif(urutanAcuan, p.UrutanTier[:m])
		pola, _, _ := lacakDetailLCS(urutanAcuan, p.UrutanTier[:m], dp)
		persen := (float64(panjang) / float64(m)) * 100.0

		kandidat = append(kandidat, PemainMirip{
			Indeks:      p.Indeks,
			Nama:        p.Nama,
			Klub:        p.Klub,
			Posisi:      p.Posisi,
			Overall:     p.Overall,
			PanjangLCS:  panjang,
			PersenMirip: persen,
			PolaCocok:   pola,
		})
	}

	sort.Slice(kandidat, func(i, j int) bool {
		if kandidat[i].PanjangLCS != kandidat[j].PanjangLCS {
			return kandidat[i].PanjangLCS > kandidat[j].PanjangLCS
		}
		selisihI := absInt(kandidat[i].Overall - acuan.Overall)
		selisihJ := absInt(kandidat[j].Overall - acuan.Overall)
		if selisihI != selisihJ {
			return selisihI < selisihJ
		}
		return kandidat[i].Overall > kandidat[j].Overall
	})

	if len(kandidat) > batas {
		kandidat = kandidat[:batas]
	}
	for i := range kandidat {
		kandidat[i].Peringkat = i + 1
	}
	return kandidat
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func buatRingkasan(hasil []BarisBenchmark, m int) string {
	if len(hasil) == 0 {
		return "Belum ada data pengujian."
	}
	akhir := hasil[len(hasil)-1]

	if akhir.IterAktif && akhir.RekAktif {
		if akhir.IterMikro <= akhir.RekMikro {
			return fmt.Sprintf(
				"Pada n = %d baris pemain (m = %d atribut), LCS Iteratif selesai dalam %.3f ms sedangkan LCS Rekursif membutuhkan %.3f ms (%.2fx lebih lambat akibat overhead pemanggilan fungsi rekursif). Keduanya tumbuh linear terhadap jumlah baris n dengan kompleksitas O(n * m^2).",
				akhir.UkuranN, m, akhir.IterMs, akhir.RekMs, akhir.RasioRek,
			)
		}
		return fmt.Sprintf(
			"Pada n = %d baris pemain (m = %d atribut), LCS Rekursif selesai dalam %.3f ms berbanding %.3f ms pada LCS Iteratif karena memoisasi hanya mengevaluasi submasalah yang dikunjungi.",
			akhir.UkuranN, m, akhir.RekMs, akhir.IterMs,
		)
	}
	if akhir.IterAktif {
		return fmt.Sprintf(
			"LCS Iteratif memproses %d baris pemain (%d atribut) dalam %.3f ms dengan total %d operasi dasar.",
			akhir.UkuranN, m, akhir.IterMs, akhir.IterOps,
		)
	}
	return fmt.Sprintf(
		"LCS Rekursif memproses %d baris pemain (%d atribut) dalam %.3f ms dengan total %d operasi dasar.",
		akhir.UkuranN, m, akhir.RekMs, akhir.RekOps,
	)
}

// ============================================================================
// HTTP HANDLER & API
// ============================================================================

func kirimJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(data)
}

func tanganiInfo(w http.ResponseWriter, r *http.Request) {
	inisialisasiDataset()
	kirimJSON(w, ResponInfo{
		SumberData:    sumberDataset,
		TotalPemain:   len(daftarPemainAktif),
		DaftarAtribut: labelAtributFIFA,
	})
}

func tanganiPemain(w http.ResponseWriter, r *http.Request) {
	inisialisasiDataset()
	kata := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	batas := 40
	if b, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && b > 0 && b <= 100 {
		batas = b
	}

	hasil := make([]Pemain, 0, batas)
	for _, p := range daftarPemainAktif {
		if kata == "" ||
			strings.Contains(strings.ToLower(p.Nama), kata) ||
			strings.Contains(strings.ToLower(p.Klub), kata) ||
			strings.Contains(strings.ToLower(p.Posisi), kata) {
			hasil = append(hasil, p)
			if len(hasil) >= batas {
				break
			}
		}
	}
	kirimJSON(w, hasil)
}

func tanganiBenchmark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metode harus POST", http.StatusMethodNotAllowed)
		return
	}
	inisialisasiDataset()

	var req PermintaanBenchmark
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
		return
	}

	totalTersedia := len(daftarPemainAktif)
	if req.IndeksAcuan < 0 || req.IndeksAcuan >= totalTersedia {
		req.IndeksAcuan = 0
	}
	if req.JumlahAtribut < 5 || req.JumlahAtribut > len(labelAtributFIFA) {
		req.JumlahAtribut = len(labelAtributFIFA)
	}
	if req.Metode == "" {
		req.Metode = "keduanya"
	}

	// Bersihkan, batasi, hilangkan duplikat, dan urutkan variasi input size n
	unik := make(map[int]bool)
	daftarN := make([]int, 0, len(req.DaftarN))
	for _, n := range req.DaftarN {
		if n < 1 {
			continue
		}
		if n > totalTersedia {
			n = totalTersedia
		}
		if !unik[n] {
			unik[n] = true
			daftarN = append(daftarN, n)
		}
	}
	if len(daftarN) == 0 {
		http.Error(w, "Masukkan minimal satu ukuran input n yang valid", http.StatusBadRequest)
		return
	}
	sort.Ints(daftarN)

	acuan := daftarPemainAktif[req.IndeksAcuan]
	urutanAcuan := acuan.UrutanTier[:req.JumlahAtribut]
	pakaiIter := req.Metode == "keduanya" || req.Metode == "iteratif"
	pakaiRek := req.Metode == "keduanya" || req.Metode == "rekursif"

	hasil := make([]BarisBenchmark, 0, len(daftarN))
	for _, n := range daftarN {
		potongan := daftarPemainAktif[:n]
		baris := BarisBenchmark{
			UkuranN:    n,
			IterAktif:  pakaiIter,
			RekAktif:   pakaiRek,
			LebihCepat: "-",
		}

		if pakaiIter {
			ops, mikro := jalankanBatchIteratif(urutanAcuan, potongan, req.JumlahAtribut)
			baris.IterOps = ops
			baris.IterMikro = mikro
			baris.IterMs = mikro / 1000.0
		}

		if pakaiRek {
			ops, mikro := jalankanBatchRekursif(urutanAcuan, potongan, req.JumlahAtribut)
			baris.RekOps = ops
			baris.RekMikro = mikro
			baris.RekMs = mikro / 1000.0
		}

		if pakaiIter && pakaiRek && baris.IterMikro > 0 {
			baris.RasioRek = baris.RekMikro / baris.IterMikro
			if baris.IterMikro <= baris.RekMikro {
				baris.LebihCepat = "Iteratif"
			} else {
				baris.LebihCepat = "Rekursif"
			}
		}

		hasil = append(hasil, baris)
	}

	maksN := daftarN[len(daftarN)-1]
	topMirip := cariTopPemainMirip(acuan, daftarPemainAktif[:maksN], req.JumlahAtribut, 10)

	kirimJSON(w, ResponBenchmark{
		Acuan:         acuan,
		Metode:        req.Metode,
		JumlahAtribut: req.JumlahAtribut,
		MaksBarisUji:  maksN,
		Hasil:         hasil,
		TopMirip:      topMirip,
		Ringkasan:     buatRingkasan(hasil, req.JumlahAtribut),
	})
}

func tanganiBandingkan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metode harus POST", http.StatusMethodNotAllowed)
		return
	}
	inisialisasiDataset()

	var req PermintaanBandingkan
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
		return
	}
	total := len(daftarPemainAktif)
	if req.Indeks1 < 0 || req.Indeks1 >= total || req.Indeks2 < 0 || req.Indeks2 >= total {
		http.Error(w, "Indeks pemain tidak valid", http.StatusBadRequest)
		return
	}
	if req.JumlahAtribut < 5 || req.JumlahAtribut > len(labelAtributFIFA) {
		req.JumlahAtribut = len(labelAtributFIFA)
	}

	p1 := daftarPemainAktif[req.Indeks1]
	p2 := daftarPemainAktif[req.Indeks2]
	m := req.JumlahAtribut
	u1 := p1.UrutanTier[:m]
	u2 := p2.UrutanTier[:m]

	panjang, _, dp := lcsIteratif(u1, u2)
	pola, idx1, idx2 := lacakDetailLCS(u1, u2, dp)
	persen := (float64(panjang) / float64(m)) * 100.0

	kategori := "Berbeda Signifikan"
	switch {
	case persen >= 80:
		kategori = "Sangat Mirip"
	case persen >= 60:
		kategori = "Cukup Mirip"
	case persen >= 40:
		kategori = "Sedikit Mirip"
	}

	const ulang = 200
	var iterOps, rekOps int64

	mulaiIter := time.Now()
	for i := 0; i < ulang; i++ {
		_, iterOps, _ = lcsIteratif(u1, u2)
	}
	iterMikro := float64(time.Since(mulaiIter).Nanoseconds()) / float64(ulang) / 1000.0

	mulaiRek := time.Now()
	for i := 0; i < ulang; i++ {
		_, rekOps = lcsRekursif(u1, u2)
	}
	rekMikro := float64(time.Since(mulaiRek).Nanoseconds()) / float64(ulang) / 1000.0

	kirimJSON(w, ResponBandingkan{
		Pemain1:       p1,
		Pemain2:       p2,
		AtributDipake: labelAtributFIFA[:m],
		PanjangLCS:    panjang,
		PersenMirip:   persen,
		Kategori:      kategori,
		PolaCocok:     pola,
		IndeksCocok1:  idx1,
		IndeksCocok2:  idx2,
		IterMikro:     iterMikro,
		IterOps:       iterOps,
		RekMikro:      rekMikro,
		RekOps:        rekOps,
	})
}

func main() {
	inisialisasiDataset()

	http.HandleFunc("/api/info", tanganiInfo)
	http.HandleFunc("/api/pemain", tanganiPemain)
	http.HandleFunc("/api/benchmark", tanganiBenchmark)
	http.HandleFunc("/api/bandingkan", tanganiBandingkan)
	http.Handle("/", http.FileServer(http.Dir("public")))

	fmt.Printf("Server aktif di http://localhost:8080 | Dataset: %s (%d baris)\n", sumberDataset, len(daftarPemainAktif))
	log.Fatal(http.ListenAndServe(":8080", nil))
}