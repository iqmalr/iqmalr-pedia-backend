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

	tokens := &sync.Map{}
	vendorIDs := &sync.Map{}
	productIDs := &sync.Map{}

	type step struct {
		num  int
		name string
		fn   func() *StepResult
	}

	steps := []step{
		{1, "Categories", func() *StepResult { return seedCategories(fixtureDir) }},
		{2, "Users", func() *StepResult { return seedUsers(client, fixtureDir, password, workers, tokens) }},
		{3, "Vendors", func() *StepResult { return seedVendors(client, fixtureDir, workers, tokens, vendorIDs) }},
		{4, "Products", func() *StepResult { return seedProducts(client, fixtureDir, workers, tokens, vendorIDs, productIDs) }},
		{5, "Variants", func() *StepResult { return seedVariants(client, fixtureDir, workers, tokens, vendorIDs, productIDs) }},
		{6, "Promotions", func() *StepResult { return seedPromotions(client, fixtureDir, tokens) }},
		{7, "Vendor Vouchers", func() *StepResult { return seedVendorVouchers(client, fixtureDir, workers, tokens, vendorIDs, productIDs) }},
		{8, "Transactions", func() *StepResult { return seedTransactions(client, fixtureDir, tokens, productIDs, vendorIDs) }},
		{9, "Reviews", func() *StepResult { return seedReviews(client, fixtureDir, workers, tokens, productIDs) }},
	}

	// Pre-flight: reload tokens/vendorIDs/productIDs if skipping early steps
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
				Tokens struct{ AccessToken string `json:"access_token"` } `json:"tokens"`
			}
			json.Unmarshal(resp.Data, &data)
			if data.Tokens.AccessToken != "" {
				tokens.Store(u.Email, data.Tokens.AccessToken)
				atomic.AddInt64(&loginCount, 1)
			}
		})
		fmt.Printf("  ✓ Logged in: %d/%d\n\n", loginCount, len(users))
	}

	if startStep > 3 {
		fmt.Println("━━━ Pre-flight: Load vendor IDs ━━━")
		var vendors []Vendor
		loadJSON(filepath.Join(fixtureDir, "vendors.json"), &vendors)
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
		fmt.Printf("  ✓ Loaded: %d vendor IDs\n\n", mapped)
	}

	if startStep > 4 {
		fmt.Println("━━━ Pre-flight: Load product IDs ━━━")
		rows, _ := queryRows("product_db", "SELECT slug, id FROM products WHERE deleted_at IS NULL;", "|")
		mapped := 0
		for _, r := range rows {
			if len(r) >= 2 {
				productIDs.Store(r[0], r[1])
				mapped++
			}
		}
		fmt.Printf("  ✓ Loaded: %d product IDs\n\n", mapped)
	}

	// Run steps and collect results
	report := &SeedReport{
		Timestamp: time.Now().UTC(),
		BaseURL:   baseURL,
	}

	totalStart := time.Now()
	for _, s := range steps {
		if s.num < startStep {
			continue
		}
		fmt.Printf("━━━ Step %d: %s ━━━\n", s.num, s.name)
		start := time.Now()
		result := s.fn()
		result.Step = s.num
		result.Name = s.name
		result.Finish(time.Since(start))
		report.Steps = append(report.Steps, *result)
		fmt.Printf("  ⏱  %s\n\n", formatDuration(result.Duration))
	}

	report.Duration = time.Since(totalStart)

	// Output report
	reportsDir := filepath.Join(fixtureDir, "..", "reports")
	PrintReport(report, reportsDir)
}

// ---------------------------------------------------------------------------
// Step 1: Categories
// ---------------------------------------------------------------------------
func seedCategories(fixtures string) *StepResult {
	r := &StepResult{}

	out, _ := execSQL("product_db", "SELECT count(*) FROM categories;")
	count := strings.TrimSpace(out)
	if count != "" && count != "0" {
		n := 0
		fmt.Sscanf(count, "%d", &n)
		if n > 10 {
			fmt.Printf("  ✓ Already seeded (%d found)\n", n)
			r.Total = n
			r.Success = n
			return r
		}
	}

	catDir := filepath.Join(fixtures, "categories")
	for level := 0; level <= 3; level++ {
		file := filepath.Join(catDir, fmt.Sprintf("categories-l%d.json", level))
		var cats []Category
		if err := loadJSON(file, &cats); err != nil {
			continue
		}
		r.Total += len(cats)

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
			if err := execSQLSilent("product_db", sql); err == nil {
				r.Success++
			}
		}
		fmt.Printf("  ✓ L%d: %d categories\n", level, len(cats))
	}
	return r
}

// ---------------------------------------------------------------------------
// Step 2: Users
// ---------------------------------------------------------------------------
func seedUsers(client *APIClient, fixtures, pwd string, numWorkers int, tokens *sync.Map) *StepResult {
	r := &StepResult{}

	var users []User
	loadJSON(filepath.Join(fixtures, "users.json"), &users)
	r.Total = len(users)
	fmt.Printf("  Registering %d users...\n", len(users))

	// Phase 1: Register
	var regCount int64
	runConcurrent(numWorkers, users, func(u User) {
		body := map[string]string{
			"email": u.Email, "password": pwd,
			"confirm_password": pwd, "full_name": u.Name,
		}
		resp, err := client.Post("/api/v1/auth/register", "", body)
		if err == nil && resp != nil && (resp.Success || (resp.Error != nil && resp.Error.Code == "CONFLICT")) {
			atomic.AddInt64(&regCount, 1)
		}
	})
	fmt.Printf("  ✓ Registered: %d/%d\n", regCount, len(users))

	// Phase 2: Bulk verify + set roles
	execSQLSilent("auth_db", "UPDATE users SET is_verified = true WHERE is_verified = false;")
	execSQLSilent("auth_db", "UPDATE users SET role = 'admin' WHERE email = 'admin@iqmalrpedia.com';")
	execSQLSilent("auth_db", "UPDATE users SET role = 'vendor' WHERE email LIKE 'vendor.%@example.com';")
	fmt.Println("  ✓ Verified all + set roles")

	// Phase 3: Login
	var loginCount int64
	runConcurrent(numWorkers, users, func(u User) {
		body := map[string]string{"email": u.Email, "password": pwd}
		resp, err := client.Post("/api/v1/auth/login", "", body)
		if err != nil || resp == nil || !resp.Success {
			return
		}
		var data struct {
			Tokens struct{ AccessToken string `json:"access_token"` } `json:"tokens"`
		}
		json.Unmarshal(resp.Data, &data)
		if data.Tokens.AccessToken != "" {
			tokens.Store(u.Email, data.Tokens.AccessToken)
			atomic.AddInt64(&loginCount, 1)
		}
	})
	r.Success = int(loginCount)
	fmt.Printf("  ✓ Logged in: %d/%d\n", loginCount, len(users))
	return r
}

// ---------------------------------------------------------------------------
// Step 3: Vendors
// ---------------------------------------------------------------------------
func seedVendors(client *APIClient, fixtures string, numWorkers int, tokens, vendorIDs *sync.Map) *StepResult {
	r := &StepResult{}

	var vendors []Vendor
	loadJSON(filepath.Join(fixtures, "vendors.json"), &vendors)
	r.Total = len(vendors)
	fmt.Printf("  Creating %d vendors...\n", len(vendors))

	var createCount int64
	runConcurrent(numWorkers, vendors, func(v Vendor) {
		tokenVal, ok := tokens.Load(v.OwnerEmail)
		if !ok {
			return
		}
		body := map[string]string{
			"name": v.StoreName, "contact_email": v.OwnerEmail,
			"description": v.Description, "city": v.City,
		}
		resp, _ := client.Post("/api/v1/vendors", tokenVal.(string), body)
		if resp != nil && (resp.Success || (resp.Error != nil && resp.Error.Code == "ALREADY_VENDOR")) {
			atomic.AddInt64(&createCount, 1)
		}
	})
	fmt.Printf("  ✓ Created/existing: %d/%d\n", createCount, len(vendors))

	execSQLSilent("vendor_db", "UPDATE vendor_stores SET status = 'active', verification_status = 'approved' WHERE verification_status = 'pending';")
	fmt.Println("  ✓ Approved all vendors")

	// Map slug → vendor_id
	emailToUID := map[string]string{}
	rows, _ := queryRows("auth_db", "SELECT email, id FROM users WHERE email LIKE 'vendor.%@example.com';", "|")
	for _, r := range rows {
		if len(r) >= 2 {
			emailToUID[r[0]] = r[1]
		}
	}
	uidToVID := map[string]string{}
	rows2, _ := queryRows("vendor_db", "SELECT owner_id, id FROM vendor_stores WHERE status = 'active';", "|")
	for _, row := range rows2 {
		if len(row) >= 2 {
			uidToVID[row[0]] = row[1]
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
	r.Success = mapped
	fmt.Printf("  ✓ Mapped: %d vendor IDs\n", mapped)
	return r
}

// ---------------------------------------------------------------------------
// Step 4: Products
// ---------------------------------------------------------------------------
func seedProducts(client *APIClient, fixtures string, numWorkers int, tokens, vendorIDs, productIDs *sync.Map) *StepResult {
	r := &StepResult{}

	categoryIDs := map[string]string{}
	rows, _ := queryRows("product_db", "SELECT slug, id FROM categories;", "|")
	for _, row := range rows {
		if len(row) >= 2 {
			categoryIDs[row[0]] = row[1]
		}
	}

	prodDir := filepath.Join(fixtures, "products")
	files, _ := filepath.Glob(filepath.Join(prodDir, "products*.json"))
	sort.Strings(files)

	var allProducts []Product
	for _, f := range files {
		var prods []Product
		if err := loadJSON(f, &prods); err != nil {
			fmt.Printf("  ⚠ Failed to load %s: %v\n", filepath.Base(f), err)
			continue
		}
		allProducts = append(allProducts, prods...)
	}
	r.Total = len(allProducts)
	fmt.Printf("  Creating %d products from %d files...\n", len(allProducts), len(files))

	var created, published int64
	runConcurrent(numWorkers, allProducts, func(p Product) {
		email := "vendor." + p.VendorSlug + "@example.com"
		tokenVal, ok := tokens.Load(email)
		if !ok {
			return
		}
		vidVal, ok := vendorIDs.Load(p.VendorSlug)
		if !ok {
			return
		}

		body := map[string]any{
			"name": p.Name, "slug": p.Slug,
			"description": p.Description, "short_description": p.ShortDescription,
			"price": p.Price, "weight": toFloat(p.Weight),
			"condition": p.Condition, "sku": p.SKU,
			"vendor_id": vidVal.(string),
		}
		if catID := categoryIDs[p.CategorySlug]; catID != "" {
			body["category_id"] = catID
		}

		token := tokenVal.(string)
		resp, err := client.Post("/api/v1/products", token, body)
		if err != nil || resp == nil {
			return
		}

		var data struct{ ID string `json:"id"` }
		if resp.Success {
			json.Unmarshal(resp.Data, &data)
		}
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

		pubResp, _ := client.Put("/api/v1/products/"+data.ID+"/publish", token, map[string]any{})
		if pubResp != nil && pubResp.Success {
			atomic.AddInt64(&published, 1)
		}

		// Set status to active so products appear in feed queries
		client.Put("/api/v1/products/"+data.ID+"/status", token, map[string]any{"status": "active"})
	})

	r.Success = int(created)
	fmt.Printf("  ✓ Products: %d created, %d published (of %d)\n", created, published, len(allProducts))
	return r
}

// ---------------------------------------------------------------------------
// Step 5: Variants
// ---------------------------------------------------------------------------
func seedVariants(client *APIClient, fixtures string, numWorkers int, tokens, vendorIDs, productIDs *sync.Map) *StepResult {
	r := &StepResult{}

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
	r.Total = len(allVariants)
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
			"name": v.Name, "sku": v.SKU, "options": v.Options,
			"price_adjustment": v.PriceAdjustment, "stock_quantity": v.StockQuantity,
		}
		resp, _ := client.Post("/api/v1/products/"+pidVal.(string)+"/variants", tokenVal.(string), body)
		if resp != nil && (resp.Success || (resp.Error != nil && resp.Error.Code == "SKU_CONFLICT")) {
			atomic.AddInt64(&created, 1)
		} else if resp != nil && resp.Error != nil {
			// Log unique error codes
			r.Mu.Lock()
			if r.ErrorCounts == nil {
				r.ErrorCounts = map[string]int{}
			}
			r.ErrorCounts[resp.Error.Code]++
			if r.ErrorCounts[resp.Error.Code] <= 3 {
				r.Errors = append(r.Errors, fmt.Sprintf("[%s] %s → %s: %s", resp.Error.Code, v.ProductSlug, v.Name, resp.Error.Message))
			}
			r.Mu.Unlock()
		}
	})

	r.Success = int(created)
	fmt.Printf("  ✓ Variants: %d/%d\n", created, len(allVariants))
	fmt.Println("  Waiting 5s for search index...")
	time.Sleep(5 * time.Second)
	return r
}

// ---------------------------------------------------------------------------
// Step 6: Promotions
// ---------------------------------------------------------------------------
func seedPromotions(client *APIClient, fixtures string, tokens *sync.Map) *StepResult {
	r := &StepResult{}

	var promos PromotionsFixture
	if err := loadJSON(filepath.Join(fixtures, "promotions.json"), &promos); err != nil {
		fmt.Printf("  ⚠ Skip: %v\n", err)
		return r
	}

	tokenVal, ok := tokens.Load("admin@iqmalrpedia.com")
	if !ok {
		fmt.Println("  ⚠ No admin token")
		return r
	}
	adminToken := tokenVal.(string)
	r.Total = len(promos.Coupons) + len(promos.Banners)

	for _, c := range promos.Coupons {
		body := map[string]any{
			"code": c.Code, "name": c.Name, "description": c.Description,
			"type": c.Type, "value": c.Value, "minPurchase": c.MinPurchase,
			"usageLimit": c.UsageLimit, "usagePerUser": c.UsagePerUser,
			"startDate": c.StartDate, "endDate": c.EndDate, "isActive": true,
			"applicableTo": map[string]string{"type": "ALL"},
		}
		if c.MaxDiscount > 0 {
			body["maxDiscount"] = c.MaxDiscount
		}
		resp, _ := client.Post("/api/v1/promotions", adminToken, body)
		if resp != nil && resp.Success {
			r.Success++
		}
	}

	for _, b := range promos.Banners {
		body := map[string]any{
			"title": b.Title, "imageUrl": b.ImageURL, "linkUrl": b.LinkURL,
			"position": b.Position, "isActive": true,
			"startDate": b.StartDate, "endDate": b.EndDate,
		}
		resp, _ := client.Post("/api/v1/banners", adminToken, body)
		if resp != nil && resp.Success {
			r.Success++
		}
	}

	fmt.Printf("  ✓ Promotions: %d/%d\n", r.Success, r.Total)
	return r
}

// ---------------------------------------------------------------------------
// Step 7: Vendor Vouchers
// ---------------------------------------------------------------------------
func seedVendorVouchers(client *APIClient, fixtures string, numWorkers int, tokens, vendorIDs, productIDs *sync.Map) *StepResult {
	r := &StepResult{}

	var vouchers []VendorVoucher
	if err := loadJSON(filepath.Join(fixtures, "vendor-promotions.json"), &vouchers); err != nil {
		fmt.Printf("  ⚠ Skip: %v\n", err)
		return r
	}
	r.Total = len(vouchers)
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

		// Lowercase type and applicable_to to match DTO oneof validation
		voucherType := strings.ToLower(v.Type)
		applicableTo := strings.ToLower(v.ApplicableTo)

		// Fix free_shipping value=0 (API rejects 0 as "required")
		value := v.Value
		if voucherType == "free_shipping" && value == 0 {
			value = 1
		}

		// Convert product slugs to UUIDs
		var productUUIDs []string
		for _, slug := range v.ProductSlugs {
			if pidVal, ok := productIDs.Load(slug); ok {
				productUUIDs = append(productUUIDs, pidVal.(string))
			}
		}

		// If specific_products but no valid product UUIDs, switch to all_products
		if applicableTo == "specific_products" && len(productUUIDs) == 0 {
			applicableTo = "all_products"
		}

		body := map[string]any{
			"code": v.Code, "name": v.Name, "description": v.Description,
			"type": voucherType, "value": value, "min_order_value": v.MinOrderValue,
			"applicable_to": applicableTo, "product_ids": productUUIDs,
			"usage_limit": v.UsageLimit, "usage_per_user": v.UsagePerUser,
			"start_date": v.StartDate, "end_date": v.EndDate, "is_public": v.IsPublic,
		}
		if v.MaxDiscount != nil {
			body["max_discount"] = *v.MaxDiscount
		}

		resp, _ := client.Post("/api/v1/vendors/"+vidVal.(string)+"/vouchers", tokenVal.(string), body)
		if resp != nil && resp.Success {
			atomic.AddInt64(&created, 1)
		} else if resp != nil && resp.Error != nil {
			r.Mu.Lock()
			if r.ErrorCounts == nil {
				r.ErrorCounts = map[string]int{}
			}
			r.ErrorCounts[resp.Error.Code]++
			if r.ErrorCounts[resp.Error.Code] <= 3 {
				r.Errors = append(r.Errors, fmt.Sprintf("[%s] %s/%s: %s", resp.Error.Code, v.VendorSlug, v.Code, resp.Error.Message))
			}
			r.Mu.Unlock()
		}
	})

	r.Success = int(created)
	fmt.Printf("  ✓ Vendor vouchers: %d/%d\n", created, len(vouchers))
	return r
}

// ---------------------------------------------------------------------------
// Step 8: Transactions
// ---------------------------------------------------------------------------
func seedTransactions(client *APIClient, fixtures string, tokens, productIDs, vendorIDs *sync.Map) *StepResult {
	r := &StepResult{}

	// Build product slug → details map (name, price, vendor_slug)
	type productInfo struct {
		Name       string
		Price      float64
		VendorSlug string
	}
	productDetails := map[string]productInfo{}
	prodDir := filepath.Join(fixtures, "products")
	prodFiles, _ := filepath.Glob(filepath.Join(prodDir, "products*.json"))
	for _, f := range prodFiles {
		var prods []Product
		loadJSON(f, &prods)
		for _, p := range prods {
			productDetails[p.Slug] = productInfo{Name: p.Name, Price: p.Price, VendorSlug: p.VendorSlug}
		}
	}

	// Load transactions
	txnDir := filepath.Join(fixtures, "transactions")
	files, _ := filepath.Glob(filepath.Join(txnDir, "transactions*.json"))
	if len(files) == 0 {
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
	r.Total = len(allTxns)
	fmt.Printf("  Loading %d transactions from %d files...\n", len(allTxns), len(files))

	// Group by customer
	byCustomer := map[string][]Transaction{}
	for _, txn := range allTxns {
		byCustomer[txn.CustomerEmail] = append(byCustomer[txn.CustomerEmail], txn)
	}
	type customerGroup struct {
		email string
		txns  []Transaction
	}
	var groups []customerGroup
	for email, txns := range byCustomer {
		groups = append(groups, customerGroup{email: email, txns: txns})
	}

	var created, skipped int64
	runConcurrent(5, groups, func(g customerGroup) {
		tokenVal, ok := tokens.Load(g.email)
		if !ok {
			atomic.AddInt64(&skipped, int64(len(g.txns)))
			return
		}
		token := tokenVal.(string)

		for _, txn := range g.txns {
			cartOK := true
			for _, item := range txn.Items {
				pidVal, ok := productIDs.Load(item.ProductSlug)
				if !ok {
					cartOK = false
					break
				}
				info := productDetails[item.ProductSlug]
				vidVal, _ := vendorIDs.Load(info.VendorSlug)
				vendorID := ""
				if vidVal != nil {
					vendorID = vidVal.(string)
				}
				if vendorID == "" {
					cartOK = false
					break
				}

				cartBody := map[string]any{
					"product_id":   pidVal.(string),
					"vendor_id":    vendorID,
					"quantity":     item.Quantity,
					"price":        item.Price,
					"product_name": info.Name,
				}
				if item.VariantName != "" {
					cartBody["variant_name"] = item.VariantName
				}
				slug := item.ProductSlug
				cartBody["product_slug"] = slug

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

			// Get cart to obtain cart_id
			cartResp, _ := client.Get("/api/v1/cart", token)
			if cartResp == nil || !cartResp.Success {
				atomic.AddInt64(&skipped, 1)
				continue
			}
			var cartData struct {
				ID string `json:"id"`
			}
			json.Unmarshal(cartResp.Data, &cartData)
			if cartData.ID == "" {
				atomic.AddInt64(&skipped, 1)
				continue
			}

			// Create checkout with cart_id
			checkoutResp, _ := client.Post("/api/v1/checkout", token, map[string]any{
				"cart_id": cartData.ID,
			})
			if checkoutResp == nil || !checkoutResp.Success {
				atomic.AddInt64(&skipped, 1)
				continue
			}
			atomic.AddInt64(&created, 1)
		}
	})

	r.Success = int(created)
	r.Skipped = int(skipped)
	if skipped > 0 {
		fmt.Printf("  ⚠ Skipped: %d\n", skipped)
	}
	fmt.Printf("  ✓ Transactions: %d/%d\n", created, len(allTxns))
	return r
}

// ---------------------------------------------------------------------------
// Step 9: Reviews
// ---------------------------------------------------------------------------
func seedReviews(client *APIClient, fixtures string, numWorkers int, tokens, productIDs *sync.Map) *StepResult {
	r := &StepResult{}

	// Build email → user_id map from DB
	emailToUID := map[string]string{}
	rows, _ := queryRows("auth_db", "SELECT email, id FROM users WHERE email LIKE 'customer%@example.com';", "|")
	for _, row := range rows {
		if len(row) >= 2 {
			emailToUID[row[0]] = row[1]
		}
	}
	fmt.Printf("  Loaded %d customer user IDs\n", len(emailToUID))

	reviewDir := filepath.Join(fixtures, "reviews")
	files, _ := filepath.Glob(filepath.Join(reviewDir, "reviews*.json"))
	if len(files) == 0 {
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
	r.Total = len(allReviews)
	fmt.Printf("  Creating %d reviews from %d files...\n", len(allReviews), len(files))

	var created int64
	runConcurrent(numWorkers, allReviews, func(rev Review) {
		pidVal, ok := productIDs.Load(rev.ProductSlug)
		if !ok {
			return
		}
		tokenVal, ok := tokens.Load(rev.ReviewerEmail)
		if !ok {
			return
		}
		userID := emailToUID[rev.ReviewerEmail]
		if userID == "" {
			return
		}

		body := map[string]any{
			"rating": rev.Rating, "title": rev.Title, "comment": rev.Comment,
		}
		// Review handler requires X-User-ID header
		headers := map[string]string{"X-User-ID": userID}
		resp, _ := client.PostWithHeaders("/api/v1/products/"+pidVal.(string)+"/reviews", tokenVal.(string), headers, body)
		if resp != nil && resp.Success {
			atomic.AddInt64(&created, 1)
		}
	})

	r.Success = int(created)
	fmt.Printf("  ✓ Reviews: %d/%d\n", created, len(allReviews))
	return r
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func toFloat(n json.Number) float64 {
	f, _ := n.Float64()
	return f
}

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
