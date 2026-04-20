# Sequence Diagram: Search Flow

## 1. Product Indexing Flow (Real-time)

```mermaid
sequenceDiagram
    autonumber
    participant PS as Product Service
    participant RMQ as RabbitMQ
    participant SS as Search Service
    participant ES as Elasticsearch
    participant RDS as Redis Cache

    Note over PS,RDS: Triggered by Product Events
    
    rect rgb(240, 255, 240)
        Note over PS,RDS: Product Created/Published
        PS->>RMQ: Publish Event: product.published
        Note over PS,RMQ: {productId, action: index}
        
        RMQ->>SS: Consume Event
        
        SS->>PS: Get Product Detail (gRPC)
        Note over SS,PS: {productId, include: variants, images, attributes}
        PS-->>SS: Full Product Data
        
        SS->>SS: Transform to Document
        Note over SS: {id, name, description, price, stock, category, vendor, attributes, suggest}
        
        SS->>ES: Index Document
        Note over SS,ES: PUT /products/_doc/{productId}
        Note over SS,ES: Document with completion suggester
        ES-->>SS: {result: created/updated}
        
        SS->>RDS: DEL search:suggest:*
        Note over SS,RDS: Invalidate suggestion cache
        
        SS->>SS: Acknowledge Message
    end
    
    rect rgb(255, 250, 240)
        Note over PS,RDS: Product Updated
        PS->>RMQ: Publish Event: product.updated
        Note over PS,RMQ: {productId, changes: {...}}
        
        RMQ->>SS: Consume Event
        
        SS->>PS: Get Product Detail (gRPC)
        PS-->>SS: Updated Product Data
        
        SS->>SS: Transform to Document
        SS->>ES: Update Document
        Note over SS,ES: POST /products/_update/{productId}
        Note over SS,ES: {doc: {...}}
        ES-->>SS: Updated
        
        SS->>RDS: DEL search:cache:{productId}
    end
    
    rect rgb(255, 240, 240)
        Note over PS,RDS: Product Deleted
        PS->>RMQ: Publish Event: product.deleted
        Note over PS,RMQ: {productId}
        
        RMQ->>SS: Consume Event
        
        SS->>ES: Delete Document
        Note over SS,ES: DELETE /products/_doc/{productId}
        ES-->>SS: Deleted
        
        SS->>RDS: DEL search:cache:{productId}
    end
```

## 2. Full-Text Search Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant SS as Search Service
    participant ES as Elasticsearch
    participant RDS as Redis Cache
    participant PS as Product Service

    C->>AG: GET /api/v1/search?q=laptop&category=electronics&price[min]=1000&price[max]=5000&sort=relevance&page=1&limit=20
    Note over C,AG: Query params: q, category, price, brand, rating, sort, pagination
    
    AG->>SS: Forward Request
    
    SS->>SS: Build Cache Key
    Note over SS: MD5(query + filters + sort + page)
    
    SS->>RDS: GET search:results:{cacheKey}
    
    alt Cache Hit
        RDS-->>SS: Cached Results
        SS-->>AG: 200 OK (from cache)
        AG-->>C: Search Results
    else Cache Miss
        RDS-->>SS: null
        
        SS->>SS: Parse Query Parameters
        SS->>SS: Build Elasticsearch Query
        
        Note over SS: Query Structure:
        Note over SS: {<br/>
        Note over SS:   "query": {<br/>
        Note over SS:     "bool": {<br/>
        Note over SS:       "must": [{"multi_match": {...}}],<br/>
        Note over SS:       "filter": [<br/>
        Note over SS:         {"term": {"categoryId": "electronics"}},<br/>
        Note over SS:         {"range": {"price": {"gte": 1000, "lte": 5000}}}<br/>
        Note over SS:       ]<br/>
        Note over SS:     }<br/>
        Note over SS:   },<br/>
        Note over SS:   "sort": ["_score", {"price": "asc"}],<br/>
        Note over SS:   "from": 0, "size": 20,<br/>
        Note over SS:   "aggs": {...}<br/>
        Note over SS: }
        
        SS->>ES: POST /products/_search
        ES-->>SS: Search Response
        Note over ES,SS: {hits: {total, hits: [{_id, _score, _source}]}, aggregations: {...}}
        
        SS->>SS: Process Search Results
        SS->>SS: Extract Highlights
        SS->>SS: Build Facets from Aggregations
        Note over SS: Categories, Brands, Price Ranges, Ratings
        
        SS->>RDS: SETEX search:results:{cacheKey} 60 {results}
        Note over SS,RDS: Cache for 1 minute
        
        SS-->>AG: 200 OK
        Note over SS,AG: {results: [...], facets: {...}, pagination: {...}, took: 15ms}
        AG-->>C: Search Results
    end
```

## 3. Elasticsearch Query Building Detail

```mermaid
sequenceDiagram
    autonumber
    participant SS as Search Service
    participant QB as Query Builder
    participant VF as Validation Filter
    participant SB as Sort Builder
    participant AB as Aggregation Builder
    participant ES as Elasticsearch

    SS->>QB: Build Query(searchParams)
    
    rect rgb(240, 255, 240)
        Note over SS,ES: Text Query Processing
        QB->>QB: Analyze Search Text
        Note over QB: Tokenize: "laptop gaming" → ["laptop", "gaming"]
        
        QB->>QB: Build Multi-Match Query
        Note over QB: fields: ["name^3", "name.suggest^2", "description", "category.name^1.5", "vendor.name^1.2"]
        Note over QB: type: "best_fields" or "cross_fields"
        Note over QB: fuzziness: "AUTO" for typo tolerance
        
        QB->>QB: Add Phrase Matching (boost exact matches)
    end
    
    rect rgb(255, 250, 240)
        Note over SS,ES: Filter Processing
        QB->>VF: Apply Filters
        
        alt Category Filter
            VF->>VF: Add term filter
            Note over VF: {"term": {"categoryId": "electronics"}}
        end
        
        alt Price Range Filter
            VF->>VF: Add range filter
            Note over VF: {"range": {"price": {"gte": 1000, "lte": 5000}}}
        end
        
        alt Brand Filter (multi-select)
            VF->>VF: Add terms filter
            Note over VF: {"terms": {"brandId": ["asus", "dell", "hp"]}}
        end
        
        alt Rating Filter
            VF->>VF: Add range filter
            Note over VF: {"range": {"avgRating": {"gte": 4}}}
        end
        
        alt In Stock Filter
            VF->>VF: Add range filter
            Note over VF: {"range": {"totalStock": {"gt": 0}}}
        end
        
        alt Vendor Filter
            VF->>VF: Add term filter
            Note over VF: {"term": {"vendorId": "vendor-123"}}
        end
        
        VF-->>QB: Filters Applied
    end
    
    rect rgb(255, 248, 240)
        Note over SS,ES: Sort Processing
        QB->>SB: Build Sort
        
        alt Sort by Relevance
            SB->>SB: Use _score
        else Sort by Price Asc
            SB->>SB: [{"price": "asc"}, "_score"]
        else Sort by Price Desc
            SB->>SB: [{"price": "desc"}, "_score"]
        else Sort by Newest
            SB->>SB: [{"createdAt": "desc"}, "_score"]
        else Sort by Best Selling
            SB->>SB: [{"salesCount": "desc"}, "_score"]
        else Sort by Rating
            SB->>SB: [{"avgRating": "desc"}, "_score"]
        end
        
        SB-->>QB: Sort Built
    end
    
    rect rgb(240, 248, 255)
        Note over SS,ES: Aggregation Processing
        QB->>AB: Build Aggregations
        
        AB->>AB: Category Aggregation
        Note over AB: "categories": {"terms": {"field": "categoryId", "size": 10}}
        
        AB->>AB: Brand Aggregation
        Note over AB: "brands": {"terms": {"field": "brandId", "size": 20}}
        
        AB->>AB: Price Range Aggregation
        Note over AB: "price_ranges": {"range": {"field": "price", "ranges": [...]}}
        
        AB->>AB: Rating Aggregation
        Note over AB: "ratings": {"range": {"field": "avgRating", "ranges": [...]}}
        
        AB->>AB: Vendor Aggregation
        Note over AB: "vendors": {"terms": {"field": "vendorId", "size": 10}}
        
        AB-->>QB: Aggregations Built
    end
    
    QB-->>SS: Complete Elasticsearch Query
    SS->>ES: Execute Search
```

## 4. Autocomplete/Suggestion Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant SS as Search Service
    participant ES as Elasticsearch
    participant RDS as Redis Cache

    C->>AG: GET /api/v1/search/suggest?q=lap
    Note over C,AG: User typing in search box (debounced)
    
    AG->>SS: Forward Request
    
    SS->>RDS: GET suggest:prefix:{prefix}
    
    alt Cache Hit
        RDS-->>SS: Cached Suggestions
        SS-->>AG: 200 OK
        AG-->>C: Suggestions
    else Cache Miss
        RDS-->>SS: null
        
        SS->>ES: POST /products/_search
        Note over SS,ES: Suggest Query:<br/>{<br/>
        Note over SS,ES:   "suggest": {<br/>
        Note over SS,ES:     "product_suggest": {<br/>
        Note over SS,ES:       "prefix": "lap",<br/>
        Note over SS,ES:       "completion": {<br/>
        Note over SS,ES:         "field": "suggest",<br/>
        Note over SS,ES:         "size": 10,<br/>
        Note over SS,ES:         "skip_duplicates": true,<br/>
        Note over SS,ES:         "fuzzy": {"fuzziness": 1}<br/>
        Note over SS,ES:       }<br/>
        Note over SS,ES:     }<br/>
        Note over ES,ES:   }<br/>
        Note over ES,ES: }
        
        ES-->>SS: Suggestions Response
        Note over ES,SS: {suggest: {product_suggest: [{text, _source: {name, slug, category}}]}}
        
        SS->>SS: Process Suggestions
        Note over SS: Deduplicate, prioritize by popularity
        
        SS->>RDS: SETEX suggest:prefix:{prefix} 300 {suggestions}
        Note over SS,RDS: Cache for 5 minutes
        
        SS-->>AG: 200 OK
        Note over SS,AG: {suggestions: [{text, type, url, category}]}
        AG-->>C: Autocomplete Suggestions
    end
```

## 5. Search with Typo Correction Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant SS as Search Service
    participant ES as Elasticsearch

    C->>AG: GET /api/v1/search?q=laptpp
    Note over C,AG: User typed "laptpp" instead of "laptop"
    
    AG->>SS: Forward Request
    
    SS->>SS: Build Query with Fuzziness
    Note over SS: {<br/>
    Note over SS:   "query": {<br/>
    Note over SS:     "multi_match": {<br/>
    Note over SS:       "query": "laptpp",<br/>
    Note over SS:       "fields": ["name^3", "description"],<br/>
    Note over SS:       "fuzziness": "AUTO",<br/>
    Note over SS:       "prefix_length": 2<br/>
    Note over SS:     }<br/>
    Note over SS:   }<br/>
    Note over SS: }
    
    SS->>ES: POST /products/_search
    ES-->>SS: Results
    
    SS->>SS: Check Results Count
    
    alt Results Found
        SS->>ES: Get Suggested Query (did_you_mean)
        Note over SS,ES: Use term suggester
        ES-->>SS: {suggest: {did_you_mean: [{text: "laptop"}]}}
        
        SS-->>AG: 200 OK
        Note over SS,AG: {results: [...], didYouMean: "laptop"}
        AG-->>C: Results with Spelling Suggestion
    else No Results
        SS->>ES: Get Spelling Suggestion
        ES-->>SS: {suggest: {did_you_mean: [{text: "laptop"}]}}
        
        SS->>SS: Re-search with Corrected Term
        SS->>ES: POST /products/_search?q=laptop
        ES-->>SS: Corrected Results
        
        SS-->>AG: 200 OK
        Note over SS,AG: {results: [...], correctedQuery: "laptop", originalQuery: "laptpp"}
        AG-->>C: Results with Auto-Corrected Query
    end
```

## 6. Faceted Search Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant SS as Search Service
    participant ES as Elasticsearch

    C->>AG: GET /api/v1/search?q=laptop
    Note over C,AG: Initial search without filters
    
    AG->>SS: Forward Request
    
    SS->>SS: Build Query with All Aggregations
    
    SS->>ES: POST /products/_search
    Note over SS,ES: {<br/>
    Note over SS,ES:   "query": {...},<br/>
    Note over SS,ES:   "aggs": {<br/>
    Note over SS,ES:     "categories": {"terms": {"field": "categoryId"}},<br/>
    Note over SS,ES:     "brands": {"terms": {"field": "brandId"}},<br/>
    Note over SS,ES:     "price_ranges": {<br/>
    Note over SS,ES:       "range": {<br/>
    Note over SS,ES:         "field": "price",<br/>
    Note over SS,ES:         "ranges": [<br/>
    Note over SS,ES:           {"to": 1000, "key": "under_1000"},<br/>
    Note over SS,ES:           {"from": 1000, "to": 2000, "key": "1000_2000"},<br/>
    Note over SS,ES:           {"from": 2000, "to": 5000", "key": "2000_5000"},<br/>
    Note over SS,ES:           {"from": 5000, "key": "above_5000"}<br/>
    Note over SS,ES:         ]<br/>
    Note over SS,ES:       }<br/>
    Note over SS,ES:     },<br/>
    Note over SS,ES:     "ratings": {<br/>
    Note over SS,ES:       "range": {<br/>
    Note over SS,ES:         "field": "avgRating",<br/>
    Note over SS,ES:         "ranges": [<br/>
    Note over SS,ES:           {"from": 4, "key": "4_plus"},<br/>
    Note over SS,ES:           {"from": 3, "to": 4, "key": "3_to_4"},<br/>
    Note over SS,ES:           {"from": 2, "to": 3, "key": "2_to_3"}<br/>
    Note over SS,ES:         ]<br/>
    Note over SS,ES:       }<br/>
    Note over SS,ES:     },<br/>
    Note over SS,ES:     "vendors": {"terms": {"field": "vendorId"}}<br/>
    Note over SS,ES:   }<br/>
    Note over SS,ES: }
    
    ES-->>SS: Results with Aggregations
    
    SS->>SS: Transform Aggregations to Facets
    Note over SS: Map category IDs to names, count products per facet
    
    SS-->>AG: 200 OK
    Note over SS,AG: {<br/>
    Note over SS,AG:   results: [...],<br/>
    Note over SS,AG:   facets: {<br/>
    Note over SS,AG:     categories: [{id, name, count}],<br/>
    Note over SS,AG:     brands: [{id, name, count}],<br/>
    Note over SS,AG:     priceRanges: [{label, from, to, count}],<br/>
    Note over SS,AG:     ratings: [{label, min, max, count}],<br/>
    Note over SS,AG:     vendors: [{id, name, count}]<br/>
    Note over SS,AG:   },<br/>
    Note over SS,AG:   pagination: {...}<br/>
    Note over SS,AG: }
    AG-->>C: Search Results with Facets
```

## 7. Popular/Trending Search Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant SS as Search Service
    participant ES as Elasticsearch
    participant RDS as Redis Cache
    participant DB as Search Database

    rect rgb(240, 255, 240)
        Note over C,DB: Track Search Query
        C->>AG: GET /api/v1/search?q=laptop
        AG->>SS: Forward Request
        
        SS->>RDS: INCR search:trending:{date}:laptop
        Note over SS,RDS: Increment daily counter
        
        SS->>RDS: ZINCRBY search:popular:weekly 1 "laptop"
        Note over SS,RDS: Weekly leaderboard
        
        Note over SS: Continue with normal search...
    end
    
    rect rgb(255, 250, 240)
        Note over C,DB: Get Trending Searches
        C->>AG: GET /api/v1/search/trending
        AG->>SS: Forward Request
        
        SS->>RDS: GET search:trending:{today}
        
        alt Today's Data Exists
            RDS-->>SS: Trending Data
        else Need Calculation
            RDS-->>SS: null
            
            SS->>RDS: ZREVRANGE search:popular:weekly 0 9 WITHSCORES
            RDS-->>SS: Top 10 Searches
            
            SS->>RDS: SET search:trending:{today} {trending}
        end
        
        SS-->>AG: 200 OK
        Note over SS,AG: {trending: [{query, count, growth}]}
        AG-->>C: Trending Searches
    end
    
    rect rgb(255, 248, 240)
        Note over C,DB: Get Recent Searches (User)
        C->>AG: GET /api/v1/search/recent
        Note over C,AG: Authorization required
        
        AG->>SS: Forward Request
        
        SS->>RDS: LRANGE search:recent:{userId} 0 9
        RDS-->>SS: Recent Searches
        
        SS-->>AG: 200 OK
        Note over SS,AG: {recent: [{query, timestamp}]}
        AG-->>C: Recent Searches
    end
```

## 8. Search Analytics Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant SS as Search Service
    participant RMQ as RabbitMQ
    participant DB as Analytics Database
    participant ES as Elasticsearch

    rect rgb(240, 255, 240)
        Note over C,ES: Log Search Event
        C->>AG: GET /api/v1/search?q=laptop
        AG->>SS: Forward Request
        
        SS->>SS: Perform Search
        SS-->>C: Results
        
        Note over SS: Async logging
        SS->>RMQ: Publish Event: search.performed
        Note over SS,RMQ: {<br/>
        Note over SS,RMQ:   query: "laptop",<br/>
        Note over SS,RMQ:   userId: "user-123",<br/>
        Note over SS,RMQ:   sessionId: "sess-456",<br/>
        Note over SS,RMQ:   filters: {...},<br/>
        Note over SS,RMQ:   resultCount: 45,<br/>
        Note over SS,RMQ:   took: 15,<br/>
        Note over SS,RMQ:   timestamp: "..."<br/>
        Note over SS,RMQ: }
    end
    
    rect rgb(255, 250, 240)
        Note over C,ES: Log Click Event (Result Clicked)
        C->>AG: POST /api/v1/search/click
        Note over C,AG: {query, productId, position}
        
        AG->>SS: Forward Request
        
        SS->>RMQ: Publish Event: search.result_clicked
        Note over SS,RMQ: {query, productId, position, userId}
        
        SS-->>AG: 200 OK
    end
    
    rect rgb(255, 248, 240)
        Note over C,ES: Process Analytics (Background)
        RMQ->>SS: Consume Events
        
        SS->>DB: INSERT INTO search_logs (query, user_id, result_count, filters, created_at)
        
        SS->>DB: UPDATE search_analytics SET search_count = search_count + 1 WHERE query = ? AND date = ?
        
        loop For clicked results
            SS->>DB: UPDATE search_clicks SET click_count = click_count + 1 WHERE query = ? AND product_id = ?
        end
        
        SS->>ES: Index to search_analytics
        Note over SS,ES: For real-time dashboards
    end
```

## 9. Reindexing Flow (Bulk)

```mermaid
sequenceDiagram
    autonumber
    participant A as Admin App
    participant AG as API Gateway
    participant SS as Search Service
    participant PS as Product Service
    participant ES as Elasticsearch
    participant DB as Search Database
    participant RMQ as RabbitMQ

    A->>AG: POST /api/v1/admin/search/reindex
    Note over A,AG: {full: true} or {productIds: [...]}
    
    AG->>SS: Forward Request
    
    SS->>DB: INSERT INTO reindex_jobs (status, started_at)
    DB-->>SS: jobId
    
    SS-->>AG: 202 Accepted
    Note over SS,AG: {jobId, estimatedTime}
    AG-->>A: Reindex Job Started
    
    rect rgb(255, 250, 240)
        Note over SS,RMQ: Background Processing
        
        alt Full Reindex
            SS->>ES: DELETE /products
            Note over SS,ES: Clear existing index
            ES-->>SS: Deleted
            
            SS->>ES: PUT /products
            Note over SS,ES: Create index with mapping
            ES-->>SS: Created
            
            SS->>PS: Stream All Products (gRPC)
            Note over SS,PS: Batch size: 1000
            
            loop For each batch
                PS-->>SS: Products Batch
                SS->>SS: Transform to Documents
                SS->>ES: Bulk Index
                Note over SS,ES: POST /_bulk
                ES-->>SS: Indexed
                
                SS->>DB: UPDATE reindex_jobs SET processed = processed + 1000
            end
            
        else Partial Reindex
            loop For each productId
                SS->>PS: Get Product (gRPC)
                PS-->>SS: Product Data
                SS->>ES: Index Document
            end
        end
        
        SS->>DB: UPDATE reindex_jobs SET status = COMPLETED, finished_at = NOW()
        
        SS->>RMQ: Publish Event: reindex.completed
        Note over SS,RMQ: {jobId, documentsIndexed}
    end
```

## 10. Search Personalization Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant SS as Search Service
    participant ES as Elasticsearch
    participant RDS as Redis Cache
    participant US as User Service

    C->>AG: GET /api/v1/search?q=laptop
    Note over C,AG: Authorization: Bearer {token}
    
    AG->>SS: Forward Request
    
    SS->>US: Get User Preferences (gRPC)
    Note over SS,US: userId
    US-->>SS: {<br/>
    US-->>SS:   preferredCategories: ["electronics", "gadgets"],<br/>
    US-->>SS:   preferredBrands: ["asus", "dell"],<br/>
    US-->>SS:   priceRange: {min: 500, max: 3000},<br/>
    US-->>SS:   browsingHistory: ["gaming-laptop", "ultrabook"]<br/>
    US-->>SS: }
    
    SS->>RDS: GET search:boost:{userId}
    RDS-->>SS: Personal Boost Factors
    
    alt No Personalization Data
        SS->>SS: Build Standard Query
    else Has Personalization
        SS->>SS: Build Personalized Query
        Note over SS: Add boost for preferred categories
        Note over SS: {<br/>
        Note over SS:   "query": {<br/>
        Note over SS:     "function_score": {<br/>
        Note over SS:       "query": {...},<br/>
        Note over SS:       "functions": [<br/>
        Note over SS:         {"filter": {"terms": {"categoryId": ["electronics"]}}, "weight": 2},<br/>
        Note over SS:         {"filter": {"terms": {"brandId": ["asus"]}}, "weight": 1.5},<br/>
        Note over SS:         {"filter": {"range": {"price": {"gte": 500, "lte": 3000}}}, "weight": 1.2}<br/>
        Note over SS:       ],<br/>
        Note over SS:       "score_mode": "sum",<br/>
        Note over SS:       "boost_mode": "multiply"<br/>
        Note over SS:     }<br/>
        Note over SS:   }<br/>
        Note over SS: }
    end
    
    SS->>ES: POST /products/_search
    ES-->>SS: Personalized Results
    
    SS-->>AG: 200 OK
    Note over SS,AG: {results: [...], personalized: true}
    AG-->>C: Personalized Search Results
```

## 11. Category Browse Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant SS as Search Service
    participant ES as Elasticsearch
    participant PS as Product Service

    C->>AG: GET /api/v1/categories/{slug}/products
    Note over C,AG: Query params: sort, price, brand, page
    
    AG->>SS: Forward Request
    
    SS->>PS: Get Category by Slug (gRPC)
    PS-->>SS: {categoryId, name, childCategories}
    
    alt Category Not Found
        SS-->>AG: 404 Not Found
        AG-->>C: Error: Category not found
    else Category Found
        SS->>SS: Build Category Query
        Note over SS: Include subcategories if needed
        
        SS->>ES: POST /products/_search
        Note over SS,ES: {<br/>
        Note over SS,ES:   "query": {<br/>
        Note over SS,ES:     "bool": {<br/>
        Note over SS,ES:       "filter": [<br/>
        Note over SS,ES:         {"terms": {"categoryId": [categoryId, ...childIds]}}<br/>
        Note over SS,ES:       ]<br/>
        Note over SS,ES:     }<br/>
        Note over SS,ES:   },<br/>
        Note over SS,ES:   "aggs": {...}<br/>
        Note over SS,ES: }
        
        ES-->>SS: Category Products
        
        SS->>SS: Build Breadcrumb
        SS->>PS: Get Category Path (gRPC)
        PS-->>SS: [{id, name, slug}]
        
        SS-->>AG: 200 OK
        Note over SS,AG: {products: [...], category: {...}, breadcrumb: [...], facets: {...}}
        AG-->>C: Category Products
    end
```

## Elasticsearch Index Mapping

```json
{
  "mappings": {
    "properties": {
      "id": { "type": "keyword" },
      "name": {
        "type": "text",
        "analyzer": "standard",
        "fields": {
          "keyword": { "type": "keyword" },
          "suggest": { "type": "completion", "analyzer": "simple" }
        }
      },
      "slug": { "type": "keyword" },
      "description": {
        "type": "text",
        "analyzer": "standard"
      },
      "price": { "type": "scaled_float", "scaling_factor": 100 },
      "compare_price": { "type": "scaled_float", "scaling_factor": 100 },
      "totalStock": { "type": "integer" },
      "avgRating": { "type": "float" },
      "reviewCount": { "type": "integer" },
      "salesCount": { "type": "integer" },
      "categoryId": { "type": "keyword" },
      "categoryName": { "type": "keyword" },
      "brandId": { "type": "keyword" },
      "brandName": { "type": "keyword" },
      "vendorId": { "type": "keyword" },
      "vendorName": { "type": "keyword" },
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
      },
      "status": { "type": "keyword" },
      "createdAt": { "type": "date" },
      "updatedAt": { "type": "date" },
      "publishedAt": { "type": "date" },
      "suggest": {
        "type": "completion",
        "analyzer": "simple",
        "search_analyzer": "simple"
      }
    }
  },
  "settings": {
    "number_of_shards": 3,
    "number_of_replicas": 1,
    "analysis": {
      "filter": {
        "synonym_filter": {
          "type": "synonym",
          "synonyms": [
            "laptop,notebook",
            "hp,hewlett packard",
            "phone,smartphone,mobile"
          ]
        }
      },
      "analyzer": {
        "synonym_analyzer": {
          "tokenizer": "standard",
          "filter": ["lowercase", "synonym_filter"]
        }
      }
    }
  }
}
```

## Error Handling Summary

| Error Code | Description | Action |
|------------|-------------|--------|
| 400 | Invalid query parameters | Display error message |
| 503 | Elasticsearch unavailable | Show cached results or error |
| 408 | Search timeout | Show partial results |

## Performance Optimization

### Caching Strategy
| Data | Cache Key | TTL | Invalidation |
|------|-----------|-----|--------------|
| Search Results | search:results:{hash} | 1 min | Time-based |
| Suggestions | suggest:prefix:{prefix} | 5 min | On product change |
| Trending | search:trending:{date} | 1 hour | Time-based |
| Category Products | category:{id}:products:{hash} | 5 min | On product change |

### Query Optimization
- Use `filter` context for exact matches (cached)
- Use `must` for scoring queries
- Limit `size` to reasonable values (max 100)
- Use `search_after` for deep pagination
- Enable source filtering to reduce response size

### Index Optimization
- Use appropriate field types
- Disable `_source` for large documents
- Use `scaled_float` for prices
- Configure refresh interval (1 second default)
- Use index sorting for common sort patterns
