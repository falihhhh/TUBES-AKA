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

// Player merepresentasikan profil statistik performa pemain FIFA
type Player struct {
	Name     string
	Club     string
	Position string
	RawStats []int
	TierSeq  []string
}

// BenchmarkRow menyimpan satu baris hasil pengujian untuk tabel, grafik, dan CSV
type BenchmarkRow struct {
	InputSize       int
	Scenario        string
	LCSLength       int
	IterOps         int64
	IterMicros      float64
	RekMemoOps      int64
	RekMemoMicros   float64
	RekMurniOps     int64
	RekMurniMicros  float64
	RekMurniSkipped bool
}

var statLabels = []string{
	"Overall", "Finishing", "ShortPassing", "Dribbling", "SprintSpeed",
	"Agility", "Reactions", "ShotPower", "Stamina", "Strength",
	"Vision", "Composure", "Interceptions", "StandingTackle", "GKReflexes",
}

const maxPureRecursiveN = 15 // Batas aman rekursif murni untuk Average/Worst case agar program tidak hang

// ============================================================================
// KONVERSI STATISTIK FIFA -> URUTAN TIER PERFORMA (UNTUK LCS)
// ============================================================================

// ratingToTier mendiskretisasi nilai atribut FIFA (0-99) ke 5 kelas performa
func ratingToTier(val int) string {
	switch {
	case val >= 85:
		return "S" // Elite (85-99)
	case val >= 75:
		return "A" // Tinggi (75-84)
	case val >= 65:
		return "B" // Menengah (65-74)
	case val >= 50:
		return "C" // Cukup (50-64)
	default:
		return "D" // Rendah (<50)
	}
}

func buildTierSequence(raw []int) []string {
	seq := make([]string, len(raw))
	for i, v := range raw {
		seq[i] = ratingToTier(v)
	}
	return seq
}

// defaultPlayers menyediakan sampel nyata dari dataset FIFA Players Stats
// sehingga program langsung bisa dijalankan meski file CSV Kaggle belum diunduh.
func defaultPlayers() []Player {
	rawList := []struct {
		name, club, pos string
		stats           []int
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

	players := make([]Player, 0, len(rawList))
	for _, p := range rawList {
		players = append(players, Player{
			Name:     p.name,
			Club:     p.club,
			Position: p.pos,
			RawStats: p.stats,
			TierSeq:  buildTierSequence(p.stats),
		})
	}
	return players
}

// parseFIFAStat mengonversi nilai kolom CSV FIFA (misal "85", "85.0", "85+2") menjadi int
func parseFIFAStat(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	for _, sep := range []string{"+", "-", "."} {
		if idx := strings.Index(s, sep); idx != -1 {
			s = s[:idx]
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return v, true
}

// loadPlayersFromCSV membaca file CSV dataset Kaggle FIFA/Football Players Stats
func loadPlayersFromCSV(filename string, limit int) ([]Player, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1

	headers, err := reader.Read()
	if err != nil {
		return nil, err
	}

	// Pemetaan indeks kolom (case-insensitive)
	colIdx := make(map[string]int)
	for i, h := range headers {
		clean := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		colIdx[clean] = i
	}

	nameIdx, okName := colIdx["name"]
	if !okName {
		return nil, fmt.Errorf("kolom 'Name' tidak ditemukan pada CSV")
	}
	clubIdx, hasClub := colIdx["club"]
	posIdx, hasPos := colIdx["best position"]
	if !hasPos {
		posIdx, hasPos = colIdx["position"]
	}

	// Cari kolom statistik numerik yang cocok dengan statLabels
	var activeStatIndices []int
	for _, label := range statLabels {
		key := strings.ToLower(label)
		if idx, ok := colIdx[key]; ok {
			activeStatIndices = append(activeStatIndices, idx)
		}
	}

	// Fallback: jika nama kolom berbeda, ambil semua kolom numerik setelah kolom profil
	useFallbackCols := len(activeStatIndices) < 5

	var players []Player
	for len(players) < limit {
		rec, err := reader.Read()
		if err != nil {
			break
		}
		if nameIdx >= len(rec) {
			continue
		}

		name := strings.TrimSpace(rec[nameIdx])
		if name == "" {
			continue
		}

		club := "-"
		if hasClub && clubIdx < len(rec) && strings.TrimSpace(rec[clubIdx]) != "" {
			club = strings.TrimSpace(rec[clubIdx])
		}
		pos := "-"
		if hasPos && posIdx < len(rec) && strings.TrimSpace(rec[posIdx]) != "" {
			pos = strings.TrimSpace(rec[posIdx])
		}

		var rawStats []int
		if !useFallbackCols {
			for _, idx := range activeStatIndices {
				if idx < len(rec) {
					if v, ok := parseFIFAStat(rec[idx]); ok {
						rawStats = append(rawStats, v)
					} else {
						rawStats = append(rawStats, 50)
					}
				}
			}
		} else {
			for i := 0; i < len(rec); i++ {
				if i == nameIdx || i == clubIdx || i == posIdx {
					continue
				}
				if v, ok := parseFIFAStat(rec[i]); ok && v >= 0 && v <= 99 {
					rawStats = append(rawStats, v)
					if len(rawStats) == 15 {
						break
					}
				}
			}
		}

		if len(rawStats) >= 5 {
			players = append(players, Player{
				Name:     name,
				Club:     club,
				Position: pos,
				RawStats: rawStats,
				TierSeq:  buildTierSequence(rawStats),
			})
		}
	}

	if len(players) == 0 {
		return nil, fmt.Errorf("tidak ada data pemain valid yang berhasil dibaca")
	}
	return players, nil
}

// ============================================================================
// IMPLEMENTASI ALGORITMA LCS (ITERATIF & REKURSIF)
// ============================================================================

// 1. LCS Iteratif (Bottom-Up Dynamic Programming)
// Kompleksitas Waktu: Theta(n * m) untuk Best, Average, maupun Worst Case.
func lcsIteratif(seqA, seqB []string) (int, int64, [][]int) {
	n, m := len(seqA), len(seqB)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}

	var ops int64 // Operasi dasar: perbandingan elemen seqA[i-1] == seqB[j-1]
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			ops++
			if seqA[i-1] == seqB[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else if dp[i-1][j] >= dp[i][j-1] {
				dp[i][j] = dp[i-1][j]
			} else {
				dp[i][j] = dp[i][j-1]
			}
		}
	}
	return dp[n][m], ops, dp
}

// reconstructLCS melacak kembali elemen subsequence terpanjang dari tabel DP
func reconstructLCS(seqA, seqB []string, dp [][]int) []string {
	i, j := len(seqA), len(seqB)
	var rev []string
	for i > 0 && j > 0 {
		if seqA[i-1] == seqB[j-1] {
			rev = append(rev, seqA[i-1])
			i--
			j--
		} else if dp[i-1][j] >= dp[i][j-1] {
			i--
		} else {
			j--
		}
	}
	// Balik urutan agar dari awal ke akhir
	for l, r := 0, len(rev)-1; l < r; l, r = l+1, r-1 {
		rev[l], rev[r] = rev[r], rev[l]
	}
	return rev
}

// 2. LCS Rekursif dengan Memoisasi (Top-Down Dynamic Programming)
// Kompleksitas Waktu: Best Case Omega(n), Worst/Average Case O(n * m) sesuai sheet.
func lcsRekursifMemo(seqA, seqB []string) (int, int64) {
	n, m := len(seqA), len(seqB)
	memo := make([][]int, n+1)
	for i := range memo {
		memo[i] = make([]int, m+1)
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
		ops++ // Operasi dasar: perbandingan elemen pada submasalah baru
		if seqA[i-1] == seqB[j-1] {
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

	return solve(n, m), ops
}

// 3. LCS Rekursif Murni (Tanpa Memoisasi)
// Kompleksitas Waktu: Best Case Omega(n), Worst Case O(2^(n+m)).
func lcsRekursifMurni(seqA, seqB []string) (int, int64) {
	var ops int64
	var solve func(i, j int) int
	solve = func(i, j int) int {
		if i == 0 || j == 0 {
			return 0
		}
		ops++ // Operasi dasar: perbandingan elemen
		if seqA[i-1] == seqB[j-1] {
			return 1 + solve(i-1, j-1)
		}
		atas := solve(i-1, j)
		kiri := solve(i, j-1)
		if atas >= kiri {
			return atas
		}
		return kiri
	}

	return solve(len(seqA), len(seqB)), ops
}

// ============================================================================
// GENERATOR DATA UJI (BEST CASE, AVERAGE CASE, WORST CASE)
// ============================================================================

// generateSequences membangkitkan 2 urutan tier performa sepanjang n
// sesuai skenario yang dipilih untuk pengujian berbagai ukuran input.
func generateSequences(n int, scenario string) ([]string, []string) {
	tiers := []string{"S", "A", "B", "C", "D"}
	rng := rand.New(rand.NewSource(42 + int64(n)))

	seqA := make([]string, n)
	seqB := make([]string, n)

	switch scenario {
	case "best":
		// Best Case: Kedua pemain punya profil performa 100% identik
		for i := 0; i < n; i++ {
			t := tiers[i%len(tiers)]
			seqA[i] = t
			seqB[i] = t
		}
	case "worst":
		// Worst Case: Profil performa 0% cocok (misal pemain serang murni vs atribut berbeda total)
		for i := 0; i < n; i++ {
			seqA[i] = "S"
			seqB[i] = "D"
		}
	default:
		// Average Case: Urutan tier performa acak menyerupai data pemain FIFA bervariasi
		for i := 0; i < n; i++ {
			seqA[i] = tiers[rng.Intn(len(tiers))]
			seqB[i] = tiers[rng.Intn(len(tiers))]
		}
	}
	return seqA, seqB
}

// measureMicros mengukur rata-rata running time dalam mikrodetik agar presisi di Windows
func measureMicros(repeat int, fn func() (int, int64)) (int, int64, float64) {
	if repeat < 1 {
		repeat = 1
	}
	var lastLen int
	var lastOps int64

	start := time.Now()
	for r := 0; r < repeat; r++ {
		lastLen, lastOps = fn()
	}
	elapsed := time.Since(start)
	avgMicros := float64(elapsed.Nanoseconds()) / float64(repeat) / 1000.0
	return lastLen, lastOps, avgMicros
}

func recommendedRepeats(n int, isPureRecursive bool, scenario string) int {
	if isPureRecursive {
		if scenario == "best" && n <= 200 {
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

// ============================================================================
// VISUALISASI TABEL, GRAFIK ASCII, DAN EKSPOR CSV
// ============================================================================

func printBenchmarkTable(rows []BenchmarkRow) {
	fmt.Println("\n=========================================================================================================")
	fmt.Println("                      TABEL PERBANDINGAN RUNNING TIME ALGORITMA LCS (FIFA STATS)                         ")
	fmt.Println("=========================================================================================================")
	fmt.Printf("%-6s | %-8s | %-5s | %-12s | %-12s | %-12s | %-12s | %-15s\n",
		"n", "Skenario", "LCS", "Iteratif(us)", "Ops Iter", "RekMemo(us)", "Ops Memo", "RekMurni(us)")
	fmt.Println("---------------------------------------------------------------------------------------------------------")
	for _, r := range rows {
		murniStr := fmt.Sprintf("%.2f", r.RekMurniMicros)
		if r.RekMurniSkipped {
			murniStr = "> batas (exp)"
		}
		fmt.Printf("%-6d | %-8s | %-5d | %-12.2f | %-12d | %-12.2f | %-12d | %-15s\n",
			r.InputSize, r.Scenario, r.LCSLength,
			r.IterMicros, r.IterOps,
			r.RekMemoMicros, r.RekMemoOps,
			murniStr)
	}
	fmt.Println("=========================================================================================================")
	fmt.Println("Catatan: 1 ms = 1.000 us (mikrodetik). Ops = jumlah eksekusi operasi dasar C(n).")
}

func makeBar(val, maxVal float64, maxWidth int) string {
	if maxVal <= 0 || val <= 0 {
		return ""
	}
	length := int(math.Round((val / maxVal) * float64(maxWidth)))
	if length < 1 {
		length = 1
	}
	if length > maxWidth {
		length = maxWidth
	}
	return strings.Repeat("#", length)
}

func printASCIICharts(rows []BenchmarkRow) {
	const barWidth = 42

	// Grafik 1: Iteratif (DP) vs Rekursif Memoisasi (O(n*m))
	maxDP := 0.0
	for _, r := range rows {
		if r.IterMicros > maxDP {
			maxDP = r.IterMicros
		}
		if r.RekMemoMicros > maxDP {
			maxDP = r.RekMemoMicros
		}
	}

	fmt.Println("\n-------------------------------------------------------------------------")
	fmt.Println("  GRAFIK 1: RUNNING TIME ITERATIF (DP) vs REKURSIF MEMOISASI (mikrodetik)")
	fmt.Println("-------------------------------------------------------------------------")
	for _, r := range rows {
		fmt.Printf("n = %-5d | Iteratif : %-42s (%.2f us)\n",
			r.InputSize, makeBar(r.IterMicros, maxDP, barWidth), r.IterMicros)
		fmt.Printf("          | Rek-Memo : %-42s (%.2f us)\n",
			makeBar(r.RekMemoMicros, maxDP, barWidth), r.RekMemoMicros)
		fmt.Println("          |")
	}

	// Grafik 2: Iteratif (DP) vs Rekursif Murni (hanya untuk n yang dieksekusi)
	hasMurni := false
	maxMurni := 0.0
	for _, r := range rows {
		if !r.RekMurniSkipped {
			hasMurni = true
			if r.IterMicros > maxMurni {
				maxMurni = r.IterMicros
			}
			if r.RekMurniMicros > maxMurni {
				maxMurni = r.RekMurniMicros
			}
		}
	}

	if hasMurni {
		fmt.Println("-------------------------------------------------------------------------")
		fmt.Println("  GRAFIK 2: RUNNING TIME ITERATIF (DP) vs REKURSIF MURNI (mikrodetik)")
		fmt.Println("-------------------------------------------------------------------------")
		for _, r := range rows {
			if r.RekMurniSkipped {
				continue
			}
			fmt.Printf("n = %-5d | Iteratif : %-42s (%.2f us)\n",
				r.InputSize, makeBar(r.IterMicros, maxMurni, barWidth), r.IterMicros)
			fmt.Printf("          | Rek-Murni: %-42s (%.2f us)\n",
				makeBar(r.RekMurniMicros, maxMurni, barWidth), r.RekMurniMicros)
			fmt.Println("          |")
		}
	}
}

func exportBenchmarkCSV(filename string, rows []BenchmarkRow) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	w := csv.NewWriter(file)
	defer w.Flush()

	header := []string{
		"Input_Size_n", "Skenario", "Panjang_LCS",
		"Iteratif_us", "Iteratif_Ops",
		"Rekursif_Memo_us", "Rekursif_Memo_Ops",
		"Rekursif_Murni_us", "Rekursif_Murni_Ops",
	}
	if err := w.Write(header); err != nil {
		return err
	}

	for _, r := range rows {
		murniTime := fmt.Sprintf("%.4f", r.RekMurniMicros)
		murniOps := strconv.FormatInt(r.RekMurniOps, 10)
		if r.RekMurniSkipped {
			murniTime = "SKIPPED"
			murniOps = "SKIPPED"
		}
		rec := []string{
			strconv.Itoa(r.InputSize),
			r.Scenario,
			strconv.Itoa(r.LCSLength),
			fmt.Sprintf("%.4f", r.IterMicros),
			strconv.FormatInt(r.IterOps, 10),
			fmt.Sprintf("%.4f", r.RekMemoMicros),
			strconv.FormatInt(r.RekMemoOps, 10),
			murniTime,
			murniOps,
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	return nil
}

// ============================================================================
// HELPER INPUT TERMINAL
// ============================================================================

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func readInt(reader *bufio.Reader, prompt string) int {
	for {
		raw := readLine(reader, prompt)
		val, err := strconv.Atoi(raw)
		if err == nil {
			return val
		}
		fmt.Println("Input tidak valid. Masukkan angka bulat.")
	}
}

func chooseScenario(reader *bufio.Reader) string {
	fmt.Println("\nPilih Skenario Pengujian:")
	fmt.Println("1. Best Case    (Urutan statistik 100% sama)")
	fmt.Println("2. Average Case (Urutan statistik acak / profil umum FIFA)")
	fmt.Println("3. Worst Case   (Urutan statistik 0% sama / tidak ada irisan)")
	switch readInt(reader, "Pilihan skenario (1-3): ") {
	case 1:
		return "best"
	case 3:
		return "worst"
	default:
		return "average"
	}
}

// ============================================================================
// FITUR MENU UTAMA
// ============================================================================

// Menu 1: Studi Kasus Nyata — Bandingkan Kemiripan Gaya Main 2 Pemain FIFA
func menuComparePlayers(reader *bufio.Reader, players []Player) {
	fmt.Println("\n=== DAFTAR PEMAIN FIFA TERSEDIA ===")
	for i, p := range players {
		fmt.Printf("%2d. %-22s | Posisi: %-4s | Klub: %s\n", i+1, p.Name, p.Position, p.Club)
	}

	idx1 := readInt(reader, "\nPilih nomor Pemain 1: ") - 1
	idx2 := readInt(reader, "Pilih nomor Pemain 2: ") - 1
	if idx1 < 0 || idx1 >= len(players) || idx2 < 0 || idx2 >= len(players) {
		fmt.Println("Nomor pemain di luar jangkauan.")
		return
	}

	p1, p2 := players[idx1], players[idx2]
	fmt.Println("\nPilih Metode Algoritma:")
	fmt.Println("1. Iteratif (Bottom-Up DP)")
	fmt.Println("2. Rekursif dengan Memoisasi (Top-Down DP)")
	fmt.Println("3. Rekursif Murni (Tanpa Memoisasi)")
	fmt.Println("4. Bandingkan Semua Metode")
	metode := readInt(reader, "Pilihan metode (1-4): ")

	fmt.Printf("\nPemain 1: %s (%s)\nUrutan Tier: %v\n", p1.Name, p1.Position, p1.TierSeq)
	fmt.Printf("Pemain 2: %s (%s)\nUrutan Tier: %v\n", p2.Name, p2.Position, p2.TierSeq)

	// Hitung LCS & subsequence untuk interpretasi gaya bermain
	lcsLen, _, dp := lcsIteratif(p1.TierSeq, p2.TierSeq)
	subseq := reconstructLCS(p1.TierSeq, p2.TierSeq, dp)
	similarity := (2.0 * float64(lcsLen) / float64(len(p1.TierSeq)+len(p2.TierSeq))) * 100.0

	fmt.Printf("\nPanjang LCS       : %d dari %d atribut\n", lcsLen, len(p1.TierSeq))
	fmt.Printf("Pola LCS Cocok    : %v\n", subseq)
	fmt.Printf("Kemiripan Gaya    : %.2f%%\n", similarity)

	fmt.Println("\nHasil Pengukuran Running Time:")
	fmt.Printf("%-26s | %-10s | %-12s | %-14s\n", "Metode", "Hasil LCS", "Operasi C(n)", "Running Time")
	fmt.Println("-----------------------------------------------------------------------")

	if metode == 1 || metode == 4 {
		res, ops, us := measureMicros(100, func() (int, int64) {
			l, o, _ := lcsIteratif(p1.TierSeq, p2.TierSeq)
			return l, o
		})
		fmt.Printf("%-26s | %-10d | %-12d | %.2f us\n", "Iteratif (Bottom-Up DP)", res, ops, us)
	}
	if metode == 2 || metode == 4 {
		res, ops, us := measureMicros(100, func() (int, int64) {
			return lcsRekursifMemo(p1.TierSeq, p2.TierSeq)
		})
		fmt.Printf("%-26s | %-10d | %-12d | %.2f us\n", "Rekursif Memo (Top-Down)", res, ops, us)
	}
	if metode == 3 || metode == 4 {
		if len(p1.TierSeq) <= maxPureRecursiveN {
			res, ops, us := measureMicros(1, func() (int, int64) {
				return lcsRekursifMurni(p1.TierSeq, p2.TierSeq)
			})
			fmt.Printf("%-26s | %-10d | %-12d | %.2f us\n", "Rekursif Murni", res, ops, us)
		} else {
			fmt.Printf("%-26s | %-10s | %-12s | %s\n", "Rekursif Murni", "-", "-", "Dilewati (n > 15)")
		}
	}
}

// Menu 2: Uji Satuan Berdasarkan Pilihan Metode & Input Size (Req #2 & #3)
func menuSingleTest(reader *bufio.Reader) {
	fmt.Println("\n=== UJI SATUAN ALGORITMA LCS ===")
	fmt.Println("1. Iteratif (Bottom-Up DP) — O(n*m)")
	fmt.Println("2. Rekursif dengan Memoisasi (Top-Down DP) — O(n*m)")
	fmt.Println("3. Rekursif Murni (Tanpa Memoisasi) — O(2^(n+m))")
	metode := readInt(reader, "Pilih metode (1-3): ")
	if metode < 1 || metode > 3 {
		fmt.Println("Pilihan metode tidak valid.")
		return
	}

	scenario := chooseScenario(reader)
	n := readInt(reader, "\nMasukkan ukuran input (n, misal 10 / 100 / 1000): ")
	if n <= 0 {
		fmt.Println("Ukuran input harus lebih besar dari 0.")
		return
	}
	if n > 5000 {
		fmt.Println("Peringatan: n > 5000 membutuhkan RAM besar untuk tabel DP n*n. Gunakan n <= 5000.")
		return
	}
	if metode == 3 && scenario != "best" && n > maxPureRecursiveN {
		fmt.Printf("Peringatan: Rekursif Murni pada %s case dengan n=%d akan berjalan sangat lama (eksponensial).\n", scenario, n)
		fmt.Printf("Gunakan n <= %d atau pilih metode Rekursif Memoisasi.\n", maxPureRecursiveN)
		return
	}

	seqA, seqB := generateSequences(n, scenario)

	var lcsLen int
	var ops int64
	var us float64
	var label string

	switch metode {
	case 1:
		label = "Iteratif (Bottom-Up DP)"
		rep := recommendedRepeats(n, false, scenario)
		lcsLen, ops, us = measureMicros(rep, func() (int, int64) {
			l, o, _ := lcsIteratif(seqA, seqB)
			return l, o
		})
	case 2:
		label = "Rekursif Memoisasi (Top-Down DP)"
		rep := recommendedRepeats(n, false, scenario)
		lcsLen, ops, us = measureMicros(rep, func() (int, int64) {
			return lcsRekursifMemo(seqA, seqB)
		})
	case 3:
		label = "Rekursif Murni (Tanpa Memoisasi)"
		rep := recommendedRepeats(n, true, scenario)
		lcsLen, ops, us = measureMicros(rep, func() (int, int64) {
			return lcsRekursifMurni(seqA, seqB)
		})
	}

	fmt.Printf("\n[Hasil Uji] %s | Skenario: %s | n = %d\n", label, scenario, n)
	fmt.Printf("Panjang LCS     : %d\n", lcsLen)
	fmt.Printf("Operasi Dasar   : %d perbandingan\n", ops)
	fmt.Printf("Running Time    : %.2f us (%.5f ms)\n", us, us/1000.0)
}

// Menu 3: Benchmark Multi Input Size + Tabel + Grafik + Export CSV (Req #4 & #5)
func menuMultiBenchmark(reader *bufio.Reader) {
	fmt.Println("\n=== BENCHMARK MULTI INPUT SIZE (TABEL & GRAFIK) ===")
	scenario := chooseScenario(reader)

	fmt.Println("\nPilih Skala Ukuran Input (n):")
	fmt.Println("1. Skala Kecil (Uji Lonjakan Eksponensial) : 4, 6, 8, 10, 12, 14, 15")
	fmt.Println("2. Skala Besar (Uji O(n*m) DP vs Memo)     : 10, 50, 100, 250, 500, 1000, 1500")
	fmt.Println("3. Input Manual (pisahkan dengan koma, misal: 5,10,15,50,100)")
	mode := readInt(reader, "Pilihan skala (1-3): ")

	var sizes []int
	switch mode {
	case 1:
		sizes = []int{4, 6, 8, 10, 12, 14, 15}
	case 2:
		sizes = []int{10, 50, 100, 250, 500, 1000, 1500}
	case 3:
		raw := readLine(reader, "Masukkan daftar n (pisahkan koma): ")
		parts := strings.Split(raw, ",")
		for _, p := range parts {
			v, err := strconv.Atoi(strings.TrimSpace(p))
			if err == nil && v > 0 && v <= 5000 {
				sizes = append(sizes, v)
			}
		}
		if len(sizes) == 0 {
			fmt.Println("Tidak ada ukuran input valid.")
			return
		}
	default:
		fmt.Println("Pilihan tidak valid.")
		return
	}

	fmt.Println("\nMenjalankan benchmark, harap tunggu...")
	rows := make([]BenchmarkRow, 0, len(sizes))

	for _, n := range sizes {
		seqA, seqB := generateSequences(n, scenario)

		repDP := recommendedRepeats(n, false, scenario)
		lcsLen, iterOps, iterUs := measureMicros(repDP, func() (int, int64) {
			l, o, _ := lcsIteratif(seqA, seqB)
			return l, o
		})

		_, memoOps, memoUs := measureMicros(repDP, func() (int, int64) {
			return lcsRekursifMemo(seqA, seqB)
		})

		row := BenchmarkRow{
			InputSize:     n,
			Scenario:      scenario,
			LCSLength:     lcsLen,
			IterOps:       iterOps,
			IterMicros:    iterUs,
			RekMemoOps:    memoOps,
			RekMemoMicros: memoUs,
		}

		if scenario == "best" || n <= maxPureRecursiveN {
			repPure := recommendedRepeats(n, true, scenario)
			_, murniOps, murniUs := measureMicros(repPure, func() (int, int64) {
				return lcsRekursifMurni(seqA, seqB)
			})
			row.RekMurniOps = murniOps
			row.RekMurniMicros = murniUs
		} else {
			row.RekMurniSkipped = true
		}

		rows = append(rows, row)
	}

	printBenchmarkTable(rows)
	printASCIICharts(rows)

	csvName := fmt.Sprintf("hasil_benchmark_lcs_%s.csv", scenario)
	if err := exportBenchmarkCSV(csvName, rows); err == nil {
		fmt.Printf("\n[OK] Data hasil benchmark otomatis disimpan ke '%s' (siap dibuka di Excel untuk grafik laporan).\n", csvName)
	}
}

// Menu 4: Muat Dataset CSV FIFA dari Kaggle
func menuLoadCSV(reader *bufio.Reader, current []Player) []Player {
	fmt.Println("\n=== MUAT DATASET CSV FIFA (KAGGLE) ===")
	fmt.Println("Unduh dataset dari: https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database")
	fmt.Println("Letakkan file CSV (misal: FIFA23_official_data.csv) di folder yang sama dengan tubes.go.")
	filename := readLine(reader, "Masukkan nama file CSV: ")
	limit := readInt(reader, "Jumlah pemain maksimal yang dimuat (misal 20): ")
	if limit <= 0 {
		limit = 20
	}

	loaded, err := loadPlayersFromCSV(filename, limit)
	if err != nil {
		fmt.Printf("[Gagal] %v. Tetap menggunakan %d data pemain bawaan.\n", err, len(current))
		return current
	}
	fmt.Printf("[Sukses] Berhasil memuat %d pemain dari '%s'!\n", len(loaded), filename)
	return loaded
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	players := defaultPlayers()

	for {
		fmt.Println("\n=================================================================")
		fmt.Println("   TUGAS BESAR ANALISIS KOMPLEKSITAS ALGORITMA (AKA) - TOPIK 76  ")
		fmt.Println("   Kemiripan Gaya Pemain FIFA Menggunakan Algoritma LCS          ")
		fmt.Println("=================================================================")
		fmt.Printf("Dataset aktif: %d pemain FIFA (Tier: S=85+, A=75-84, B=65-74, C=50-64, D=<50)\n", len(players))
		fmt.Println("-----------------------------------------------------------------")
		fmt.Println("1. Bandingkan Kemiripan Gaya 2 Pemain FIFA (Studi Kasus)")
		fmt.Println("2. Uji Satuan (Pilih Metode Iteratif/Rekursif & Input Size n)")
		fmt.Println("3. Benchmark Multi Input Size (Tabel + Grafik + Export CSV)")
		fmt.Println("4. Muat Dataset CSV FIFA Kaggle (Opsional)")
		fmt.Println("0. Keluar")
		fmt.Println("-----------------------------------------------------------------")

		pilihan := readInt(reader, "Pilih menu (0-4): ")
		switch pilihan {
		case 1:
			menuComparePlayers(reader, players)
		case 2:
			menuSingleTest(reader)
		case 3:
			menuMultiBenchmark(reader)
		case 4:
			players = menuLoadCSV(reader, players)
		case 0:
			fmt.Println("Program selesai. Semangat presentasi TUBES AKA!")
			return
		default:
			fmt.Println("Menu tidak valid. Silakan pilih 0-4.")
		}
	}
}
