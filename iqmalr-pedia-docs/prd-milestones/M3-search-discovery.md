# PRD Milestone M3: Search & Discovery

## Document Information

| Attribute | Value |
|-----------|-------|
| Milestone | M3 - Search & Discovery |
| Timeline | Week 7-8 (14 days) |
| Dependencies | M2 (Catalog & Vendor) |
| Status | Planning |
| Owner | Product Manager |
| Last Updated | 2024-01-15 |

---

## 1. Executive Summary

Milestone M3 berfokus pada implementasi sistem pencarian dan discovery yang powerful menggunakan Elasticsearch. Setelah peluncuran fitur katalog dasar di M2, M3 akan meningkatkan kemampuan customer dalam menemukan produk melalui full-text search, autocomplete, faceted filtering, dan personalized recommendations.

Pencarian adalah fitur kritis dalam e-commerce karena secara langsung mempengaruhi conversion rate. Studi menunjukkan bahwa customer yang menggunakan search memiliki 2-3x lebih tinggi conversion rate dibandingkan yang hanya browsing. Oleh karena itu, investasi dalam search experience yang optimal akan memberikan dampak signifikan terhadap revenue platform.

---

## 2. Goals & Objectives

### 2.1 Primary Goals

| Goal | Description | Success Criteria |
|------|-------------|------------------|
| G1 | Implement full-text search | Elasticsearch cluster running, search API functional |
| G2 | Build autocomplete system | Type-ahead suggestions < 100ms |
| G3 | Create faceted navigation | Multi-dimension filtering working |
| G4 | Basic recommendation engine | Related products showing |

### 2.2 Technical Objectives

| Objective | Target |
|-----------|--------|
| Search latency (p95) | < 200ms |
| Autocomplete latency | < 100ms |
| Search relevance score | > 70% user satisfaction |
| Index sync latency | < 5 seconds |
| Search uptime | 99.9% |

---

## 3. Scope

### 3.1 In Scope

#### Search Service
- Elasticsearch cluster setup
- Product indexing pipeline
- Real-time index synchronization
- Search API implementation
- Autocomplete/suggestions
- Did-you-mean (typo correction)
- Search analytics

#### Search Features
- Full-text search (name, description)
- Faceted filtering (category, brand, price, rating, attributes)
- Sorting (relevance, price, popularity, newest)
- Pagination (cursor-based for deep pagination)
- Search result highlighting
- Recent searches (per user)
- Popular/trending searches

#### Discovery Features
- Related products
- "Customers also bought"
- Category page optimization
- Search landing pages
- SEO-friendly URLs

#### Admin Features
- Search configuration
- Synonym management
- Stop words management
- Search analytics dashboard
- Manual ranking boost

### 3.2 Out of Scope (Deferred)

- AI-powered personalization (M8)
- Visual search (M8)
- Voice search (M8)
- Advanced A/B testing for search (M6)
- Multi-language search (M8)

---

## 4. User Stories

### 4.1 Core Search

**US-001: Basic Product Search**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Search for products by keyword |
| So that | I can quickly find what I'm looking for |

**Acceptance Criteria:**
```
GIVEN I am on any page with search bar
WHEN I type "laptop gaming" and press Enter
THEN I see search results page with:
  - Products matching "laptop gaming"
  - Results sorted by relevance
  - Total result count
  - Search query highlighted in header
  - Search filters/facets on sidebar

GIVEN I search for a product
WHEN results are displayed
THEN I can see for each product:
  - Product image
  - Product name with query terms highlighted
  - Price
  - Rating
  - Vendor name
  - "Add to Cart" button

GIVEN search returns no results
WHEN I see the empty state
THEN I see:
  - "No results found" message
  - Search suggestions
  - Popular categories
  - Tips to improve search
```

**US-002: Autocomplete/Suggestions**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | See suggestions as I type |
| So that | I can find products faster without typing full query |

**Acceptance Criteria:**
```
GIVEN I start typing in search bar
WHEN I type 2 or more characters
THEN I see a dropdown with:
  - Product suggestions (with images)
  - Category suggestions
  - Brand suggestions
  - Search history (if logged in)
  - Popular searches

GIVEN autocomplete suggestions are shown
WHEN I click a product suggestion
THEN I navigate directly to product detail page

GIVEN autocomplete suggestions are shown
WHEN I click a category or brand suggestion
THEN I navigate to filtered product listing
```

**US-003: Typo Tolerance**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Still find products even if I make typos |
| So that | I don't miss products due to spelling mistakes |

**Acceptance Criteria:**
```
GIVEN I search with a typo "latop"
WHEN I submit the search
THEN I see results for "laptop"
AND I see message "Showing results for 'laptop'"

GIVEN I search with a significant typo
WHEN no exact results found
THEN I see "Did you mean: [corrected query]"
AND I can click to search with corrected query
```

### 4.2 Filtering & Faceting

**US-004: Faceted Navigation**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Filter search results by multiple attributes |
| So that | I can narrow down to products matching my needs |

**Acceptance Criteria:**
```
GIVEN I have search results
WHEN I view the filter sidebar
THEN I see available facets:
  - Categories (with counts)
  - Brands (with counts)
  - Price ranges
  - Rating (4★ & up, 3★ & up)
  - Condition (New, Used)
  - Stock status (In Stock)
  - Category-specific attributes

GIVEN I apply a filter
WHEN I select "Brand: ASUS"
THEN results are filtered to ASUS only
AND brand facet updates (ASUS is now selected)
AND other facet counts update
AND URL updates with filter parameter

GIVEN I have multiple filters applied
WHEN I view applied filters
THEN I see them as chips/tags
AND I can remove individual filters
AND I can clear all filters
```

**US-005: Price Range Filter**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Filter products by price range |
| So that | I can find products within my budget |

**Acceptance Criteria:**
```
GIVEN I am on search/category page
WHEN I view price filter
THEN I see:
  - Predefined ranges (e.g., Under Rp 500K, Rp 500K - Rp 1M)
  - Custom range slider
  - Min/Max input fields

GIVEN I set custom price range
WHEN I input Rp 1.000.000 - Rp 3.000.000
THEN results update to show products in that range
AND price histogram in filter updates
```

### 4.3 Sorting & Pagination

**US-006: Sort Results**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Sort search results by different criteria |
| So that | I can find the best products for my needs |

**Acceptance Criteria:**
```
GIVEN I have search results
WHEN I click sort dropdown
THEN I see sort options:
  - Relevance (default)
  - Price: Low to High
  - Price: High to Low
  - Newest
  - Best Selling
  - Highest Rated

GIVEN I select "Price: Low to High"
WHEN sort is applied
THEN results reorder accordingly
AND sort selection persists in URL
```

**US-007: Pagination**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Navigate through multiple pages of results |
| So that | I can browse all available products |

**Acceptance Criteria:**
```
GIVEN I have more than 20 results
WHEN I view the pagination
THEN I see:
  - Current page number
  - Total pages
  - Next/Previous buttons
  - Page number links (limited)

GIVEN I am on page 1
WHEN I click "Next"
THEN I see next 20 results
AND URL updates with page parameter

GIVEN I scroll to bottom of results
WHEN I want to load more
THEN I can use infinite scroll OR pagination
(depending on device/user preference)
```

### 4.4 Search History & Personalization

**US-008: Recent Searches**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | See my recent searches |
| So that | I can quickly repeat previous searches |

**Acceptance Criteria:**
```
GIVEN I am logged in and click search bar
WHEN I haven't typed anything yet
THEN I see my recent searches (last 10)
AND I can click to repeat search
AND I can remove individual searches
AND I can clear all history

GIVEN I am not logged in
WHEN I click search bar
THEN I see session-based recent searches
AND searches are cleared when session ends
```

**US-009: Popular Searches**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | See what others are searching for |
| So that | I can discover trending products |

**Acceptance Criteria:**
```
GIVEN I am on homepage or empty search state
WHEN I view popular searches section
THEN I see trending searches based on:
  - Search volume in last 24 hours
  - Rising searches (increasing velocity)

GIVEN I click a popular search
WHEN it loads
THEN I see results for that search
```

### 4.5 Product Discovery

**US-010: Related Products**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | See products related to what I'm viewing |
| So that | I can discover alternatives or complements |

**Acceptance Criteria:**
```
GIVEN I am on product detail page
WHEN I scroll to "Related Products" section
THEN I see products that are:
  - In same category
  - Similar price range
  - From same brand
  - Frequently viewed together

GIVEN I am on product detail page
WHEN I view "Customers Also Bought"
THEN I see products frequently purchased with current product
```

**US-011: Category Landing Pages**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Browse category pages with curated content |
| So that | I can explore products in an organized way |

**Acceptance Criteria:**
```
GIVEN I navigate to a category URL /c/electronics
WHEN the page loads
THEN I see:
  - Category hero banner (if configured)
  - Category description
  - Subcategories grid
  - Featured products
  - All products with filters
  - SEO meta tags

GIVEN I navigate to a brand URL /brands/asus
WHEN the page loads
THEN I see brand page with:
  - Brand logo and description
  - Brand categories
  - All brand products
```

### 4.6 Admin Features

**US-012: Search Configuration**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | Configure search behavior |
| So that | I can optimize search relevance |

**Acceptance Criteria:**
```
GIVEN I am on admin search settings
WHEN I access search configuration
THEN I can:
  - Add/edit/remove synonyms (laptop, notebook)
  - Manage stop words
  - Configure boost factors (name weight vs description)
  - Set up redirect rules (search "iphone" → Apple brand page)
  - Configure featured products for specific searches
```

**US-013: Search Analytics**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | View search analytics |
| So that | I can understand user search behavior |

**Acceptance Criteria:**
```
GIVEN I am on admin analytics dashboard
WHEN I view search analytics
THEN I see:
  - Top searches (with result count)
  - Zero-result searches
  - Search conversion rate
  - Average results per query
  - Search trends over time
  - Click-through rate per result position
```

---

## 5. Technical Specifications

### 5.1 Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        API GATEWAY                               │
└─────────────────────────────┬───────────────────────────────────┘
                              │
              ┌───────────────┼───────────────┐
              ▼               ▼               ▼
       ┌──────────┐    ┌──────────┐    ┌──────────┐
       │  Search  │    │ Product  │    │   User   │
       │ Service  │    │ Service  │    │ Service  │
       └────┬─────┘    └────┬─────┘    └────┬─────┘
            │               │               │
            │               │               │
            ▼               ▼               ▼
     ┌────────────┐  ┌──────────┐  ┌──────────┐
     │Elasticsearch│ │PostgreSQL│  │  Redis   │
     │  Cluster   │  │          │  │ (Cache)  │
     └────────────┘  └──────────┘  └──────────┘
            ▲
            │ (Sync via RabbitMQ)
            │
     ┌──────┴──────┐
     │  RabbitMQ   │
     │  (Events)   │
     └─────────────┘
```

### 5.2 Elasticsearch Configuration

#### Index Mapping

```json
{
  "settings": {
    "number_of_shards": 3,
    "number_of_replicas": 1,
    "analysis": {
      "analyzer": {
        "product_analyzer": {
          "tokenizer": "standard",
          "filter": ["lowercase", "synonym_filter", "stop_filter"]
        },
        "autocomplete_analyzer": {
          "tokenizer": "standard",
          "filter": ["lowercase", "edge_ngram_filter"]
        }
      },
      "filter": {
        "synonym_filter": {
          "type": "synonym",
          "synonyms_path": "analysis/synonyms.txt"
        },
        "edge_ngram_filter": {
          "type": "edge_ngram",
          "min_gram": 2,
          "max_gram": 20
        }
      }
    }
  },
  "mappings": {
    "properties": {
      "id": { "type": "keyword" },
      "name": {
        "type": "text",
        "analyzer": "product_analyzer",
        "fields": {
          "keyword": { "type": "keyword" },
          "completion": { "type": "completion" }
        }
      },
      "description": { "type": "text", "analyzer": "product_analyzer" },
      "price": { "type": "scaled_float", "scaling_factor": 100 },
      "compare_price": { "type": "scaled_float", "scaling_factor": 100 },
      "stock": { "type": "integer" },
      "categoryId": { "type": "keyword" },
      "categoryPath": { "type": "keyword" },
      "brandId": { "type": "keyword" },
      "vendorId": { "type": "keyword" },
      "vendorName": { "type": "keyword" },
      "rating": { "type": "float" },
      "reviewCount": { "type": "integer" },
      "salesCount": { "type": "integer" },
      "viewCount": { "type": "integer" },
      "createdAt": { "type": "date" },
      "status": { "type": "keyword" },
      "attributes": {
        "type": "nested",
        "properties": {
          "key": { "type": "keyword" },
          "value": { "type": "keyword" }
        }
      },
      "images": {
        "type": "nested",
        "properties": {
          "url": { "type": "keyword" },
          "position": { "type": "integer" }
        }
      }
    }
  }
}
```

### 5.3 Search Query Builder

```javascript
// Example search query structure
const buildSearchQuery = (params) => {
  const { q, filters, sort, page, limit } = params;
  
  const query = {
    bool: {
      must: [],
      filter: []
    }
  };
  
  // Full-text search
  if (q) {
    query.bool.must.push({
      multi_match: {
        query: q,
        fields: ['name^3', 'name.keyword^2', 'description', 'brandName^1.5'],
        type: 'best_fields',
        fuzziness: 'AUTO'
      }
    });
  }
  
  // Category filter
  if (filters.categoryId) {
    query.bool.filter.push({
      term: { categoryId: filters.categoryId }
    });
  }
  
  // Brand filter (multi-select)
  if (filters.brands?.length) {
    query.bool.filter.push({
      terms: { brandId: filters.brands }
    });
  }
  
  // Price range filter
  if (filters.priceMin || filters.priceMax) {
    query.bool.filter.push({
      range: {
        price: {
          gte: filters.priceMin,
          lte: filters.priceMax
        }
      }
    });
  }
  
  // Rating filter
  if (filters.minRating) {
    query.bool.filter.push({
      range: { rating: { gte: filters.minRating } }
    });
  }
  
  // In stock filter
  if (filters.inStock) {
    query.bool.filter.push({
      range: { stock: { gt: 0 } }
    });
  }
  
  return query;
};
```

### 5.4 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/search | Full search with filters |
| GET | /api/v1/search/suggest | Autocomplete suggestions |
| GET | /api/v1/search/trending | Popular searches |
| GET | /api/v1/search/recent | User's recent searches |
| DELETE | /api/v1/search/recent/{id} | Clear recent search |
| POST | /api/v1/search/analytics/click | Track result click |
| GET | /api/v1/admin/search/synonyms | List synonyms |
| POST | /api/v1/admin/search/synonyms | Add synonyms |
| GET | /api/v1/admin/search/analytics | Search analytics |

---

## 6. Dependencies

### 6.1 Technical Dependencies

| Dependency | Version | Purpose |
|------------|---------|---------|
| Elasticsearch | 8.x | Search engine |
| Gin | v1.9+ | Backend framework |
| elastic/go-elasticsearch | v8.x | ES client |
| Redis | 7.x | Cache for popular/recent searches |
| RabbitMQ | 3.12 | Index sync events |

### 6.2 Service Dependencies

| Service | Dependency | Reason |
|---------|------------|--------|
| Search Service | Product Service | Product data for indexing |
| Search Service | User Service | Recent searches per user |
| Product Service | Search Service | Index sync on CRUD |

### 6.3 Team Dependencies

| Role | Responsibility | Availability |
|------|----------------|--------------|
| Backend Engineer (2) | Search Service | Full |
| Frontend Engineer | Search UI components | Full |
| DevOps Engineer | Elasticsearch cluster | 50% |
| QA Engineer | Testing | Week 8 |

---

## 7. Risks & Mitigations

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Elasticsearch cluster failure | Low | Critical | Multi-node cluster, automated backups, failover |
| Index sync delays | Medium | Medium | Async processing, retry mechanism, monitoring |
| Poor search relevance | Medium | High | Tuning, A/B testing, user feedback collection |
| High query load | Medium | Medium | Caching, rate limiting, query optimization |
| Synonym management complexity | Low | Low | Admin UI, bulk import |

---

## 8. Success Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Search conversion rate | > 5% | Analytics |
| Search result CTR | > 30% | Analytics |
| Zero-result search rate | < 10% | Search analytics |
| Average search position of click | < 5 | Analytics |
| Search satisfaction score | > 70% | User feedback |

---

## 9. Timeline

### Week 7: Core Search
- Day 1-2: Elasticsearch setup, index mapping
- Day 3: Index sync pipeline
- Day 4-5: Search API, basic UI

### Week 8: Advanced Features
- Day 1: Autocomplete, suggestions
- Day 2: Faceted filtering
- Day 3: Related products, personalization
- Day 4: Admin features, analytics
- Day 5: Testing, optimization

---

## 10. Acceptance Criteria

### Must Have (P0)
- [ ] Full-text search working
- [ ] Autocomplete suggestions
- [ ] Faceted filtering
- [ ] Sorting options
- [ ] Pagination
- [ ] Index sync from Product Service

### Should Have (P1)
- [ ] Typo tolerance
- [ ] Recent searches
- [ ] Popular searches
- [ ] Related products
- [ ] Search analytics

### Nice to Have (P2)
- [ ] Synonym management UI
- [ ] Search redirects
- [ ] Personalized ranking

---

## 11. Sign-off

| Role | Name | Signature | Date |
|------|------|-----------|------|
| Product Manager | | | |
| Tech Lead | | | |
| QA Lead | | | |
