# Sequence Diagram: Product Flow

## 1. Product Creation Flow (Vendor)

```mermaid
sequenceDiagram
    autonumber
    participant V as Vendor App
    participant AG as API Gateway
    participant PS as Product Service
    participant VS as Vendor Service
    participant MS as Media Service
    participant DB as Product Database
    participant ES as Elasticsearch
    participant RMQ as RabbitMQ

    V->>AG: POST /api/v1/products
    Note over V,AG: Authorization: Bearer {vendorToken}
    Note over V,AG: {name, description, categoryId, price, stock, images, attributes}
    
    AG->>AG: Validate JWT Token
    AG->>VS: Verify Vendor Status (gRPC)
    VS-->>AG: Vendor Active
    
    AG->>PS: Forward Request
    
    PS->>PS: Validate Product Data
    PS->>PS: Validate Category Exists
    
    alt Invalid Category
        PS-->>AG: 400 Bad Request
        AG-->>V: Error: Invalid category ID
    else Valid Category
        PS->>PS: Generate SKU
        Note over PS: Format: {categoryCode}-{vendorCode}-{timestamp}
        
        PS->>MS: Validate Image URLs (gRPC)
        MS-->>PS: Images Valid
        
        PS->>PS: Generate Slug from Name
        PS->>DB: INSERT INTO products (vendor_id, sku, name, slug, ...)
        DB-->>PS: productId
        
        loop For each variant
            PS->>DB: INSERT INTO product_variants (product_id, sku, attributes, price, stock)
        end
        
        loop For each image
            PS->>DB: INSERT INTO product_images (product_id, url, position)
        end
        
        PS->>DB: INSERT INTO product_attributes (product_id, attribute_id, value)
        
        PS->>DB: Product Status = DRAFT
        
        PS->>RMQ: Publish Event: product.created
        Note over PS,RMQ: {productId, vendorId, status: draft}
        
        PS-->>AG: 201 Created
        Note over PS,AG: {productId, sku, status: draft}
        AG-->>V: Product Created (Draft)
    end
```

## 2. Product Publication Flow

```mermaid
sequenceDiagram
    autonumber
    participant V as Vendor App
    participant AG as API Gateway
    participant PS as Product Service
    participant DB as Product Database
    participant ES as Elasticsearch
    participant RMQ as RabbitMQ

    V->>AG: PUT /api/v1/products/{productId}/publish
    Note over V,AG: Authorization: Bearer {vendorToken}
    
    AG->>PS: Forward Request
    
    PS->>DB: SELECT * FROM products WHERE id = ?
    DB-->>PS: Product Record
    
    alt Product Not Found
        PS-->>AG: 404 Not Found
        AG-->>V: Error: Product not found
    else Unauthorized
        PS-->>AG: 403 Forbidden
        AG-->>V: Error: Not authorized
    else Product Found
        PS->>PS: Validate Publication Requirements
        Note over PS: Check: name, description, price, stock, images, category
        
        alt Validation Failed
            PS-->>AG: 400 Bad Request
            Note over PS,AG: {missingFields: [...]}
            AG-->>V: Error: Missing required fields
        else Validation Passed
            PS->>DB: UPDATE products SET status = ACTIVE, published_at = NOW()
            
            PS->>DB: SELECT p.*, v.name as vendor_name, c.name as category_name FROM products p JOIN vendors v ON p.vendor_id = v.id JOIN categories c ON p.category_id = c.id WHERE p.id = ?
            DB-->>PS: Full Product Data
            
            PS->>ES: Index Product Document
            Note over PS,ES: PUT /products/_doc/{productId}
            Note over PS,ES: {id, name, slug, description, price, stock, vendor, category, attributes, images}
            ES-->>PS: Indexed
            
            PS->>RMQ: Publish Event: product.published
            Note over PS,RMQ: {productId, vendorId, timestamp}
            
            PS-->>AG: 200 OK
            Note over PS,AG: {productId, status: active, publishedAt}
            AG-->>V: Product Published Successfully
        end
    end
```

## 3. Product Update Flow

```mermaid
sequenceDiagram
    autonumber
    participant V as Vendor App
    participant AG as API Gateway
    participant PS as Product Service
    participant DB as Product Database
    participant ES as Elasticsearch
    participant RMQ as RabbitMQ

    V->>AG: PUT /api/v1/products/{productId}
    Note over V,AG: {name, description, price, stock, ...}
    
    AG->>PS: Forward Request
    
    PS->>DB: SELECT * FROM products WHERE id = ? FOR UPDATE
    DB-->>PS: Product Record
    
    alt Product Not Found
        PS-->>AG: 404 Not Found
        AG-->>V: Error: Product not found
    else Product Found
        PS->>PS: Check Ownership (vendor_id matches)
        
        alt Not Owner
            PS-->>AG: 403 Forbidden
            AG-->>V: Error: Unauthorized
        else Is Owner
            PS->>DB: UPDATE products SET ... WHERE id = ?
            DB-->>PS: Updated
            
            PS->>DB: SELECT * FROM product_variants WHERE product_id = ?
            
            loop Update variants if changed
                PS->>DB: UPDATE product_variants SET ... WHERE id = ?
            end
            
            PS->>ES: Update Indexed Document
            Note over PS,ES: POST /products/_update/{productId}
            ES-->>PS: Updated
            
            PS->>RMQ: Publish Event: product.updated
            Note over PS,RMQ: {productId, changes: {...}}
            
            PS-->>AG: 200 OK
            AG-->>V: Product Updated
        end
    end
```

## 4. Product Detail Query Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant PS as Product Service
    participant VS as Vendor Service
    participant DB as Product Database
    participant RDS as Redis Cache

    C->>AG: GET /api/v1/products/{slug}
    
    AG->>PS: Forward Request
    
    PS->>RDS: GET product:slug:{slug}
    
    alt Cache Hit
        RDS-->>PS: Cached Product Data
        PS-->>AG: 200 OK (from cache)
        AG-->>C: Product Detail
    else Cache Miss
        RDS-->>PS: null
        
        PS->>DB: SELECT p.*, v.name as vendor_name, v.slug as vendor_slug FROM products p JOIN vendors v ON p.vendor_id = v.id WHERE p.slug = ? AND p.status = ACTIVE
        DB-->>PS: Product Record
        
        alt Product Not Found
            PS-->>AG: 404 Not Found
            AG-->>C: Error: Product not found
        else Product Found
            PS->>DB: SELECT * FROM product_variants WHERE product_id = ?
            DB-->>PS: Variants
            
            PS->>DB: SELECT * FROM product_images WHERE product_id = ? ORDER BY position
            DB-->>PS: Images
            
            PS->>DB: SELECT * FROM product_attributes WHERE product_id = ?
            DB-->>PS: Attributes
            
            PS->>VS: Get Vendor Rating (gRPC)
            VS-->>PS: {rating, totalReviews}
            
            PS->>PS: Assemble Response
            PS->>RDS: SETEX product:slug:{slug} 3600 {productData}
            Note over PS,RDS: Cache for 1 hour
            
            PS-->>AG: 200 OK
            Note over PS,AG: Full product details
            AG-->>C: Product Detail
        end
    end
```

## 5. Product List/Pagination Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant PS as Product Service
    participant ES as Elasticsearch
    participant DB as Product Database

    C->>AG: GET /api/v1/products?page=1&limit=20&category={id}&sort=price_asc
    Note over C,AG: Query params: filters, sort, pagination
    
    AG->>PS: Forward Request
    
    PS->>PS: Build Elasticsearch Query
    Note over PS: {bool: {must: [{term: {status: active}}, {term: {categoryId: id}}]}}
    
    PS->>ES: POST /products/_search
    Note over PS,ES: {query, from, size, sort}
    ES-->>PS: {hits: {total, hits: [{_id, _source}]}}
    
    PS->>PS: Extract Product IDs from Hits
    
    alt Need Full Data
        PS->>DB: SELECT * FROM products WHERE id IN (?) AND status = ACTIVE
        DB-->>PS: Products with pricing, stock
    end
    
    PS->>PS: Build Pagination Metadata
    Note over PS: {page, limit, total, totalPages}
    
    PS-->>AG: 200 OK
    Note over PS,AG: {products: [...], pagination: {...}}
    AG-->>C: Product List
```

## 6. Inventory Management Flow

```mermaid
sequenceDiagram
    autonumber
    participant V as Vendor App
    participant AG as API Gateway
    participant PS as Product Service
    participant DB as Product Database
    participant ES as Elasticsearch
    participant RMQ as RabbitMQ

    rect rgb(240, 255, 240)
        Note over V,RMQ: Update Stock Quantity
        V->>AG: PUT /api/v1/products/{productId}/inventory
        Note over V,AG: {variantId, quantity, operation: set|add|subtract}
        
        AG->>PS: Forward Request
        
        PS->>DB: SELECT stock FROM product_variants WHERE id = ? FOR UPDATE
        DB-->>PS: Current Stock
        
        alt Operation = set
            PS->>DB: UPDATE product_variants SET stock = ? WHERE id = ?
        else Operation = add
            PS->>DB: UPDATE product_variants SET stock = stock + ? WHERE id = ?
        else Operation = subtract
            PS->>DB: UPDATE product_variants SET stock = GREATEST(0, stock - ?) WHERE id = ?
        end
        
        DB-->>PS: Updated
        
        PS->>DB: INSERT INTO inventory_logs (variant_id, change, reason, previous_stock, new_stock)
        
        PS->>ES: Update Stock in Index
        Note over PS,ES: POST /products/_update/{productId}
        Note over PS,ES: {doc: {variants: [{id, stock}]}}
        
        PS->>RMQ: Publish Event: inventory.updated
        Note over PS,RMQ: {productId, variantId, newStock}
        
        PS-->>AG: 200 OK
        Note over PS,AG: {variantId, newStock}
        AG-->>V: Inventory Updated
    end
    
    rect rgb(255, 250, 240)
        Note over V,RMQ: Low Stock Alert
        PS->>PS: Check Stock Threshold
        
        alt Stock Below Threshold
            PS->>RMQ: Publish Event: inventory.low_stock
            Note over PS,RMQ: {productId, variantId, currentStock, threshold}
            
            Note over RMQ: Notification Service will alert vendor
        end
    end
```

## 7. Stock Reservation Flow (During Checkout)

```mermaid
sequenceDiagram
    autonumber
    participant TS as Transaction Service
    participant PS as Product Service
    participant DB as Product Database
    participant RDS as Redis Cache
    participant RMQ as RabbitMQ

    rect rgb(240, 248, 255)
        Note over TS,RMQ: Reserve Stock
        TS->>PS: Reserve Stock (gRPC)
        Note over TS,PS: {items: [{productId, variantId, quantity}]}
        
        loop For each item
            PS->>RDS: SETNX stock:reserve:{variantId}:{orderId} {quantity}
            Note over PS,RDS: TTL = 15 minutes (checkout timeout)
            
            alt Reservation Created
                RDS-->>PS: OK
                PS->>DB: UPDATE product_variants SET reserved_stock = reserved_stock + ?, stock = stock - ? WHERE id = ? AND stock >= ?
                
                alt Stock Insufficient
                    PS->>DB: ROLLBACK
                    PS->>RDS: DEL stock:reserve:{variantId}:{orderId}
                    PS-->>TS: Error: Insufficient stock for variant {id}
                else Stock Reserved
                    DB-->>PS: Reserved
                end
            else Reservation Exists
                RDS-->>PS: Conflict
                PS-->>TS: Error: Item already reserved
            end
        end
        
        PS-->>TS: Success: Stock Reserved
    end
    
    rect rgb(255, 255, 240)
        Note over TS,RMQ: Confirm Reservation (After Payment)
        TS->>PS: Confirm Reservation (gRPC)
        Note over TS,PS: {orderId}
        
        loop For each item in order
            PS->>DB: UPDATE product_variants SET reserved_stock = reserved_stock - ? WHERE id = ?
            PS->>DB: INSERT INTO inventory_logs (variant_id, change, reason, order_id)
            PS->>RDS: DEL stock:reserve:{variantId}:{orderId}
        end
        
        PS->>RMQ: Publish Event: stock.confirmed
        Note over PS,RMQ: {orderId, items: [...]}
        
        PS-->>TS: Stock Confirmed
    end
    
    rect rgb(255, 240, 240)
        Note over TS,RMQ: Release Reservation (Checkout Cancelled/Expired)
        TS->>PS: Release Reservation (gRPC)
        Note over TS,PS: {orderId}
        
        loop For each item in order
            PS->>RDS: GET stock:reserve:{variantId}:{orderId}
            RDS-->>PS: Reserved Quantity
            
            alt Reservation Exists
                PS->>DB: UPDATE product_variants SET reserved_stock = reserved_stock - ?, stock = stock + ? WHERE id = ?
                PS->>RDS: DEL stock:reserve:{variantId}:{orderId}
            end
        end
        
        PS->>RMQ: Publish Event: stock.released
        Note over PS,RMQ: {orderId, reason}
        
        PS-->>TS: Stock Released
    end
```

## 8. Product Search Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant SS as Search Service
    participant ES as Elasticsearch

    C->>AG: GET /api/v1/search?q=laptop&category=electronics&price_min=1000&price_max=5000
    Note over C,AG: Full-text search with filters
    
    AG->>SS: Forward Request
    
    SS->>SS: Build Elasticsearch Query
    Note over SS: {bool: {must: [{multi_match: {query: laptop, fields: [name^2, description]}}], filter: [{term: {categoryId: electronics}}, {range: {price: {gte: 1000, lte: 5000}}}]}}
    
    SS->>ES: POST /products/_search
    Note over SS,ES: With highlighting and aggregations
    ES-->>SS: Search Results
    Note over ES,SS: {hits: [...], aggregations: {categories, priceRanges, brands}}
    
    SS->>SS: Process Highlights
    SS->>SS: Build Facets from Aggregations
    
    SS-->>AG: 200 OK
    Note over SS,AG: {results: [...], facets: {...}, pagination: {...}}
    AG-->>C: Search Results
```

## 9. Category Management Flow

```mermaid
sequenceDiagram
    autonumber
    participant A as Admin App
    participant AG as API Gateway
    participant PS as Product Service
    participant DB as Product Database
    participant RDS as Redis Cache
    participant ES as Elasticsearch

    rect rgb(240, 255, 240)
        Note over A,ES: Create Category
        A->>AG: POST /api/v1/categories
        Note over A,AG: {name, parentId, slug, attributes}
        
        AG->>PS: Forward Request
        
        PS->>DB: SELECT * FROM categories WHERE slug = ?
        
        alt Slug Exists
            PS-->>AG: 409 Conflict
            AG-->>A: Error: Category slug already exists
        else Slug Available
            PS->>DB: INSERT INTO categories (name, slug, parent_id, level)
            
            alt Has Parent
                PS->>DB: UPDATE categories SET children_count = children_count + 1 WHERE id = ?
            end
            
            PS->>RDS: DEL categories:tree
            Note over PS,RDS: Invalidate category tree cache
            
            PS-->>AG: 201 Created
            AG-->>A: Category Created
        end
    end
    
    rect rgb(255, 250, 240)
        Note over A,ES: Get Category Tree
        A->>AG: GET /api/v1/categories/tree
        
        AG->>PS: Forward Request
        
        PS->>RDS: GET categories:tree
        
        alt Cache Hit
            RDS-->>PS: Cached Tree
            PS-->>AG: 200 OK
            AG-->>A: Category Tree
        else Cache Miss
            PS->>DB: SELECT * FROM categories ORDER BY level, position
            DB-->>PS: All Categories
            PS->>PS: Build Tree Structure
            PS->>RDS: SETEX categories:tree 86400 {tree}
            PS-->>AG: 200 OK
            AG-->>A: Category Tree
        end
    end
```

## 10. Product Review Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant PS as Product Service
    participant TS as Transaction Service
    participant DB as Product Database
    participant ES as Elasticsearch
    participant RMQ as RabbitMQ

    rect rgb(240, 255, 240)
        Note over C,RMQ: Submit Review
        C->>AG: POST /api/v1/products/{productId}/reviews
        Note over C,AG: {rating, title, comment, images}
        
        AG->>PS: Forward Request
        
        PS->>TS: Verify Purchase (gRPC)
        Note over PS,TS: Check if user bought this product
        TS-->>PS: {purchased: true, orderId}
        
        alt Not Purchased
            PS-->>AG: 403 Forbidden
            AG-->>C: Error: Only verified buyers can review
        else Purchased
            PS->>DB: SELECT * FROM product_reviews WHERE product_id = ? AND user_id = ?
            
            alt Already Reviewed
                PS-->>AG: 409 Conflict
                AG-->>C: Error: You have already reviewed this product
            else Not Reviewed
                PS->>PS: Validate Review Content
                PS->>DB: INSERT INTO product_reviews (product_id, user_id, rating, title, comment, verified_purchase)
                DB-->>PS: reviewId
                
                loop For each image
                    PS->>DB: INSERT INTO review_images (review_id, url)
                end
                
                PS->>DB: UPDATE products SET review_count = review_count + 1, rating_sum = rating_sum + ? WHERE id = ?
                PS->>DB: SELECT AVG(rating) as avg_rating FROM product_reviews WHERE product_id = ?
                
                PS->>ES: Update Product Rating in Index
                Note over PS,ES: {doc: {avgRating, reviewCount}}
                
                PS->>RMQ: Publish Event: review.created
                Note over PS,RMQ: {reviewId, productId, userId, rating}
                
                PS-->>AG: 201 Created
                AG-->>C: Review Submitted
            end
        end
    end
    
    rect rgb(255, 250, 240)
        Note over C,RMQ: Get Product Reviews
        C->>AG: GET /api/v1/products/{productId}/reviews?page=1&sort=recent
        AG->>PS: Forward Request
        
        PS->>DB: SELECT r.*, u.name as user_name FROM product_reviews r JOIN users u ON r.user_id = u.id WHERE r.product_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?
        DB-->>PS: Reviews
        
        PS->>DB: SELECT * FROM review_images WHERE review_id IN (?)
        DB-->>PS: Review Images
        
        PS-->>AG: 200 OK
        Note over PS,AG: {reviews: [...], pagination: {...}}
        AG-->>C: Product Reviews
    end
```

## 11. Product Deletion Flow

```mermaid
sequenceDiagram
    autonumber
    participant V as Vendor App
    participant AG as API Gateway
    participant PS as Product Service
    participant TS as Transaction Service
    participant DB as Product Database
    participant ES as Elasticsearch
    participant RMQ as RabbitMQ

    V->>AG: DELETE /api/v1/products/{productId}
    Note over V,AG: Authorization: Bearer {vendorToken}
    
    AG->>PS: Forward Request
    
    PS->>DB: SELECT * FROM products WHERE id = ?
    DB-->>PS: Product Record
    
    alt Product Not Found
        PS-->>AG: 404 Not Found
        AG-->>V: Error: Product not found
    else Not Owner
        PS-->>AG: 403 Forbidden
        AG-->>V: Error: Unauthorized
    else Product Has Active Orders
        PS->>TS: Check Active Orders (gRPC)
        TS-->>PS: {hasActiveOrders: true}
        PS-->>AG: 400 Bad Request
        AG-->>V: Error: Cannot delete product with active orders
    else Can Delete
        PS->>DB: UPDATE products SET status = DELETED, deleted_at = NOW() WHERE id = ?
        Note over PS,DB: Soft delete
        
        PS->>ES: Delete from Index
        Note over PS,ES: DELETE /products/_doc/{productId}
        
        PS->>RMQ: Publish Event: product.deleted
        Note over PS,RMQ: {productId, vendorId, reason}
        
        PS-->>AG: 200 OK
        AG-->>V: Product Deleted
    end
```

## 12. Bulk Product Upload Flow

```mermaid
sequenceDiagram
    autonumber
    participant V as Vendor App
    participant AG as API Gateway
    participant PS as Product Service
    participant DB as Product Database
    participant MS as Media Service
    participant RDS as Redis Cache
    participant RMQ as RabbitMQ

    V->>AG: POST /api/v1/products/bulk-upload
    Note over V,AG: Content-Type: multipart/form-data
    Note over V,AG: CSV file with product data
    
    AG->>PS: Forward Request
    
    PS->>PS: Parse CSV File
    PS->>PS: Validate CSV Structure
    
    alt Invalid CSV Format
        PS-->>AG: 400 Bad Request
        AG-->>V: Error: Invalid CSV format
    else Valid Format
        PS->>RDS: SET bulk_upload:{vendorId}:{uploadId} = {status: processing}
        
        PS-->>AG: 202 Accepted
        Note over PS,AG: {uploadId, estimatedTime}
        AG-->>V: Upload Accepted (Processing in Background)
        
        loop For each row in CSV (async)
            PS->>PS: Validate Row Data
            
            alt Row Valid
                PS->>MS: Upload Product Images
                MS-->>PS: Image URLs
                
                PS->>DB: INSERT INTO products
                PS->>DB: INSERT INTO product_variants
                
                PS->>RDS: INCR bulk_upload:{uploadId}:success
            else Row Invalid
                PS->>RDS: RPUSH bulk_upload:{uploadId}:errors {row, error}
            end
        end
        
        PS->>RMQ: Publish Event: products.bulk_upload_completed
        Note over PS,RMQ: {uploadId, vendorId, success: 95, failed: 5}
        
        Note over V: Notification sent via WebSocket/Push
    end
```

## Error Handling Summary

| Error Code | Description | Action |
|------------|-------------|--------|
| 400 | Invalid product data | Display validation errors |
| 403 | Unauthorized access | Redirect to login |
| 404 | Product not found | Show 404 page |
| 409 | Duplicate SKU/Slug | Suggest alternative |
| 422 | Stock insufficient | Show available quantity |
| 429 | Rate limit exceeded | Show retry-after |

## Caching Strategy

| Data Type | Cache Key | TTL | Invalidation |
|-----------|-----------|-----|--------------|
| Product Detail | product:slug:{slug} | 1 hour | On update/delete |
| Product List | products:list:{hash} | 5 minutes | On new product |
| Category Tree | categories:tree | 24 hours | On category change |
| Stock | stock:variant:{id} | 5 minutes | Real-time update |
| Search Results | search:{query_hash} | 1 minute | None (time-based) |

## Performance Considerations

### Database Optimization
- Index on `products(vendor_id, status)`
- Index on `products(category_id, status)`
- Index on `products(slug)` (unique)
- Composite index on `product_variants(product_id, sku)`

### Search Optimization
- Elasticsearch index with proper mapping
- N-gram tokenizer for autocomplete
- Synonym filter for better matching
- Boosting for relevance scoring

### Background Jobs
- Image processing queue
- Search index sync
- Inventory alert checks
- Bulk import processing
