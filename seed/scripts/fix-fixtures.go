package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Product struct {
	VendorSlug       string      `json:"vendor_slug"`
	CategorySlug     string      `json:"category_slug"`
	AdditionalCats   []string    `json:"additional_categories,omitempty"`
	Name             string      `json:"name"`
	Slug             string      `json:"slug"`
	Price            json.Number `json:"price"`
	Weight           json.Number `json:"weight"`
	Description      string      `json:"description"`
	ShortDescription string      `json:"short_description"`
	Condition        string      `json:"condition"`
	SKU              string      `json:"sku"`
}

type Variant struct {
	ProductSlug     string      `json:"product_slug"`
	Name            string      `json:"name"`
	SKU             string      `json:"sku"`
	Options         interface{} `json:"options"`
	PriceAdjustment json.Number `json:"price_adjustment"`
	StockQuantity   int         `json:"stock_quantity"`
}

func main() {
	fixturesDir := "seed/fixtures"
	if len(os.Args) > 1 {
		fixturesDir = os.Args[1]
	}

	productsDir := filepath.Join(fixturesDir, "products")
	variantsDir := filepath.Join(fixturesDir, "variants")

	// Phase 1: Deduplicate products (keep first occurrence per slug)
	fmt.Println("=== Phase 1: Deduplicate Products ===")
	seenSlugs := map[string]bool{}
	totalProducts := 0
	removedProducts := 0

	prodFiles, _ := filepath.Glob(filepath.Join(productsDir, "products*.json"))
	sort.Strings(prodFiles)

	for _, f := range prodFiles {
		data, _ := os.ReadFile(f)
		var prods []Product
		json.Unmarshal(data, &prods)

		var cleaned []Product
		for _, p := range prods {
			totalProducts++
			if seenSlugs[p.Slug] {
				fmt.Printf("  Removed duplicate: %s in %s\n", p.Slug, filepath.Base(f))
				removedProducts++
				continue
			}
			seenSlugs[p.Slug] = true
			cleaned = append(cleaned, p)
		}

		if len(cleaned) != len(prods) {
			b, _ := json.MarshalIndent(cleaned, "", "  ")
			os.WriteFile(f, b, 0644)
			fmt.Printf("  Updated %s: %d → %d\n", filepath.Base(f), len(prods), len(cleaned))
		}
	}
	fmt.Printf("  Products: %d total, %d removed, %d unique\n\n", totalProducts, removedProducts, len(seenSlugs))

	// Phase 2: Remove orphan variants + deduplicate SKUs per vendor
	fmt.Println("=== Phase 2: Fix Variants ===")

	// Build product slug → vendor_slug map
	prodVendor := map[string]string{}
	for _, f := range prodFiles {
		data, _ := os.ReadFile(f)
		var prods []Product
		json.Unmarshal(data, &prods)
		for _, p := range prods {
			prodVendor[p.Slug] = p.VendorSlug
		}
	}

	varFiles, _ := filepath.Glob(filepath.Join(variantsDir, "variants*.json"))
	sort.Strings(varFiles)

	totalVariants := 0
	removedOrphans := 0
	removedDupeSKU := 0
	vendorSKUs := map[string]bool{} // "vendor_slug:sku" → seen

	for _, f := range varFiles {
		data, _ := os.ReadFile(f)
		var vars []Variant
		json.Unmarshal(data, &vars)

		var cleaned []Variant
		for _, v := range vars {
			totalVariants++

			// Check if product exists
			vendor, exists := prodVendor[v.ProductSlug]
			if !exists {
				removedOrphans++
				continue
			}

			// Check duplicate SKU per vendor
			key := vendor + ":" + v.SKU
			if vendorSKUs[key] {
				// Append suffix to make unique
				v.SKU = v.SKU + "-" + v.ProductSlug[:min(8, len(v.ProductSlug))]
				key = vendor + ":" + v.SKU
				if vendorSKUs[key] {
					removedDupeSKU++
					continue
				}
				fmt.Printf("  Fixed SKU: %s → %s (%s)\n", v.SKU, v.ProductSlug, filepath.Base(f))
			}
			vendorSKUs[key] = true
			cleaned = append(cleaned, v)
		}

		if len(cleaned) != len(vars) {
			b, _ := json.MarshalIndent(cleaned, "", "  ")
			os.WriteFile(f, b, 0644)
			fmt.Printf("  Updated %s: %d → %d\n", filepath.Base(f), len(vars), len(cleaned))
		}
	}

	fmt.Printf("  Variants: %d total, %d orphans removed, %d dupe SKUs removed\n", totalVariants, removedOrphans, removedDupeSKU)
	fmt.Printf("\n=== Done ===\n")
	fmt.Printf("  Unique products: %d\n", len(seenSlugs))
	fmt.Printf("  Clean variants: %d\n", totalVariants-removedOrphans-removedDupeSKU)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
