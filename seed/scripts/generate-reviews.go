package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type ReviewProduct struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type ReviewTxn struct {
	CustomerEmail string          `json:"customer_email"`
	Items         []ReviewTxnItem `json:"items"`
}

type ReviewTxnItem struct {
	ProductSlug string `json:"product_slug"`
}

type Review struct {
	ProductSlug   string `json:"product_slug"`
	ReviewerEmail string `json:"reviewer_email"`
	Rating        int    `json:"rating"`
	Title         string `json:"title"`
	Comment       string `json:"comment"`
}

// Review templates per rating range
var titles5 = []string{
	"Mantap banget!", "Worth it!", "Sangat recommended!", "Puas banget!",
	"Kualitas top!", "Sesuai ekspektasi!", "Luar biasa!", "Best seller!",
	"Bagus banget sih ini", "Ga nyesel beli", "100% recommended",
	"Juara!", "Premium quality", "Super love!", "Terbaik di kelasnya",
	"Bintang 5!", "No complaint", "Perfect!", "Sangat memuaskan",
}

var comments5 = []string{
	"Barang sesuai deskripsi, kualitas mantap! Packing juga rapi dan aman.",
	"Pengiriman cepat, packing aman. Recommended seller. Pasti repeat order.",
	"Sudah beli 2x, selalu puas. Worth every rupiah yang dikeluarkan.",
	"Kualitas premium, harga bersahabat. Ga nyesel beli di sini.",
	"Bagus banget barangnya, sesuai foto. Seller fast response juga.",
	"Produk original, kualitas terjamin. Recommended banget deh.",
	"Suka banget sama produknya! Bahan bagus, finishing rapi.",
	"Cepat sampai, barang sesuai. Seller terpercaya, langganan!",
	"Top markotop! Barang bagus, harga oke, pengiriman cepat.",
	"Sangat puas dengan kualitasnya. Sudah rekomendasikan ke teman-teman.",
	"Barang sampai dengan selamat, kualitas sesuai harga. Terima kasih!",
	"Produk bagus, packing double bubble wrap, sampai aman tanpa cacat.",
	"Mantap jiwa! Ini sih wajib beli. Kualitas ga boong.",
	"Senang banget belanja di sini, barang selalu berkualitas.",
	"Udah beli berkali-kali, ga pernah mengecewakan. The best!",
}

var titles4 = []string{
	"Bagus, puas", "Recommended", "Cukup memuaskan", "Overall bagus",
	"Sesuai harga", "Oke lah", "Lumayan bagus", "Good quality",
	"Worth the price", "Tidak mengecewakan", "Bagus tapi...",
	"Hampir sempurna", "So far so good", "Cukup oke",
}

var comments4 = []string{
	"Secara keseluruhan bagus, cuma packaging bisa lebih rapi sedikit.",
	"Produknya oke, tapi pengiriman agak lama. Barang sih bagus.",
	"Kualitas bagus untuk harga segini. Minor aja, warna sedikit beda dari foto.",
	"Barang bagus, cuma agak lama prosesnya. Tapi worth it kok.",
	"Suka sama produknya, bahan oke. Cuma size agak berbeda dari ekspektasi.",
	"Overall puas, barang sesuai. Cuma wish packing-nya lebih aman.",
	"Kualitas oke, pengiriman standar. Tidak ada masalah berarti.",
	"Bagus sih barangnya, tapi response seller agak lambat. Produk recommended.",
	"Produk sesuai deskripsi, harga masuk akal. Bisa lebih baik di packing.",
	"Lumayan puas, kualitas sesuai harga. Semoga next bisa lebih cepat kirimnya.",
}

var titles3 = []string{
	"Biasa aja", "Standar", "Lumayan", "So-so", "Cukuplah",
	"Tidak spesial", "Meh", "Okay lah", "B aja",
}

var comments3 = []string{
	"Lumayan sih untuk harga segini. Tidak ada yang spesial.",
	"Biasa aja, tidak sesuai ekspektasi tapi juga tidak jelek.",
	"Standar lah, sesuai harga. Ga lebih ga kurang.",
	"Produknya okay, tapi ekspektasi saya lebih tinggi dari ini.",
	"Bisa lebih baik sih. Tapi untuk harganya ya wajar.",
	"Tidak mengecewakan tapi juga tidak wah. Biasa aja.",
	"Kualitas rata-rata, nothing special. Mungkin coba yang lain next time.",
}

var titles2 = []string{
	"Kurang puas", "Di bawah ekspektasi", "Agak kecewa", "Kurang oke",
	"Tidak sesuai", "Mengecewakan",
}

var comments2 = []string{
	"Tidak sesuai ekspektasi, warna beda dari foto. Agak kecewa.",
	"Kualitas kurang untuk harga segini. Harusnya bisa lebih baik.",
	"Barang sih sampai, tapi kondisinya kurang memuaskan.",
	"Kurang puas, bahan tidak sebagus yang diiklankan.",
	"Agak kecewa, produk tidak sesuai deskripsi. Semoga diperbaiki.",
}

var titles1 = []string{
	"Kecewa berat", "Tidak recommended", "Sangat mengecewakan", "Jelek",
}

var comments1 = []string{
	"Barang datang penyok, sangat kecewa. Packing asal-asalan.",
	"Produk tidak sesuai sama sekali. Minta refund tapi ribet.",
	"Kualitas sangat buruk, tidak layak dijual dengan harga segini.",
	"Sangat mengecewakan, barang rusak dan seller slow response.",
}

func main() {
	fixturesDir := "seed/fixtures"
	if len(os.Args) > 1 {
		fixturesDir = os.Args[1]
	}

	productsDir := filepath.Join(fixturesDir, "products")
	txnDir := filepath.Join(fixturesDir, "transactions")
	outputDir := filepath.Join(fixturesDir, "reviews")
	os.MkdirAll(outputDir, 0755)

	prodFiles, _ := filepath.Glob(filepath.Join(productsDir, "products*.json"))
	sort.Strings(prodFiles)

	// Track reviewer per product (1 customer = 1 review per product)
	reviewed := map[string]map[string]bool{} // product_slug → customer_email → true

	fmt.Printf("Generating reviews for %d batches...\n", len(prodFiles))

	totalReviews := 0
	for _, prodFile := range prodFiles {
		base := filepath.Base(prodFile)
		num := strings.TrimPrefix(strings.TrimSuffix(base, ".json"), "products")

		txnFile := filepath.Join(txnDir, "transactions"+num+".json")

		// Load products
		var products []ReviewProduct
		loadReviewJSON(prodFile, &products)

		// Load transactions to get customer→product mapping
		var txns []ReviewTxn
		if _, err := os.Stat(txnFile); err == nil {
			loadReviewJSON(txnFile, &txns)
		}

		// Build product→customers who bought it
		productBuyers := map[string][]string{}
		for _, t := range txns {
			for _, item := range t.Items {
				productBuyers[item.ProductSlug] = append(productBuyers[item.ProductSlug], t.CustomerEmail)
			}
		}

		// Generate reviews
		var reviews []Review
		for _, p := range products {
			buyers := productBuyers[p.Slug]
			if len(buyers) == 0 {
				// No buyers from transactions, pick random customers
				numReviews := 1 + rand.Intn(2) // 1-2
				for i := 0; i < numReviews; i++ {
					email := fmt.Sprintf("customer%d@example.com", 1+rand.Intn(2700))
					if reviewed[p.Slug] != nil && reviewed[p.Slug][email] {
						continue
					}
					reviews = append(reviews, makeReview(p.Slug, email))
					if reviewed[p.Slug] == nil {
						reviewed[p.Slug] = map[string]bool{}
					}
					reviewed[p.Slug][email] = true
				}
				continue
			}

			// Pick 1-3 buyers to review (deduplicated)
			numReviews := 1 + rand.Intn(3)
			if numReviews > len(buyers) {
				numReviews = len(buyers)
			}

			// Shuffle buyers
			rand.Shuffle(len(buyers), func(i, j int) { buyers[i], buyers[j] = buyers[j], buyers[i] })

			for i := 0; i < numReviews; i++ {
				email := buyers[i]
				if reviewed[p.Slug] != nil && reviewed[p.Slug][email] {
					continue
				}
				reviews = append(reviews, makeReview(p.Slug, email))
				if reviewed[p.Slug] == nil {
					reviewed[p.Slug] = map[string]bool{}
				}
				reviewed[p.Slug][email] = true
			}
		}

		outputFile := filepath.Join(outputDir, "reviews"+num+".json")
		writeReviewJSON(outputFile, reviews)
		fmt.Printf("  reviews%s.json: %d reviews from %d products\n", num, len(reviews), len(products))
		totalReviews += len(reviews)
	}

	fmt.Printf("\nDone! Total: %d reviews across %d batches\n", totalReviews, len(prodFiles))
}

func makeReview(productSlug, email string) Review {
	// Rating distribution: 50% 5-star, 25% 4-star, 15% 3-star, 7% 2-star, 3% 1-star
	r := rand.Float64()
	var rating int
	var title, comment string

	switch {
	case r < 0.50:
		rating = 5
		title = titles5[rand.Intn(len(titles5))]
		comment = comments5[rand.Intn(len(comments5))]
	case r < 0.75:
		rating = 4
		title = titles4[rand.Intn(len(titles4))]
		comment = comments4[rand.Intn(len(comments4))]
	case r < 0.90:
		rating = 3
		title = titles3[rand.Intn(len(titles3))]
		comment = comments3[rand.Intn(len(comments3))]
	case r < 0.97:
		rating = 2
		title = titles2[rand.Intn(len(titles2))]
		comment = comments2[rand.Intn(len(comments2))]
	default:
		rating = 1
		title = titles1[rand.Intn(len(titles1))]
		comment = comments1[rand.Intn(len(comments1))]
	}

	return Review{
		ProductSlug:   productSlug,
		ReviewerEmail: email,
		Rating:        rating,
		Title:         title,
		Comment:       comment,
	}
}

func loadReviewJSON(path string, dest interface{}) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	json.Unmarshal(data, dest)
}

func writeReviewJSON(path string, data interface{}) {
	b, _ := json.MarshalIndent(data, "", "  ")
	os.WriteFile(path, b, 0644)
}
