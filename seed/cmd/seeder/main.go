package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	baseURL    string
	fixtureDir string
	startStep  int
	workers    int
	password   string
)

func init() {
	flag.StringVar(&baseURL, "base-url", "http://localhost:8000", "API gateway base URL")
	flag.StringVar(&fixtureDir, "fixtures", "", "Path to seed/fixtures directory")
	flag.IntVar(&startStep, "start", 1, "Start from step N")
	flag.IntVar(&workers, "workers", 10, "Number of concurrent workers")
	flag.StringVar(&password, "password", "password123", "Password for all seeded accounts")
}

func main() {
	flag.Parse()

	if fixtureDir == "" {
		for _, dir := range []string{"seed/fixtures", "../fixtures", "fixtures"} {
			if info, err := os.Stat(dir); err == nil && info.IsDir() {
				fixtureDir = dir
				break
			}
		}
		if fixtureDir == "" {
			log.Fatal("Cannot find fixtures directory. Use -fixtures flag.")
		}
	}

	client := NewAPIClient(baseURL)

	fmt.Println()
	fmt.Println("=========================================")
	fmt.Println("  IqmalrPedia Go Seeder")
	fmt.Println("=========================================")
	fmt.Printf("  Base URL:   %s\n", baseURL)
	fmt.Printf("  Fixtures:   %s\n", fixtureDir)
	fmt.Printf("  Workers:    %d\n", workers)
	fmt.Printf("  Start step: %d\n", startStep)
	fmt.Println()

	tokens := &sync.Map{}     // email → token
	vendorIDs := &sync.Map{}  // slug → vendor_id
	productIDs := &sync.Map{} // slug → product_id

	steps := []struct {
		num  int
		name string
		fn   func()
	}{
		{1, "Categories", func() { seedCategories(fixtureDir) }},
		{2, "Users", func() { seedUsers(client, fixtureDir, password, workers, tokens) }},
		{3, "Vendors", func() { seedVendors(client, fixtureDir, workers, tokens, vendorIDs) }},
		{4, "Products", func() { seedProducts(client, fixtureDir, workers, tokens, vendorIDs, productIDs) }},
		{5, "Variants", func() { seedVariants(client, fixtureDir, workers, tokens, vendorIDs, productIDs) }},
		{6, "Promotions", func() { seedPromotions(client, fixtureDir, tokens) }},
		{7, "Vendor Vouchers", func() { seedVendorVouchers(client, fixtureDir, workers, tokens, vendorIDs) }},
		{8, "Transactions", func() { seedTransactions(client, fixtureDir, tokens, productIDs) }},
		{9, "Reviews", func() { seedReviews(client, fixtureDir, workers, tokens, productIDs) }},
	}

	// If skipping step 2, we still need tokens — login all users
	if startStep > 2 {
		fmt.Println("━━━ Pre-flight: Login all users ━━━")
		var users []User
		loadJSON(filepath.Join(fixtureDir, "users.json"), &users)
		var loginCount int64
		runConcurrent(workers, users, func(u User) {
			body := map[string]string{"email": u.Email, "password": password}
			resp, err := client.Post("/api/v1/auth/login", "", body)
			if err != nil || resp == nil || !resp.Success {
				return
			}
			var data struct {
				Tokens struct {
					AccessToken string `json:"access_token"`
				} `json:"tokens"`
			}
			json.Unmarshal(resp.Data, &data)
			if data.Tokens.AccessToken != "" {
				tokens.Store(u.Email, data.Tokens.AccessToken)
				atomic.AddInt64(&loginCount, 1)
			}
		})
		fmt.Printf("  ✓ Logged in: %d/%d\n\n", loginCount, len(users))
	}

	// If skipping step 3, we still need vendor IDs — load from DB
	if startStep > 3 {
		fmt.Println("━━━ Pre-flight: Load vendor IDs ━━━")
		var vendors []Vendor
		loadJSON(filepath.Join(fixtureDir, "vendors.json"), &vendors)

		emailToUID := map[string]string{}
		rows, _ := queryRows("auth_db", "SELECT email, id FROM users WHERE email LIKE 'vendor.%@example.com';", "|")
		for _, r := range rows {
			if len(r) >= 2 { emailToUID[r[0]] = r[1] }
		}
		uidToVID := map[string]string{}
		rows2, _ := queryRows("vendor_db", "SELECT owner_id, id FROM vendor_stores WHERE status = 'active';", "|")
		for _, r := range rows2 {
			if len(r) >= 2 { uidToVID[r[0]] = r[1] }
		}
		mapped := 0
		for _, v := range vendors {
			uid := emailToUID[v.OwnerEmail]
			vid := uidToVID[uid]
			if vid != "" { vendorIDs.Store(v.Slug, vid); mapped++ }
		}
		fmt.Printf("  ✓ Loaded: %d vendor IDs\n\n", mapped)
	}

	// If skipping step 4, load product IDs from DB
	if startStep > 4 {
		fmt.Println("━━━ Pre-flight: Load product IDs ━━━")
		prodDir := filepath.Join(fixtureDir, "products")
		prodFiles, _ := filepath.Glob(filepath.Join(prodDir, "products*.json"))
		var allSlugs []string
		for _, f := range prodFiles {
			var prods []Product
			loadJSON(f, &prods)
			for _, p := range prods {
				allSlugs = append(allSlugs, p.Slug)
			}
		}
		rows, _ := queryRows("product_db", "SELECT slug, id FROM products WHERE deleted_at IS NULL;", "|")
		slugToID := map[string]string{}
		for _, r := range rows {
			if len(r) >= 2 {
				slugToID[r[0]] = r[1]
			}
		}
		mapped := 0
		for _, slug := range allSlugs {
			if id, ok := slugToID[slug]; ok {
				productIDs.Store(slug, id)
				mapped++
			}
		}
		fmt.Printf("  ✓ Loaded: %d product IDs\n\n", mapped)
	}

	totalStart := time.Now()
	for _, step := range steps {
		if step.num < startStep {
			continue
		}
		fmt.Printf("━━━ Step %d: %s ━━━\n", step.num, step.name)
		start := time.Now()
		step.fn()
		fmt.Printf("  ⏱  %s\n\n", time.Since(start).Round(time.Millisecond))
	}

	fmt.Println("=========================================")
	fmt.Printf("  Seed complete in %s\n", time.Since(totalStart).Round(time.Second))
	fmt.Println("=========================================")
}

// ---------------------------------------------------------------------------
// Step 1: Categories (direct SQL via docker exec)
// ---------------------------------------------------------------------------
func seedCategories(fixtures string) {
	out, _ := execSQL("product_db", "SELECT count(*) FROM categories;")
	count := strings.TrimSpace(out)
	if count != "" && count != "0" {
		n := 0
		fmt.Sscanf(count, "%d", &n)
		if n > 10 {
			fmt.Printf("  ✓ Categories already seeded (%d found)\n", n)
			return
		}
	}

	catDir := filepath.Join(fixtures, "categories")
	for level := 0; level <= 3; level++ {
		file := filepath.Join(catDir, fmt.Sprintf("categories-l%d.json", level))
		var cats []Category
		if err := loadJSON(file, &cats); err != nil {
			fmt.Printf("  ⚠ Skip L%d: %v\n", level, err)
			continue
		}

		for _, cat := range cats {
			name := strings.ReplaceAll(cat.Name, "'", "''")
			desc := strings.ReplaceAll(cat.Description, "'", "''")

			var sql string
			if level == 0 {
				sql = fmt.Sprintf(`INSERT INTO categories (name, slug, description, level, position, is_active, created_at, updated_at)
					VALUES ('%s', '%s', '%s', %d, %d, true, now(), now())
					ON CONFLICT (slug) DO NOTHING;`, name, cat.Slug, desc, level, cat.SortOrder)
			} else {
				sql = fmt.Sprintf(`INSERT INTO categories (name, slug, description, parent_id, level, position, is_active, created_at, updated_at)
					SELECT '%s', '%s', '%s', p.id, %d, %d, true, now(), now()
					FROM categories p WHERE p.slug = '%s'
					AND NOT EXISTS (SELECT 1 FROM categories WHERE slug = '%s');`,
					name, cat.Slug, desc, level, cat.SortOrder, cat.ParentSlug, cat.Slug)
			}
			execSQLSilent("product_db", sql)
		}
		fmt.Printf("  ✓ L%d: %d categories\n", level, len(cats))
	}

	out, _ = execSQL("product_db", "SELECT count(*) FROM categories;")
	fmt.Printf("  ✓ Total: %s categories\n", strings.TrimSpace(out))
}

// ---------------------------------------------------------------------------
// Step 2: Users (register + verify + set roles + login)
// ---------------------------------------------------------------------------
func seedUsers(client *APIClient, fixtures, pwd string, numWorkers int, tokens *sync.Map) {
	var users []User
	loadJSON(filepath.Join(fixtures, "users.json"), &users)
	fmt.Printf("  Registering %d users...\n", len(users))

	// Phase 1: Register (concurrent)
	var regCount int64
	runConcurrent(numWorkers, users, func(u User) {
		body := map[string]string{
			"email":            u.Email,
			"password":         pwd,
			"confirm_password": pwd,
			"full_name":        u.Name,
		}
		resp, err := client.Post("/api/v1/auth/register", "", body)
		if err == nil && resp != nil && (resp.Success || (resp.Error != nil && resp.Error.Code == "CONFLICT")) {
			atomic.AddInt64(&regCount, 1)
		}
	})
	fmt.Printf("  ✓ Registered: %d/%d\n", regCount, len(users))

	// Phase 2: Bulk verify + set roles via SQL
	execSQLSilent("auth_db", "UPDATE users SET is_verified = true WHERE is_verified = false;")
	execSQLSilent("auth_db", "UPDATE users SET role = 'admin' WHERE email = 'admin@iqmalrpedia.com';")
	execSQLSilent("auth_db", "UPDATE users SET role = 'vendor' WHERE email LIKE 'vendor.%@example.com';")
	fmt.Println("  ✓ Verified all + set roles")

	// Phase 3: Login (concurrent)
	var loginCount int64
	runConcurrent(numWorkers, users, func(u User) {
		body := map[string]string{
			"email":    u.Email,
			"password": pwd,
		}
		resp, err := client.Post("/api/v1/auth/login", "", body)
		if err != nil || resp == nil || !resp.Success {
			return
		}
		var data struct {
			Tokens struct {
				AccessToken string `json:"access_token"`
			} `json:"tokens"`
		}
		json.Unmarshal(resp.Data, &data)
		if data.Tokens.AccessToken != "" {
			tokens.Store(u.Email, data.Tokens.AccessToken)
			atomic.AddInt64(&loginCount, 1)
		}
	})
	fmt.Printf("  ✓ Logged in: %d/%d\n", loginCount, len(users))
}

// ---------------------------------------------------------------------------
// Step 3: Vendors (create + approve + map IDs)
// ---------------------------------------------------------------------------
func seedVendors(client *APIClient, fixtures string, numWorkers int, tokens, vendorIDs *sync.Map) {
	var vendors []Vendor
	loadJSON(filepath.Join(fixtures, "vendors.json"), &vendors)
	fmt.Printf("  Creating %d vendors...\n", len(vendors))

	// Phase 1: Create vendors (concurrent)
	var createCount int64
	runConcurrent(numWorkers, vendors, func(v Vendor) {
		tokenVal, ok := tokens.Load(v.OwnerEmail)
		if !ok {
			return
		}
		body := map[string]string{
			"name":          v.StoreName,
			"contact_email": v.OwnerEmail,
			"description":   v.Description,
			"city":          v.City,
		}
		resp, _ := client.Post("/api/v1/vendors", tokenVal.(string), body)
		if resp != nil && (resp.Success || (resp.Error != nil && resp.Error.Code == "ALREADY_VENDOR")) {
			atomic.AddInt64(&createCount, 1)
		}
	})
	fmt.Printf("  ✓ Created/existing: %d/%d\n", createCount, len(vendors))

	// Phase 2: Approve all pending vendors
	execSQLSilent("vendor_db", "UPDATE vendor_stores SET status = 'active', verification_status = 'approved' WHERE verification_status = 'pending';")
	fmt.Println("  ✓ Approved all vendors")

	// Phase 3: Map slug → vendor_id via DB
	emailToUID := map[string]string{}
	rows, _ := queryRows("auth_db", "SELECT email, id FROM users WHERE email LIKE 'vendor.%@example.com';", "|")
	for _, r := range rows {
		if len(r) >= 2 {
			emailToUID[r[0]] = r[1]
		}
	}

	uidToVID := map[string]string{}
	rows2, _ := queryRows("vendor_db", "SELECT owner_id, id FROM vendor_stores WHERE status = 'active';", "|")
	for _, r := range rows2 {
		if len(r) >= 2 {
			uidToVID[r[0]] = r[1]
		}
	}

	mapped := 0
	for _, v := range vendors {
		uid := emailToUID[v.OwnerEmail]
		vid := uidToVID[uid]
		if vid != "" {
			vendorIDs.Store(v.Slug, vid)
			mapped++
		}
	}
	fmt.Printf("  ✓ Mapped: %d vendor IDs\n", mapped)
}

// ---------------------------------------------------------------------------
// Step 4: Products (create + publish)
// ---------------------------------------------------------------------------
func seedProducts(client *APIClient, fixtures string, numWorkers int, tokens, vendorIDs, productIDs *sync.Map) {
	// Load category IDs from DB
	categoryIDs := map[string]string{}
	rows, _ := queryRows("product_db", "SELECT slug, id FROM categories;", "|")
	for _, r := range rows {
		if len(r) >= 2 {
			categoryIDs[r[0]] = r[1]
		}
	}
	fmt.Printf("  Loaded %d category IDs\n", len(categoryIDs))

	// Load all product files
	prodDir := filepath.Join(fixtures, "products")
	files, _ := filepath.Glob(filepath.Join(prodDir, "products*.json"))
	sort.Strings(files)

	var allProducts []Product
	for _, f := range files {
		var prods []Product
		if err := loadJSON(f, &prods); err != nil {
			continue
		}
		allProducts = append(allProducts, prods...)
	}
	fmt.Printf("  Creating %d products from %d files...\n", len(allProducts), len(files))

	// Debug: count how many products have matching tokens and vendor IDs
	var noToken, noVendor int64
	var created, published int64
	runConcurrent(numWorkers, allProducts, func(p Product) {
		email := "vendor." + p.VendorSlug + "@example.com"
		tokenVal, ok := tokens.Load(email)
		if !ok {
			atomic.AddInt64(&noToken, 1)
			return
		}
		vidVal, ok := vendorIDs.Load(p.VendorSlug)
		if !ok {
			atomic.AddInt64(&noVendor, 1)
			return
		}
		token := tokenVal.(string)
		vendorID := vidVal.(string)

		body := map[string]any{
			"name":              p.Name,
			"slug":              p.Slug,
			"description":       p.Description,
			"short_description": p.ShortDescription,
			"price":             p.Price,
			"weight":            p.Weight,
			"condition":         p.Condition,
			"sku":               p.SKU,
			"vendor_id":         vendorID,
		}
		if catID := categoryIDs[p.CategorySlug]; catID != "" {
			body["category_id"] = catID
		}

		resp, err := client.Post("/api/v1/products", token, body)
		if err != nil || resp == nil {
			return
		}

		var data struct {
			ID string `json:"id"`
		}
		if resp.Success {
			json.Unmarshal(resp.Data, &data)
		}

		// If slug conflict, get existing product ID
		if data.ID == "" && resp.Error != nil && resp.Error.Code == "SLUG_CONFLICT" {
			getResp, _ := client.Get("/api/v1/products/slug/"+p.Slug, token)
			if getResp != nil && getResp.Success {
				json.Unmarshal(getResp.Data, &data)
			}
		}
		if data.ID == "" {
			return
		}

		productIDs.Store(p.Slug, data.ID)
		atomic.AddInt64(&created, 1)

		// Publish
		pubResp, _ := client.Put("/api/v1/products/"+data.ID+"/publish", token, map[string]any{})
		if pubResp != nil && pubResp.Success {
			atomic.AddInt64(&published, 1)
		}
	})

	if noToken > 0 || noVendor > 0 {
		fmt.Printf("  ⚠ Skipped: %d no token, %d no vendor ID\n", noToken, noVendor)
	}
	fmt.Printf("  ✓ Products: %d created, %d published (of %d)\n", created, published, len(allProducts))
}

// ---------------------------------------------------------------------------
// Step 5: Variants
// ---------------------------------------------------------------------------
func seedVariants(client *APIClient, fixtures string, numWorkers int, tokens, vendorIDs, productIDs *sync.Map) {
	// Build product_slug → vendor_slug map
	prodDir := filepath.Join(fixtures, "products")
	prodFiles, _ := filepath.Glob(filepath.Join(prodDir, "products*.json"))
	slugToVendor := map[string]string{}
	for _, f := range prodFiles {
		var prods []Product
		loadJSON(f, &prods)
		for _, p := range prods {
			slugToVendor[p.Slug] = p.VendorSlug
		}
	}

	// Load all variant files
	varDir := filepath.Join(fixtures, "variants")
	files, _ := filepath.Glob(filepath.Join(varDir, "variants*.json"))
	sort.Strings(files)

	var allVariants []Variant
	for _, f := range files {
		var vars []Variant
		if err := loadJSON(f, &vars); err != nil {
			continue
		}
		allVariants = append(allVariants, vars...)
	}
	fmt.Printf("  Creating %d variants from %d files...\n", len(allVariants), len(files))

	var created int64
	runConcurrent(numWorkers, allVariants, func(v Variant) {
		pidVal, ok := productIDs.Load(v.ProductSlug)
		if !ok {
			return
		}
		vendorSlug := slugToVendor[v.ProductSlug]
		email := "vendor." + vendorSlug + "@example.com"
		tokenVal, ok := tokens.Load(email)
		if !ok {
			return
		}

		body := map[string]any{
			"name":             v.Name,
			"sku":              v.SKU,
			"options":          v.Options,
			"price_adjustment": v.PriceAdjustment,
			"stock_quantity":   v.StockQuantity,
		}

		resp, _ := client.Post("/api/v1/products/"+pidVal.(string)+"/variants", tokenVal.(string), body)
		if resp != nil && (resp.Success || (resp.Error != nil && resp.Error.Code == "SKU_CONFLICT")) {
			atomic.AddInt64(&created, 1)
		}
	})

	fmt.Printf("  ✓ Variants: %d created (of %d)\n", created, len(allVariants))
	fmt.Println("  Waiting 5s for search index...")
	time.Sleep(5 * time.Second)
}

// ---------------------------------------------------------------------------
// Step 6: Reviews (from reviews/ directory)
// ---------------------------------------------------------------------------
func seedReviews(client *APIClient, fixtures string, numWorkers int, tokens, productIDs *sync.Map) {
	reviewDir := filepath.Join(fixtures, "reviews")
	files, _ := filepath.Glob(filepath.Join(reviewDir, "reviews*.json"))
	if len(files) == 0 {
		// Fallback to single file
		files = []string{filepath.Join(fixtures, "reviews.json")}
	}
	sort.Strings(files)

	var allReviews []Review
	for _, f := range files {
		var reviews []Review
		if err := loadJSON(f, &reviews); err != nil {
			continue
		}
		allReviews = append(allReviews, reviews...)
	}
	fmt.Printf("  Loading %d reviews from %d files...\n", len(allReviews), len(files))

	var created int64
	runConcurrent(numWorkers, allReviews, func(r Review) {
		pidVal, ok := productIDs.Load(r.ProductSlug)
		if !ok {
			return
		}
		tokenVal, ok := tokens.Load(r.ReviewerEmail)
		if !ok {
			return
		}
		body := map[string]any{
			"rating":  r.Rating,
			"title":   r.Title,
			"comment": r.Comment,
		}
		resp, _ := client.Post("/api/v1/products/"+pidVal.(string)+"/reviews", tokenVal.(string), body)
		if resp != nil && resp.Success {
			atomic.AddInt64(&created, 1)
		}
	})
	fmt.Printf("  ✓ Reviews: %d/%d\n", created, len(allReviews))
}

// ---------------------------------------------------------------------------
// Step 7: Promotions
// ---------------------------------------------------------------------------
func seedPromotions(client *APIClient, fixtures string, tokens *sync.Map) {
	var promos PromotionsFixture
	if err := loadJSON(filepath.Join(fixtures, "promotions.json"), &promos); err != nil {
		fmt.Printf("  ⚠ Skip promotions: %v\n", err)
		return
	}

	tokenVal, ok := tokens.Load("admin@iqmalrpedia.com")
	if !ok {
		fmt.Println("  ⚠ No admin token, skipping")
		return
	}
	adminToken := tokenVal.(string)

	couponCount := 0
	for _, c := range promos.Coupons {
		body := map[string]any{
			"code":         c.Code,
			"name":         c.Name,
			"description":  c.Description,
			"type":         c.Type,
			"value":        c.Value,
			"minPurchase":  c.MinPurchase,
			"usageLimit":   c.UsageLimit,
			"usagePerUser": c.UsagePerUser,
			"startDate":    c.StartDate,
			"endDate":      c.EndDate,
			"isActive":     true,
			"applicableTo": map[string]string{"type": "ALL"},
		}
		if c.MaxDiscount > 0 {
			body["maxDiscount"] = c.MaxDiscount
		}
		resp, _ := client.Post("/api/v1/promotions", adminToken, body)
		if resp != nil && resp.Success {
			couponCount++
		}
	}

	bannerCount := 0
	for _, b := range promos.Banners {
		body := map[string]any{
			"title":     b.Title,
			"imageUrl":  b.ImageURL,
			"linkUrl":   b.LinkURL,
			"position":  b.Position,
			"isActive":  true,
			"startDate": b.StartDate,
			"endDate":   b.EndDate,
		}
		resp, _ := client.Post("/api/v1/banners", adminToken, body)
		if resp != nil && resp.Success {
			bannerCount++
		}
	}

	fmt.Printf("  ✓ Coupons: %d, Banners: %d\n", couponCount, bannerCount)
}

// ---------------------------------------------------------------------------
// Step 8: Vendor Vouchers
// ---------------------------------------------------------------------------
func seedVendorVouchers(client *APIClient, fixtures string, numWorkers int, tokens, vendorIDs *sync.Map) {
	var vouchers []VendorVoucher
	if err := loadJSON(filepath.Join(fixtures, "vendor-promotions.json"), &vouchers); err != nil {
		fmt.Printf("  ⚠ Skip vendor vouchers: %v\n", err)
		return
	}
	fmt.Printf("  Creating %d vendor vouchers...\n", len(vouchers))

	var created int64
	runConcurrent(numWorkers, vouchers, func(v VendorVoucher) {
		vidVal, ok := vendorIDs.Load(v.VendorSlug)
		if !ok {
			return
		}
		email := "vendor." + v.VendorSlug + "@example.com"
		tokenVal, ok := tokens.Load(email)
		if !ok {
			return
		}
		vendorID := vidVal.(string)
		token := tokenVal.(string)

		body := map[string]any{
			"code":          v.Code,
			"name":          v.Name,
			"description":   v.Description,
			"type":          v.Type,
			"value":         v.Value,
			"minOrderValue": v.MinOrderValue,
			"applicableTo":  v.ApplicableTo,
			"productIds":    v.ProductSlugs,
			"usageLimit":    v.UsageLimit,
			"usagePerUser":  v.UsagePerUser,
			"startDate":     v.StartDate,
			"endDate":       v.EndDate,
			"isPublic":      v.IsPublic,
		}
		if v.MaxDiscount != nil {
			body["maxDiscount"] = *v.MaxDiscount
		}

		resp, _ := client.Post("/api/v1/vendors/"+vendorID+"/vouchers", token, body)
		if resp != nil && resp.Success {
			atomic.AddInt64(&created, 1)
		}
	})

	fmt.Printf("  ✓ Vendor vouchers: %d/%d\n", created, len(vouchers))
}

// ---------------------------------------------------------------------------
// Step 8: Transactions (from transactions/ directory)
// ---------------------------------------------------------------------------
func seedTransactions(client *APIClient, fixtures string, tokens, productIDs *sync.Map) {
	txnDir := filepath.Join(fixtures, "transactions")
	files, _ := filepath.Glob(filepath.Join(txnDir, "transactions*.json"))
	if len(files) == 0 {
		// Fallback to single file
		files = []string{filepath.Join(fixtures, "transactions.json")}
	}
	sort.Strings(files)

	var allTxns []Transaction
	for _, f := range files {
		var txns []Transaction
		if err := loadJSON(f, &txns); err != nil {
			continue
		}
		allTxns = append(allTxns, txns...)
	}
	fmt.Printf("  Loading %d transactions from %d files...\n", len(allTxns), len(files))

	// Transactions are sequential per customer (cart → checkout)
	// but different customers can run in parallel
	// Group by customer first
	type customerTxns struct {
		email string
		txns  []Transaction
	}
	byCustomer := map[string][]Transaction{}
	for _, txn := range allTxns {
		byCustomer[txn.CustomerEmail] = append(byCustomer[txn.CustomerEmail], txn)
	}
	var groups []customerTxns
	for email, txns := range byCustomer {
		groups = append(groups, customerTxns{email: email, txns: txns})
	}

	var created int64
	var skipped int64
	runConcurrent(5, groups, func(g customerTxns) {
		tokenVal, ok := tokens.Load(g.email)
		if !ok {
			return
		}
		token := tokenVal.(string)

		for _, txn := range g.txns {
			// 1. Add items to cart
			cartOK := true
			for _, item := range txn.Items {
				pidVal, ok := productIDs.Load(item.ProductSlug)
				if !ok {
					cartOK = false
					break
				}
				cartBody := map[string]any{
					"product_id": pidVal.(string),
					"quantity":   item.Quantity,
				}
				resp, _ := client.Post("/api/v1/cart/items", token, cartBody)
				if resp == nil || !resp.Success {
					cartOK = false
					break
				}
			}
			if !cartOK {
				atomic.AddInt64(&skipped, 1)
				continue
			}

			// 2. Create checkout
			checkoutResp, _ := client.Post("/api/v1/checkout", token, map[string]any{})
			if checkoutResp == nil || !checkoutResp.Success {
				atomic.AddInt64(&skipped, 1)
				continue
			}

			atomic.AddInt64(&created, 1)
		}
	})

	if skipped > 0 {
		fmt.Printf("  ⚠ Skipped: %d transactions\n", skipped)
	}
	fmt.Printf("  ✓ Transactions: %d/%d orders created\n", created, len(allTxns))
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func loadJSON(path string, dest any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

func runConcurrent[T any](maxWorkers int, items []T, fn func(T)) {
	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup
	for _, item := range items {
		wg.Add(1)
		sem <- struct{}{}
		go func(it T) {
			defer wg.Done()
			defer func() { <-sem }()
			fn(it)
		}(item)
	}
	wg.Wait()
}
