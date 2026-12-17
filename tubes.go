package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const fileDataset = "FIFA17_official_data.csv"

var daftarAtribut = []string{
	"Crossing",
	"Finishing",
	"ShortPassing",
	"Dribbling",
	"LongPassing",
	"BallControl",
	"Acceleration",
	"SprintSpeed",
	"Agility",
	"Reactions",
	"ShotPower",
	"Stamina",
	"Strength",
	"Vision",
	"GKDiving",
}

type Pemain struct {
	Indeks     int      `json:"indeks"`
	Nama       string   `json:"nama"`
	Posisi     string   `json:"posisi"`
	Klub       string   `json:"klub"`
	Overall    int      `json:"overall"`
	StatAsli   []int    `json:"statAsli"`
	UrutanTier []string `json:"urutanTier"`
}

type PemainRingkas struct {
	Indeks  int    `json:"indeks"`
	Nama    string `json:"nama"`
	Posisi  string `json:"posisi"`
	Klub    string `json:"klub"`
	Overall int    `json:"overall"`
}

type InfoResponse struct {
	SumberData  string `json:"sumberData"`
	TotalPemain int    `json:"totalPemain"`
}

type BenchmarkRequest struct {
	IndeksAcuan   int    `json:"indeksAcuan"`
	DaftarN       []int  `json:"daftarN"`
	Metode        string `json:"metode"`
	JumlahAtribut int    `json:"jumlahAtribut"`
}

type HasilSatuN struct {
	UkuranN    int     `json:"ukuranN"`
	IterAktif  bool    `json:"iterAktif"`
	IterMs     float64 `json:"iterMs"`
	IterMikro  float64 `json:"iterMikro"`
	IterOps    int64   `json:"iterOps"`
	RekAktif   bool    `json:"rekAktif"`
	RekMs      float64 `json:"rekMs"`
	RekMikro   float64 `json:"rekMikro"`
	RekOps     int64   `json:"rekOps"`
	RasioRek   float64 `json:"rasioRek"`
	LebihCepat string  `json:"lebihCepat"`
}

type HasilMirip struct {
	Peringkat   int      `json:"peringkat"`
	Nama        string   `json:"nama"`
	Posisi      string   `json:"posisi"`
	Klub        string   `json:"klub"`
	Overall     int      `json:"overall"`
	PanjangLCS  int      `json:"panjangLCS"`
	PersenMirip float64  `json:"persenMirip"`
	PolaCocok   []string `json:"polaCocok"`
}

type BenchmarkResponse struct {
	Acuan         PemainRingkas `json:"acuan"`
	Metode        string        `json:"metode"`
	JumlahAtribut int           `json:"jumlahAtribut"`
	MaksBarisUji  int           `json:"maksBarisUji"`
	Ringkasan     string        `json:"ringkasan"`
	Hasil         []HasilSatuN  `json:"hasil"`
	TopMirip      []HasilMirip  `json:"topMirip"`
}

type BandingkanRequest struct {
	Indeks1       int `json:"indeks1"`
	Indeks2       int `json:"indeks2"`
	JumlahAtribut int `json:"jumlahAtribut"`
}

type BandingkanResponse struct {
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

var (
	dataPemain []Pemain
	muBench    sync.Mutex
)

// ==================== SORTING MANUAL (PENGGANTI IMPORT "sort") ====================

// 1. Insertion Sort: mengurutkan daftar variasi input size n dari kecil ke besar
func insertionSortInt(arr []int) {
	for i := 1; i < len(arr); i++ {
		key := arr[i]
		j := i - 1
		for j >= 0 && arr[j] > key {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = key
	}
}

// 2. Selection Sort: mengambil Top-K pemain paling mirip (skor LCS tertinggi, tie-breaker Overall)
func selectionSortTopK(arr []HasilMirip, k int) {
	n := len(arr)
	batas := k
	if batas > n {
		batas = n
	}

	for i := 0; i < batas; i++ {
		idxMax := i
		for j := i + 1; j < n; j++ {
			if arr[j].PanjangLCS > arr[idxMax].PanjangLCS ||
				(arr[j].PanjangLCS == arr[idxMax].PanjangLCS && arr[j].Overall > arr[idxMax].Overall) {
				idxMax = j
			}
		}
		if idxMax != i {
			arr[i], arr[idxMax] = arr[idxMax], arr[i]
		}
	}
}

// ==================== ALGORITMA LCS ====================

// LCS Iteratif (Bottom-Up Dynamic Programming)
func lcsIteratif(a, b []string) (int, int64) {
	m := len(a)
	n := len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	var ops int64
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			ops++
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else if dp[i-1][j] >= dp[i][j-1] {
				dp[i][j] = dp[i-1][j]
			} else {
				dp[i][j] = dp[i][j-1]
			}
		}
	}

	return dp[m][n], ops
}

// LCS Rekursif (Top-Down dengan Memoisasi)
func lcsRekursif(a, b []string) (int, int64) {
	m := len(a)
	n := len(b)
	memo := make([][]int, m+1)
	for i := range memo {
		memo[i] = make([]int, n+1)
		for j := range memo[i] {
			memo[i][j] = -1
		}
	}

	var ops int64
	var solve func(i, j int) int
	solve = func(i, j int) int {
		if i == 0 || j == 0 {
			return 0
		}
		if memo[i][j] != -1 {
			return memo[i][j]
		}
		ops++
		if a[i-1] == b[j-1] {
			memo[i][j] = 1 + solve(i-1, j-1)
		} else {
			atas := solve(i-1, j)
			kiri := solve(i, j-1)
			if atas >= kiri {
				memo[i][j] = atas
			} else {
				memo[i][j] = kiri
			}
		}
		return memo[i][j]
	}

	hasil := solve(m, n)
	return hasil, ops
}

// Rekonstruksi pola subsequence & indeks atribut yang cocok
func lcsBacktrack(a, b []string) (int, []string, []int, []int) {
	m := len(a)
	n := len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else if dp[i-1][j] >= dp[i][j-1] {
				dp[i][j] = dp[i-1][j]
			} else {
				dp[i][j] = dp[i][j-1]
			}
		}
	}

	pola := []string{}
	idx1 := []int{}
	idx2 := []int{}
	i, j := m, n
	for i > 0 && j > 0 {
		if a[i-1] == b[j-1] {
			pola = append(pola, a[i-1])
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

	// Balik urutan karena backtrack berjalan dari belakang ke depan
	for l, r := 0, len(pola)-1; l < r; l, r = l+1, r-1 {
		pola[l], pola[r] = pola[r], pola[l]
		idx1[l], idx1[r] = idx1[r], idx1[l]
		idx2[l], idx2[r] = idx2[r], idx2[l]
	}

	return dp[m][n], pola, idx1, idx2
}

// ==================== PEMBACAAN DATASET CSV ====================

func konversiTier(nilai int) string {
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

func normalisasiHeader(s string) string {
	s = strings.TrimPrefix(s, "\uFEFF")
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "_", "")
	return s
}

func parseAngka(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return int(f)
	}
	return 0
}

func bersihkanPosisi(s string) string {
	s = strings.TrimSpace(s)
	if strings.Contains(s, ">") && strings.Contains(s, "<") {
		awal := strings.Index(s, ">")
		akhir := strings.LastIndex(s, "<")
		if awal != -1 && akhir > awal {
			s = strings.TrimSpace(s[awal+1 : akhir])
		}
	}
	if s == "" {
		return "-"
	}
	return s
}

func muatDataset(namaFile string) ([]Pemain, error) {
	f, err := os.Open(namaFile)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	semuaBaris, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(semuaBaris) < 2 {
		return nil, fmt.Errorf("file CSV kosong")
	}

	petaKolom := make(map[string]int)
	for idx, h := range semuaBaris[0] {
		petaKolom[normalisasiHeader(h)] = idx
	}

	cariKolom := func(kandidat ...string) int {
		for _, k := range kandidat {
			if idx, ok := petaKolom[normalisasiHeader(k)]; ok {
				return idx
			}
		}
		return -1
	}

	colNama := cariKolom("Name")
	colKlub := cariKolom("Club")
	colOverall := cariKolom("Overall")
	colPosisi := cariKolom("Best Position", "Position")

	colAtribut := make([]int, len(daftarAtribut))
	for i, atr := range daftarAtribut {
		colAtribut[i] = cariKolom(atr)
	}

	hasil := make([]Pemain, 0, len(semuaBaris)-1)
	for _, row := range semuaBaris[1:] {
		if colNama < 0 || colNama >= len(row) {
			continue
		}
		nama := strings.TrimSpace(row[colNama])
		if nama == "" {
			continue
		}

		klub := "-"
		if colKlub >= 0 && colKlub < len(row) && strings.TrimSpace(row[colKlub]) != "" {
			klub = strings.TrimSpace(row[colKlub])
		}

		posisi := "-"
		if colPosisi >= 0 && colPosisi < len(row) {
			posisi = bersihkanPosisi(row[colPosisi])
		}

		overall := 0
		if colOverall >= 0 && colOverall < len(row) {
			overall = parseAngka(row[colOverall])
		}

		stats := make([]int, len(daftarAtribut))
		tiers := make([]string, len(daftarAtribut))
		for i, cIdx := range colAtribut {
			val := 0
			if cIdx >= 0 && cIdx < len(row) {
				val = parseAngka(row[cIdx])
			}
			stats[i] = val
			tiers[i] = konversiTier(val)
		}

		hasil = append(hasil, Pemain{
			Indeks:     len(hasil),
			Nama:       nama,
			Posisi:     posisi,
			Klub:       klub,
			Overall:    overall,
			StatAsli:   stats,
			UrutanTier: tiers,
		})
	}

	return hasil, nil
}

// ==================== HTTP HANDLERS ====================

func kirimJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func handleInfo(w http.ResponseWriter, r *http.Request) {
	kirimJSON(w, http.StatusOK, InfoResponse{
		SumberData:  fileDataset,
		TotalPemain: len(dataPemain),
	})
}

func handlePemain(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	limit := 40
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if v, err := strconv.Atoi(lStr); err == nil && v > 0 {
			limit = v
		}
	}

	hasil := make([]PemainRingkas, 0, limit)
	for _, p := range dataPemain {
		if q == "" ||
			strings.Contains(strings.ToLower(p.Nama), q) ||
			strings.Contains(strings.ToLower(p.Klub), q) ||
			strings.Contains(strings.ToLower(p.Posisi), q) {
			hasil = append(hasil, PemainRingkas{
				Indeks:  p.Indeks,
				Nama:    p.Nama,
				Posisi:  p.Posisi,
				Klub:    p.Klub,
				Overall: p.Overall,
			})
			if len(hasil) >= limit {
				break
			}
		}
	}

	kirimJSON(w, http.StatusOK, hasil)
}

func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req BenchmarkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
		return
	}

	if req.IndeksAcuan < 0 || req.IndeksAcuan >= len(dataPemain) {
		http.Error(w, "Indeks pemain acuan tidak valid", http.StatusBadRequest)
		return
	}

	m := req.JumlahAtribut
	if m < 1 || m > len(daftarAtribut) {
		m = len(daftarAtribut)
	}

	metode := req.Metode
	if metode != "iteratif" && metode != "rekursif" && metode != "keduanya" {
		metode = "keduanya"
	}

	// Filter batas valid, urutkan dengan Insertion Sort manual, lalu hapus duplikat
	validN := make([]int, 0, len(req.DaftarN))
	for _, n := range req.DaftarN {
		if n < 1 {
			continue
		}
		if n > len(dataPemain) {
			n = len(dataPemain)
		}
		validN = append(validN, n)
	}
	if len(validN) == 0 {
		http.Error(w, "Daftar input size n kosong", http.StatusBadRequest)
		return
	}

	insertionSortInt(validN)

	unikN := make([]int, 0, len(validN))
	for _, n := range validN {
		if len(unikN) == 0 || unikN[len(unikN)-1] != n {
			unikN = append(unikN, n)
		}
	}

	muBench.Lock()
	defer muBench.Unlock()

	acuan := dataPemain[req.IndeksAcuan]
	seqAcuan := acuan.UrutanTier[:m]
	jalankanIter := metode == "keduanya" || metode == "iteratif"
	jalankanRek := metode == "keduanya" || metode == "rekursif"

	hasilBench := make([]HasilSatuN, 0, len(unikN))

	for _, n := range unikN {
		item := HasilSatuN{
			UkuranN:   n,
			IterAktif: jalankanIter,
			RekAktif:  jalankanRek,
		}

		if jalankanIter {
			runtime.GC()
			mulai := time.Now()
			var totalOps int64
			for i := 0; i < n; i++ {
				_, ops := lcsIteratif(seqAcuan, dataPemain[i].UrutanTier[:m])
				totalOps += ops
			}
			durasi := time.Since(mulai)
			item.IterMikro = float64(durasi.Nanoseconds()) / 1000.0
			item.IterMs = item.IterMikro / 1000.0
			item.IterOps = totalOps
		}

		if jalankanRek {
			runtime.GC()
			mulai := time.Now()
			var totalOps int64
			for i := 0; i < n; i++ {
				_, ops := lcsRekursif(seqAcuan, dataPemain[i].UrutanTier[:m])
				totalOps += ops
			}
			durasi := time.Since(mulai)
			item.RekMikro = float64(durasi.Nanoseconds()) / 1000.0
			item.RekMs = item.RekMikro / 1000.0
			item.RekOps = totalOps
		}

		if jalankanIter && jalankanRek {
			if item.IterMikro > 0 {
				item.RasioRek = item.RekMikro / item.IterMikro
			}
			if item.IterMikro <= item.RekMikro {
				item.LebihCepat = "Iteratif"
			} else {
				item.LebihCepat = "Rekursif"
			}
		}

		hasilBench = append(hasilBench, item)
	}

	// Hitung Top 10 pemain paling mirip dari input size n terbesar menggunakan Selection Sort
	maksN := unikN[len(unikN)-1]
	kandidat := make([]HasilMirip, 0, maksN)
	for i := 0; i < maksN; i++ {
		if dataPemain[i].Indeks == acuan.Indeks {
			continue
		}
		panjang, pola, _, _ := lcsBacktrack(seqAcuan, dataPemain[i].UrutanTier[:m])
		persen := (float64(panjang) / float64(m)) * 100.0
		kandidat = append(kandidat, HasilMirip{
			Nama:        dataPemain[i].Nama,
			Posisi:      dataPemain[i].Posisi,
			Klub:        dataPemain[i].Klub,
			Overall:     dataPemain[i].Overall,
			PanjangLCS:  panjang,
			PersenMirip: persen,
			PolaCocok:   pola,
		})
	}

	selectionSortTopK(kandidat, 10)
	if len(kandidat) > 10 {
		kandidat = kandidat[:10]
	}
	for i := range kandidat {
		kandidat[i].Peringkat = i + 1
	}

	// Ringkasan analisis
	akhir := hasilBench[len(hasilBench)-1]
	var ringkasan string
	if jalankanIter && jalankanRek {
		ringkasan = fmt.Sprintf(
			"Pada n = %d baris (%d atribut), LCS Iteratif membutuhkan %.3f ms (%d operasi) sedangkan LCS Rekursif membutuhkan %.3f ms (%d operasi). Metode %s tercatat lebih cepat pada skala maksimal ini.",
			akhir.UkuranN, m, akhir.IterMs, akhir.IterOps, akhir.RekMs, akhir.RekOps, akhir.LebihCepat,
		)
	} else if jalankanIter {
		ringkasan = fmt.Sprintf(
			"Pengujian LCS Iteratif terhadap %d baris (%d atribut) selesai dalam %.3f ms dengan total %d operasi dasar.",
			akhir.UkuranN, m, akhir.IterMs, akhir.IterOps,
		)
	} else {
		ringkasan = fmt.Sprintf(
			"Pengujian LCS Rekursif terhadap %d baris (%d atribut) selesai dalam %.3f ms dengan total %d operasi dasar.",
			akhir.UkuranN, m, akhir.RekMs, akhir.RekOps,
		)
	}

	resp := BenchmarkResponse{
		Acuan: PemainRingkas{
			Indeks:  acuan.Indeks,
			Nama:    acuan.Nama,
			Posisi:  acuan.Posisi,
			Klub:    acuan.Klub,
			Overall: acuan.Overall,
		},
		Metode:        metode,
		JumlahAtribut: m,
		MaksBarisUji:  maksN,
		Ringkasan:     ringkasan,
		Hasil:         hasilBench,
		TopMirip:      kandidat,
	}

	kirimJSON(w, http.StatusOK, resp)
}

func kategoriKemiripan(persen float64) string {
	switch {
	case persen >= 80:
		return "Sangat Mirip"
	case persen >= 60:
		return "Cukup Mirip"
	case persen >= 40:
		return "Kemiripan Sedang"
	default:
		return "Gaya Berbeda"
	}
}

func handleBandingkan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req BandingkanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
		return
	}

	if req.Indeks1 < 0 || req.Indeks1 >= len(dataPemain) ||
		req.Indeks2 < 0 || req.Indeks2 >= len(dataPemain) {
		http.Error(w, "Indeks pemain tidak valid", http.StatusBadRequest)
		return
	}

	m := req.JumlahAtribut
	if m < 1 || m > len(daftarAtribut) {
		m = len(daftarAtribut)
	}

	p1 := dataPemain[req.Indeks1]
	p2 := dataPemain[req.Indeks2]
	seq1 := p1.UrutanTier[:m]
	seq2 := p2.UrutanTier[:m]

	mulaiIter := time.Now()
	_, iterOps := lcsIteratif(seq1, seq2)
	iterMikro := float64(time.Since(mulaiIter).Nanoseconds()) / 1000.0

	mulaiRek := time.Now()
	_, rekOps := lcsRekursif(seq1, seq2)
	rekMikro := float64(time.Since(mulaiRek).Nanoseconds()) / 1000.0

	panjang, pola, idx1, idx2 := lcsBacktrack(seq1, seq2)
	persen := (float64(panjang) / float64(m)) * 100.0

	kirimJSON(w, http.StatusOK, BandingkanResponse{
		Pemain1:       p1,
		Pemain2:       p2,
		AtributDipake: daftarAtribut[:m],
		PanjangLCS:    panjang,
		PersenMirip:   persen,
		Kategori:      kategoriKemiripan(persen),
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
	var err error
	dataPemain, err = muatDataset(fileDataset)
	if err != nil {
		log.Fatalf("Gagal memuat %s: %v", fileDataset, err)
	}
	fmt.Printf("Dataset %s berhasil dimuat (%d pemain).\n", fileDataset, len(dataPemain))

	http.HandleFunc("/api/info", handleInfo)
	http.HandleFunc("/api/pemain", handlePemain)
	http.HandleFunc("/api/benchmark", handleBenchmark)
	http.HandleFunc("/api/bandingkan", handleBandingkan)
	http.Handle("/", http.FileServer(http.Dir("public")))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server berjalan di http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
