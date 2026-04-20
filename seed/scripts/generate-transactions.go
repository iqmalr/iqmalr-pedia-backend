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

type Product struct {
	VendorSlug       string  `json:"vendor_slug"`
	CategorySlug     string  `json:"category_slug"`
	Name             string  `json:"name"`
	Slug             string  `json:"slug"`
	Price            float64 `json:"price"`
	Weight           float64 `json:"weight"`
	Description      string  `json:"description"`
	ShortDescription string  `json:"short_description"`
	Condition        string  `json:"condition"`
	SKU              string  `json:"sku"`
}

type Variant struct {
	ProductSlug     string                 `json:"product_slug"`
	Name            string                 `json:"name"`
	SKU             string                 `json:"sku"`
	Options         map[string]interface{} `json:"options"`
	PriceAdjustment float64                `json:"price_adjustment"`
	StockQuantity   int                    `json:"stock_quantity"`
}

type Transaction struct {
	CustomerEmail   string          `json:"customer_email"`
	Items           []TxnItem       `json:"items"`
	ShippingAddress ShippingAddress  `json:"shipping_address"`
	PaymentMethod   string          `json:"payment_method"`
	Notes           string          `json:"notes"`
}

type TxnItem struct {
	ProductSlug string  `json:"product_slug"`
	VariantName string  `json:"variant_name"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
}

type ShippingAddress struct {
	RecipientName string `json:"recipient_name"`
	Phone         string `json:"phone"`
	AddressLine1  string `json:"address_line1"`
	City          string `json:"city"`
	Province      string `json:"province"`
	PostalCode    string `json:"postal_code"`
}

// ProductWithVariants holds a product and its variants together
type ProductWithVariants struct {
	Product  Product
	Variants []Variant
}

var cities = []struct {
	City, Province, PostalCode string
}{
	{"Jakarta", "DKI Jakarta", "10220"},
	{"Bandung", "Jawa Barat", "40111"},
	{"Surabaya", "Jawa Timur", "60271"},
	{"Yogyakarta", "DI Yogyakarta", "55281"},
	{"Medan", "Sumatera Utara", "20111"},
	{"Semarang", "Jawa Tengah", "50131"},
	{"Makassar", "Sulawesi Selatan", "90111"},
	{"Denpasar", "Bali", "80113"},
	{"Malang", "Jawa Timur", "65119"},
	{"Palembang", "Sumatera Selatan", "30114"},
	{"Tangerang", "Banten", "15111"},
	{"Bekasi", "Jawa Barat", "17111"},
	{"Depok", "Jawa Barat", "16411"},
	{"Bogor", "Jawa Barat", "16111"},
	{"Solo", "Jawa Tengah", "57111"},
}

var streets = []string{
	"Jl. Sudirman", "Jl. Thamrin", "Jl. Gatot Subroto", "Jl. Ahmad Yani",
	"Jl. Diponegoro", "Jl. Imam Bonjol", "Jl. Merdeka", "Jl. Pemuda",
	"Jl. Pahlawan", "Jl. Kartini", "Jl. Veteran", "Jl. Cendrawasih",
	"Jl. Kenanga", "Jl. Melati", "Jl. Mawar", "Jl. Dahlia",
	"Jl. Anggrek", "Jl. Flamboyan", "Jl. Mangga", "Jl. Rambutan",
}

var paymentMethods = []string{"bank_transfer", "e_wallet", "credit_card", "cod"}

var notes = []string{
	"", "", "", "", "", "", // 60% kosong
	"Tolong packing bubble wrap ya",
	"Kirim pakai JNE REG",
	"Minta nota ya",
	"Jangan dikirm weekend",
	"Titip di satpam kalau tidak ada orang",
	"Tolong double packing",
	"Minta plastik tambahan",
	"Handle with care",
	"Kirim pagi ya",
	"Request warna sesuai foto",
}

func main() {
	fixturesDir := "seed/fixtures"
	if len(os.Args) > 1 {
		fixturesDir = os.Args[1]
	}

	productsDir := filepath.Join(fixturesDir, "products")
	variantsDir := filepath.Join(fixturesDir, "variants")
	outputDir := filepath.Join(fixturesDir, "transactions")
	os.MkdirAll(outputDir, 0755)

	// Find all product files
	prodFiles, _ := filepath.Glob(filepath.Join(productsDir, "products*.json"))
	sort.Strings(prodFiles)

	// Global customer usage tracker: customer → transaction count (max 3 across all batches)
	customerUsage := map[int]int{} // customerN → count
	totalCustomers := 2700

	fmt.Printf("Generating transactions for %d product files...\n", len(prodFiles))

	totalTxns := 0
	for _, prodFile := range prodFiles {
		// Extract batch number
		base := filepath.Base(prodFile)
		num := strings.TrimPrefix(strings.TrimSuffix(base, ".json"), "products")

		variantFile := filepath.Join(variantsDir, "variants"+num+".json")

		// Load products
		var products []Product
		loadJSON(prodFile, &products)

		// Load variants
		var variants []Variant
		if _, err := os.Stat(variantFile); err == nil {
			loadJSON(variantFile, &variants)
		}

		// Build variant map
		variantMap := map[string][]Variant{}
		for _, v := range variants {
			variantMap[v.ProductSlug] = append(variantMap[v.ProductSlug], v)
		}

		// Build product+variant list
		var items []ProductWithVariants
		for _, p := range products {
			items = append(items, ProductWithVariants{
				Product:  p,
				Variants: variantMap[p.Slug],
			})
		}

		// Generate transactions: each product appears 1-3 times
		var transactions []Transaction
		for _, pw := range items {
			numTxns := 1 + rand.Intn(3) // 1-3 transactions per product
			for t := 0; t < numTxns; t++ {
				// Pick a customer that hasn't exceeded 3 transactions
				customerNum := pickCustomer(customerUsage, totalCustomers)
				if customerNum == 0 {
					continue // all customers exhausted (unlikely with 2700)
				}

				// Build items: this product + optionally 1-2 more from same batch
				txnItems := []TxnItem{makeItem(pw)}

				// 30% chance to add a cross-product item
				if rand.Float64() < 0.3 && len(items) > 1 {
					other := items[rand.Intn(len(items))]
					if other.Product.Slug != pw.Product.Slug {
						txnItems = append(txnItems, makeItem(other))
					}
				}

				txn := Transaction{
					CustomerEmail:   fmt.Sprintf("customer%d@example.com", customerNum),
					Items:           txnItems,
					ShippingAddress:  randomAddress(customerNum),
					PaymentMethod:   paymentMethods[rand.Intn(len(paymentMethods))],
					Notes:           notes[rand.Intn(len(notes))],
				}
				transactions = append(transactions, txn)
				customerUsage[customerNum]++
			}
		}

		// Write output
		outputFile := filepath.Join(outputDir, "transactions"+num+".json")
		writeJSON(outputFile, transactions)
		fmt.Printf("  transactions%s.json: %d transactions from %d products\n", num, len(transactions), len(products))
		totalTxns += len(transactions)
	}

	fmt.Printf("\nDone! Total: %d transactions across %d batches\n", totalTxns, len(prodFiles))
	fmt.Printf("Unique customers used: %d/%d\n", len(customerUsage), totalCustomers)
}

func makeItem(pw ProductWithVariants) TxnItem {
	p := pw.Product
	variantName := ""
	price := p.Price

	if len(pw.Variants) > 0 {
		v := pw.Variants[rand.Intn(len(pw.Variants))]
		variantName = v.Name
		price += v.PriceAdjustment
	}

	qty := 1
	if rand.Float64() < 0.2 {
		qty = 2
	}

	return TxnItem{
		ProductSlug: p.Slug,
		VariantName: variantName,
		Quantity:    qty,
		Price:       price,
	}
}

func pickCustomer(usage map[int]int, total int) int {
	// Try random picks first (fast path)
	for attempt := 0; attempt < 50; attempt++ {
		n := 1 + rand.Intn(total)
		if usage[n] < 3 {
			return n
		}
	}
	// Fallback: linear scan
	for n := 1; n <= total; n++ {
		if usage[n] < 3 {
			return n
		}
	}
	return 0
}

func randomAddress(customerNum int) ShippingAddress {
	city := cities[rand.Intn(len(cities))]
	street := streets[rand.Intn(len(streets))]
	houseNum := 1 + rand.Intn(200)
	rt := 1 + rand.Intn(10)
	rw := 1 + rand.Intn(5)

	return ShippingAddress{
		RecipientName: fmt.Sprintf("Customer %d", customerNum),
		Phone:         fmt.Sprintf("08%d", 1000000000+rand.Intn(9000000000)),
		AddressLine1:  fmt.Sprintf("%s No. %d RT %02d/RW %02d", street, houseNum, rt, rw),
		City:          city.City,
		Province:      city.Province,
		PostalCode:    city.PostalCode,
	}
}

func loadJSON(path string, dest interface{}) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("  ⚠ Cannot read %s: %v\n", path, err)
		return
	}
	json.Unmarshal(data, dest)
}

func writeJSON(path string, data interface{}) {
	b, _ := json.MarshalIndent(data, "", "  ")
	os.WriteFile(path, b, 0644)
}
