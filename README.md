# Analisis Kompleksitas Algoritma LCS — FIFA 17 Dataset

Tugas Besar mata kuliah Analisis Kompleksitas Algoritma (AKA) — Topik 80 .
Aplikasi web ini membandingkan performa (*running time* dan jumlah operasi dasar) antara algoritma Longest Common Subsequence (LCS) Iteratif dan LCS Rekursif dalam mencocokkan kemiripan gaya permainan pemain sepak bola pada dataset FIFA 17 (17.560 baris data).

🌐 Live Demo (GitHub Pages):[https://falihhhh.github.io/TUBES-AKA/](https://falihhhh.github.io/TUBES-AKA/)

---

## Anggota Kelompok
| Nama | NIM |
| Muhammad Falih Rizki Prasetyo | 103012500087 |
| Reihan Arza Putra | 103012500130 |

---

## Fitur Utama
* Benchmark Multi-Input Size ($n$): Mengukur pertumbuhan waktu eksekusi (`ms` & `µs`) serta jumlah operasi dasar terhadap variasi jumlah baris dataset hingga skala penuh (`17.560` baris).
* Visualisasi Grafik Interaktif: Menampilkan kurva perbandingan LCS Iteratif vs Rekursif menggunakan Chart.js (mendukung mode *Waktu* dan *Operasi Dasar*, serta ekspor **PNG** dan **CSV**).
* Top 10 Pemain Paling Mirip: Mencari 10 pemain dengan pola atribut paling mirip terhadap pemain acuan menggunakan skor LCS.
* Inspeksi 2 Pemain (Head-to-Head):Menampilkan perbandingan detail 15 atribut performa, konversi tier (`S`, `A`, `B`, `C`, `D`), dan pola *subsequence* yang cocok secara langsung.

---

## Algoritma yang Diimplementasikan
1. LCS Iteratif (Bottom-Up Dynamic Programming) — Kompleksitas waktu O(n.m^2) untuk n baris pemain dan m atribut.
2. LCS Rekursif (Top-Down dengan Memoisasi) — Kompleksitas waktu O(n.m^2) dengan overhead pemanggilan fungsi rekursif.
3. Insertion Sort — Mengurutkan daftar variasi input size n secara manual.
4. Selection Sort — Mengurutkan dan mengambil 10 pemain dengan skor kemiripan LCS tertinggi secara manual.

---

## Struktur Proyek
```text
TUBES-AKA/
├── FIFA17_official_data.csv   # Dataset 17.560 pemain FIFA 17
├── index.html                 # Versi standalone (JavaScript) untuk GitHub Pages
├── style.css                  # Stylesheet utama
├── tubes.go                   # Backend server & implementasi algoritma dalam Go
├── public/                    # Frontend khusus untuk server lokal Go (localhost)
│   ├── index.html
│   └── style.css
└── README.md
