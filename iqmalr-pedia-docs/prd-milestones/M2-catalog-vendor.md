# PRD Milestone M2: Catalog & Vendor Management

## Document Information

| Attribute | Value |
|-----------|-------|
| Milestone | M2 - Catalog & Vendor Management |
| Timeline | Week 4-6 (21 days) |
| Dependencies | M1 (Foundation & Auth) |
| Status | Planning |
| Owner | Product Manager |
| Last Updated | 2024-01-15 |

---

## 1. Executive Summary

Milestone M2 berfokus pada pembangunan sistem katalog produk dan manajemen vendor, yang merupakan inti dari platform e-commerce multi-vendor IqmalrPedia. Milestone ini mencakup fitur lengkap untuk vendor dalam mengelola toko dan produk mereka, serta pengalaman customer dalam menjelajahi katalog produk.

Keberhasilan M2 sangat penting karena akan menentukan kemampuan platform dalam meng-onboard vendor dan menampilkan produk kepada customer. Tim akan membangun Vendor Service dan Product Service secara paralel, dengan integrasi yang erat melalui event-driven architecture. Fokus utama adalah pada kemudahan penggunaan bagi vendor dan pengalaman browsing yang optimal bagi customer.

---

## 2. Goals & Objectives

### 2.1 Primary Goals

| Goal | Description | Success Criteria |
|------|-------------|------------------|
| G1 | Vendor onboarding system | Vendors can register, verify, and set up stores |
| G2 | Product catalog management | Vendors can CRUD products with variants |
| G3 | Category & attribute system | Hierarchical categories with dynamic attributes |
| G4 | Product discovery basics | Customers can browse and filter products |

### 2.2 Technical Objectives

| Objective | Target |
|-----------|--------|
| Product listing page load time | < 500ms |
| Product detail page load time | < 300ms |
| Image optimization | WebP format, lazy loading |
| Vendor dashboard response time | < 200ms |
| Product import success rate | > 95% |
| Test coverage | > 80% |

---

## 3. Scope

### 3.1 In Scope

#### Vendor Service
- Vendor registration & verification
- Store profile management (logo, banner, description)
- Vendor dashboard & analytics
- Staff management (multi-user access)
- Payout settings (Bank Account management)
- Store addresses (Warehouse, Return, Office)
- Vendor ratings & reviews

#### Product Service
- Product CRUD operations
- Product variants (size, color, etc.)
- Product images & gallery
- Category management (hierarchical)
- Brand management
- Dynamic product attributes (Key-Value)
- Inventory tracking
- Product status (draft, active, archived)
- Bulk import/export

#### Customer-Facing Features
- Product listing page
- Product detail page
- Category browsing
- Vendor store page
- Basic filtering (price, category, brand)
- Product reviews & ratings

### 3.2 Out of Scope (Deferred)

- Advanced search with Elasticsearch (M3)
- Product recommendations (M3)
- Shopping cart (M4)
- Checkout & payment (M4)
- Flash sales (M5)
- Admin product moderation (M6)

---

## 4. User Stories

### 4.1 Vendor Onboarding

**US-001: Vendor Registration**

| Attribute | Value |
|-----------|-------|
| As a | Business owner |
| I want to | Register my business as a vendor |
| So that | I can sell products on the platform |

**Acceptance Criteria:**
```
GIVEN I am a registered user
WHEN I navigate to "Become a Seller" page
AND I fill in business details:
  - Business name
  - Business type (Individual/Company)
  - NPWP (tax ID)
  - Business address
  - Bank account for payouts (tokenized)
  - Supporting documents (KTP, NPWP card)
THEN my vendor application is submitted
AND I receive a confirmation email
AND my application status is "Pending Verification"

GIVEN my vendor application is submitted
WHEN admin approves my documents
THEN my vendor account is activated
AND I receive welcome email with onboarding guide
AND I can access vendor dashboard
```

**US-002: Store Setup**

| Attribute | Value |
|-----------|-------|
| As a | New vendor |
| I want to | Set up my store profile |
| So that | Customers can recognize my brand |

**Acceptance Criteria:**
```
GIVEN I am a newly approved vendor
WHEN I access vendor dashboard for the first time
THEN I see a setup wizard guiding me to:
  - Upload store logo
  - Upload store banner
  - Write store description
  - Set store policies
  - Configure shipping options

GIVEN I complete store setup
WHEN I save changes
THEN my store page is live at /stores/{my-store-slug}
AND customers can view my store profile
```

### 4.2 Product Management

**US-003: Create Product**

| Attribute | Value |
|-----------|-------|
| As a | Vendor |
| I want to | Add new products to my catalog |
| So that | Customers can discover and purchase them |

**Acceptance Criteria:**
```
GIVEN I am on vendor product management page
WHEN I click "Add Product"
THEN I see product form with sections:
  - Basic Info (name, description, category)
  - Pricing (price, compare_price, cost_price)
  - Inventory (SKU, stock, low stock threshold)
  - Variants (if applicable)
  - Images (up to 10 images, drag to reorder)
  - Attributes (category-specific)
  - Shipping (weight, dimensions)

GIVEN I fill all required fields
WHEN I click "Save as Draft"
THEN product is saved with status "Draft"
AND I can preview the product
AND product is NOT visible to customers

GIVEN I fill all required fields
WHEN I click "Publish"
THEN product is validated:
  - At least 1 image uploaded
  - Valid category selected
  - Price > 0
  - Stock >= 0
AND product status changes to "Active"
AND product becomes searchable (after M3)
```

**US-004: Manage Product Variants**

| Attribute | Value |
|-----------|-------|
| As a | Vendor |
| I want to | Create product variants (size, color) |
| So that | Customers can choose the exact product they want |

**Acceptance Criteria:**
```
GIVEN I am creating/editing a product
WHEN I enable variants
THEN I can define variant options:
  - Option name (e.g., "Color", "Size")
  - Option values (e.g., "Red, Blue, Green")

GIVEN I define variant options
WHEN I generate variants
THEN system creates all combinations
AND each variant has:
  - Unique SKU
  - Individual price (optional override)
  - Individual stock
  - Individual images (optional)

GIVEN I have variants with stock
WHEN customer views product
THEN they see variant selector
AND out-of-stock variants are shown as unavailable
```

**US-005: Product Image Management**

| Attribute | Value |
|-----------|-------|
| As a | Vendor |
| I want to | Upload and organize product images |
| So that | Customers can see product from multiple angles |

**Acceptance Criteria:**
```
GIVEN I am on product image section
WHEN I upload images (up to 10)
THEN images are automatically:
  - Resized to optimal dimensions
  - Converted to WebP format
  - Watermarked (optional)
AND first image is set as primary
AND I can drag to reorder

GIVEN I have multiple images
WHEN I set a different image as primary
THEN that image appears first in gallery
AND that image is used in product listings

GIVEN I upload an image
WHEN the image contains inappropriate content
THEN the image is flagged for moderation
AND I see a warning message
```

**US-006: Bulk Product Import**

| Attribute | Value |
|-----------|-------|
| As a | Vendor |
| I want to | Import products via CSV/Excel |
| So that | I can quickly add multiple products |

**Acceptance Criteria:**
```
GIVEN I am on product management page
WHEN I click "Import Products"
THEN I can download import template
AND I can upload filled CSV file

GIVEN I upload a valid CSV file
WHEN the import completes
THEN I see import summary:
  - Successfully imported: X products
  - Failed: Y products
  - Errors list with row numbers

GIVEN there are validation errors in CSV
WHEN I view error details
THEN I see specific error messages per row
AND I can download corrected CSV
```

### 4.3 Category Management

**US-007: Category Browsing (Customer)**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Browse products by category |
| So that | I can find products I'm looking for |

**Acceptance Criteria:**
```
GIVEN I am on homepage
WHEN I view category navigation
THEN I see main categories
AND I can expand to see subcategories

GIVEN I click on a category
WHEN category page loads
THEN I see:
  - Category name and description
  - Subcategories (if any)
  - Products in this category
  - Filter options
  - Sort options
```

### 4.4 Product Discovery

**US-008: Product Listing**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Browse products with filters |
| So that | I can find products matching my criteria |

**Acceptance Criteria:**
```
GIVEN I am on product listing page
WHEN the page loads
THEN I see products in a grid (default 20 per page)
AND each product card shows:
  - Primary image
  - Product name
  - Price (with discount if applicable)
  - Average rating
  - Store name

GIVEN I apply filters:
  - Price range: Rp 100.000 - Rp 500.000
  - Category: Electronics
  - Rating: 4+ stars
WHEN I apply these filters
THEN product list updates
AND URL reflects filter state
AND I see product count matching filters

GIVEN I sort products
WHEN I select "Price: Low to High"
THEN products are re-ordered
AND sort selection is persisted
```

**US-009: Product Detail Page**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | View detailed product information |
| So that | I can make an informed purchase decision |

**Acceptance Criteria:**
```
GIVEN I am on product detail page
WHEN the page loads
THEN I see:
  - Image gallery with zoom
  - Product name
  - Price (with compare_price/discount if applicable)
  - Variant selector (if variants exist)
  - Stock status
  - Add to cart button
  - Product description (rich text)
  - Product specifications/attributes
  - Vendor info with link to store
  - Reviews section
  - Related products

GIVEN product has variants
WHEN I select a variant
THEN price updates if variant has different price
AND stock status updates
AND variant image changes (if variant has specific image)

GIVEN product is out of stock
WHEN I view the page
THEN "Add to Cart" is disabled
AND I see "Notify when available" option
```

### 4.5 Vendor Store Page

**US-010: Vendor Store Page**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | View all products from a specific vendor |
| So that | I can shop from my preferred sellers |

**Acceptance Criteria:**
```
GIVEN I navigate to vendor store page /stores/{slug}
WHEN the page loads
THEN I see:
  - Store banner and logo
  - Store name and description
  - Store rating and review count
  - Store policies (shipping, return)
  - Product categories
  - All products from this vendor
  - Filter and sort options

GIVEN I am on store page
WHEN I click "Follow Store"
THEN I receive updates from this store
AND follower count increases
```

### 4.6 Product Reviews

**US-011: Write Product Review**

| Attribute | Value |
|-----------|-------|
| As a | Customer who purchased the product |
| I want to | Write a review |
| So that | Other customers can benefit from my experience |

**Acceptance Criteria:**
```
GIVEN I purchased a product and it's delivered
WHEN I navigate to my orders
THEN I see "Write Review" button

GIVEN I click "Write Review"
WHEN I submit review with:
  - Rating (1-5 stars)
  - Review title
  - Review text (min 20 characters)
  - Up to 5 photos (optional)
THEN my review is submitted
AND review is published after moderation (if enabled)
AND I earn loyalty points (if applicable)

GIVEN I try to review a product I haven't purchased
WHEN I access the review form
THEN I see message "Only verified buyers can review"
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
       │  Vendor  │    │ Product  │    │  Media   │
       │ Service  │    │ Service  │    │ Service  │
       └────┬─────┘    └────┬─────┘    └────┬─────┘
            │               │               │
            └───────────────┼───────────────┘
                            │
              ┌─────────────┼─────────────┐
              ▼             ▼             ▼
        ┌──────────┐  ┌──────────┐  ┌──────────┐
        │PostgreSQL│  │  Redis   │  │ RabbitMQ │
        │ (Vendor/ │  │  (Cache) │  │ (Events) │
        │ Product) │  │          │  │          │
        └──────────┘  └──────────┘  └──────────┘
```

### 5.2 Database Schema

#### Vendor Service

```sql
-- Vendors table (aligned with vendor_db.vendor_stores)
CREATE TABLE vendors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL UNIQUE, -- Reference to auth_db.users.id
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    logo_url VARCHAR(500),
    banner_url VARCHAR(500),
    business_type VARCHAR(50) NOT NULL, -- 'individual', 'company'
    tax_id VARCHAR(50), -- NPWP
    status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'active', 'suspended', 'rejected'
    
    contact_email VARCHAR(255),
    contact_phone VARCHAR(20),
    
    address_line1 VARCHAR(500),
    city VARCHAR(100),
    state VARCHAR(100),
    postal_code VARCHAR(10),
    country VARCHAR(100) DEFAULT 'Indonesia',
    
    rating_avg DECIMAL(3,2) DEFAULT 0.00,
    total_reviews INTEGER DEFAULT 0,
    total_products INTEGER DEFAULT 0,
    total_sales DECIMAL(15,2) DEFAULT 0,
    
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Vendor addresses (Specific warehouse/return addresses)
CREATE TABLE vendor_addresses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL, -- 'warehouse', 'office', 'return'
    label VARCHAR(100),
    recipient_name VARCHAR(255) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    address_line1 TEXT NOT NULL,
    city VARCHAR(100),
    state VARCHAR(100),
    postal_code VARCHAR(10),
    is_default BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Vendor bank accounts (Tokenized for security)
CREATE TABLE vendor_bank_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
    bank_name VARCHAR(100) NOT NULL,
    bank_code VARCHAR(10),
    account_holder_name VARCHAR(255) NOT NULL,
    payout_account_token VARCHAR(512) NOT NULL, -- Token from Stripe/Xendit
    stripe_connected_account_id VARCHAR(255), -- For Stripe Connect (acct_...)
    last_4_digits VARCHAR(4) NOT NULL, -- Display only
    is_primary BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Vendor staff (Team management)
CREATE TABLE vendor_staff (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    role VARCHAR(50) NOT NULL, -- 'owner', 'admin', 'staff'
    permissions JSONB DEFAULT '{}',
    is_active BOOLEAN DEFAULT true,
    invited_by UUID,
    invited_at TIMESTAMP,
    joined_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Vendor verifications (Documents)
CREATE TABLE vendor_verifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
    document_type VARCHAR(50) NOT NULL, -- 'ktp', 'npwp', 'siup'
    document_url VARCHAR(500) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    rejection_reason TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);
```

#### Product Service

```sql
-- Categories table
CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    parent_id UUID REFERENCES categories(id),
    level INTEGER DEFAULT 0,
    path VARCHAR(500), -- materialized path
    icon VARCHAR(100),
    image_url VARCHAR(500),
    position INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Brands table
CREATE TABLE brands (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    logo_url VARCHAR(500),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Products table
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL,
    category_id UUID REFERENCES categories(id),
    brand_id UUID REFERENCES brands(id),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    sku VARCHAR(100) NOT NULL,
    description TEXT,
    short_description VARCHAR(500), -- Aligned with API/DB
    price DECIMAL(15,2) NOT NULL,
    compare_price DECIMAL(15,2), -- Aligned with API (formerly sale_price)
    cost_price DECIMAL(15,2),
    stock_quantity INTEGER DEFAULT 0,
    reserved_stock INTEGER DEFAULT 0,
    weight DECIMAL(8,2), -- in kg
    length DECIMAL(8,2), -- in cm
    width DECIMAL(8,2),
    height DECIMAL(8,2),
    status VARCHAR(50) DEFAULT 'draft', -- 'draft', 'pending_review', 'active', 'inactive'
    rating_avg DECIMAL(3,2) DEFAULT 0.00,
    total_reviews INTEGER DEFAULT 0,
    view_count INTEGER DEFAULT 0,
    sold_count INTEGER DEFAULT 0,
    published_at TIMESTAMPTZ,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    UNIQUE(vendor_id, slug)
);

-- Product variants
CREATE TABLE product_variants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    sku VARCHAR(100) NOT NULL,
    name VARCHAR(255),
    options JSONB NOT NULL, -- {"Color": "Red", "Size": "L"}
    price DECIMAL(15,2), -- Override product price
    compare_price DECIMAL(15,2), -- Aligned with API
    stock_quantity INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Product images
CREATE TABLE product_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    variant_id UUID REFERENCES product_variants(id) ON DELETE SET NULL,
    url VARCHAR(500) NOT NULL,
    thumbnail_url VARCHAR(500),
    position INTEGER DEFAULT 0,
    is_primary BOOLEAN DEFAULT false,
    alt_text VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Product attributes (Simple Key-Value)
CREATE TABLE product_attributes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    attribute_key VARCHAR(100) NOT NULL,
    attribute_value TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Product reviews
CREATE TABLE product_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    order_id UUID NOT NULL,
    rating INTEGER NOT NULL CHECK (rating >= 1 AND rating <= 5),
    title VARCHAR(255),
    comment TEXT,
    is_verified_purchase BOOLEAN DEFAULT true,
    helpful_count INTEGER DEFAULT 0,
    status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'approved', 'rejected'
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    UNIQUE(product_id, user_id, order_id)
);

-- Review images
CREATE TABLE review_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    review_id UUID NOT NULL REFERENCES product_reviews(id) ON DELETE CASCADE,
    url VARCHAR(500) NOT NULL,
    position INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Inventory logs
CREATE TABLE inventory_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products(id),
    variant_id UUID REFERENCES product_variants(id),
    change INTEGER NOT NULL, -- positive/negative
    reason VARCHAR(100) NOT NULL,
    previous_stock INTEGER,
    new_stock INTEGER,
    reference_type VARCHAR(50), -- 'order', 'adjustment'
    reference_id UUID,
    created_by UUID,
    created_at TIMESTAMP DEFAULT NOW()
);
```

### 5.3 API Endpoints

#### Vendor Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/vendors | Create Vendor Store (Onboarding) |
| GET | /api/v1/vendors | List Vendors (Public) |
| GET | /api/v1/vendors/:id | Get Vendor by ID |
| GET | /api/v1/vendors/slug/:slug | Get Vendor by Slug |
| PUT | /api/v1/vendors/:id | Update Vendor |
| PUT | /api/v1/vendors/:id/status | Update Vendor Status (Admin) |
| POST | /api/v1/vendors/:id/logo | Upload Logo |
| POST | /api/v1/vendors/:id/banner | Upload Banner |
| **Team Management** | | |
| GET | /api/v1/vendors/:id/users | Get Vendor Team |
| POST | /api/v1/vendors/:id/invitations | Invite Team Member |
| POST | /api/v1/invitations/:token/accept | Accept Invitation |
| PUT | /api/v1/vendors/:vendorId/users/:userId | Update Team Member Role |
| DELETE | /api/v1/vendors/:vendorId/users/:userId | Remove Team Member |
| **Bank Accounts** | | |
| GET | /api/v1/vendors/:id/bank-accounts | List Bank Accounts |
| POST | /api/v1/vendors/:id/bank-accounts | Add Bank Account |
| PUT | /api/v1/vendors/:vendorId/bank-accounts/:accountId | Update Bank Account |
| DELETE | /api/v1/vendors/:vendorId/bank-accounts/:accountId | Delete Bank Account |
| PUT | /api/v1/vendors/:vendorId/bank-accounts/:accountId/primary | Set Primary Account |
| **Addresses** | | |
| GET | /api/v1/vendors/:id/addresses | List Addresses |
| POST | /api/v1/vendors/:id/addresses | Add Address |
| PUT | /api/v1/vendors/:vendorId/addresses/:addressId | Update Address |
| DELETE | /api/v1/vendors/:vendorId/addresses/:addressId | Delete Address |
| **Dashboard** | | |
| GET | /api/v1/vendors/:id/dashboard | Get Dashboard Stats |

#### Product Endpoints (Vendor & Admin)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/products | List Products (Filter by vendor_id) |
| POST | /api/v1/products | Create Product |
| GET | /api/v1/products/:id | Get Product by ID |
| PUT | /api/v1/products/:id | Update Product |
| DELETE | /api/v1/products/:id | Delete Product |
| PUT | /api/v1/products/:id/status | Update Product Status (Admin) |
| PUT | /api/v1/products/:id/publish | Publish Product |
| PUT | /api/v1/products/:id/unpublish | Unpublish Product |
| **Variants** | | |
| GET | /api/v1/products/:id/variants | List Variants |
| POST | /api/v1/products/:id/variants | Add Variant |
| PUT | /api/v1/products/:productId/variants/:variantId | Update Variant |
| DELETE | /api/v1/products/:productId/variants/:variantId | Delete Variant |
| **Images** | | |
| GET | /api/v1/products/:id/images | List Images |
| POST | /api/v1/products/:id/images | Upload Image |
| PUT | /api/v1/products/:productId/images/:imageId | Update Image |
| DELETE | /api/v1/products/:productId/images/:imageId | Delete Image |
| PUT | /api/v1/products/:productId/images/:imageId/primary | Set Primary Image |
| **Inventory** | | |
| PUT | /api/v1/products/:id/inventory | Update Inventory |
| **Bulk Operations** | | |
| POST | /api/v1/products/import | Import Products |
| GET | /api/v1/products/import/:id | Get Import Status |
| GET | /api/v1/products/export | Export Products |

#### Product Endpoints (Customer)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/products | List Products (Public) |
| GET | /api/v1/products/slug/:slug | Get Product by Slug |
| GET | /api/v1/products/vendor/:vendorId | Get Products by Vendor |
| **Categories** | | |
| GET | /api/v1/categories | List Categories |
| GET | /api/v1/categories/tree | Get Category Tree |
| GET | /api/v1/categories/slug/:slug | Get Category by Slug |
| **Brands** | | |
| GET | /api/v1/brands | List Brands |
| GET | /api/v1/brands/slug/:slug | Get Brand by Slug |
| **Reviews** | | |
| GET | /api/v1/products/:id/reviews | List Reviews |
| POST | /api/v1/products/:id/reviews | Create Review |
| POST | /api/v1/products/:productId/reviews/:reviewId/helpful | Mark Review Helpful |

---

## 6. Dependencies

### 6.1 Technical Dependencies

| Dependency | Version | Purpose |
|------------|---------|---------|
| Gin | v1.9+ | Backend framework |
| PostgreSQL | 15.x | Primary database |
| Redis | 7.x | Caching |
| RabbitMQ | 3.12 | Event messaging |
| Cloudinary / S3 | - | Image storage |
| amqp091-go | v1.9 | Message queue library |
| encoding/csv | latest | Import/export |

### 6.2 Service Dependencies

| Service | Dependency | Reason |
|---------|------------|--------|
| Vendor Service | Auth Service | User authentication |
| Vendor Service | Media Service | Logo/banner upload |
| Product Service | Vendor Service | Vendor validation |
| Product Service | Media Service | Product images |
| Product Service | Notification Service | Stock alerts |

### 6.3 Team Dependencies

| Role | Responsibility | Availability |
|------|----------------|--------------|
| Backend Engineer (2) | Vendor & Product Services | Full |
| Frontend Engineer (2) | Vendor Dashboard, Customer pages | Full |
| QA Engineer | Testing | Week 6 |
| DevOps Engineer | Deployment | 25% |

---

## 7. Risks & Mitigations

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Image upload performance | Medium | High | Implement lazy loading, image compression, CDN |
| Bulk import failures | Medium | Medium | Validation preview, error reporting, rollback |
| Category structure changes | Low | High | Flexible hierarchy, migration scripts |
| Vendor onboarding friction | Medium | Medium | Progressive form, auto-save, clear guidance |
| Product data quality | Medium | Medium | Validation rules, moderation queue |

---

## 8. Success Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Vendor registration completion | > 70% | Analytics funnel |
| Product creation success rate | > 90% | Error tracking |
| Product page load time | < 300ms | Performance monitoring |
| Image optimization ratio | > 60% | File size comparison |
| Review submission rate | > 15% of purchases | Analytics |

---

## 9. Timeline

### Week 4: Vendor Foundation
- Day 1-2: Vendor registration & verification
- Day 3-4: Store profile management
- Day 5: Staff & bank account management

### Week 5: Product Management
- Day 1-2: Product CRUD, variants
- Day 3: Images, categories, attributes
- Day 4-5: Bulk import/export

### Week 6: Customer Features
- Day 1-2: Product listing, filtering
- Day 3: Product detail, vendor store
- Day 4: Reviews system
- Day 5: Integration testing, bug fixes

---

## 10. Acceptance Criteria

### Must Have (P0)
- [ ] Vendor can register and verify account
- [ ] Vendor can set up store profile
- [ ] Vendor can create/edit/delete products
- [ ] Vendor can manage product variants
- [ ] Vendor can upload product images
- [ ] Customer can browse products by category
- [ ] Customer can view product detail
- [ ] Customer can view vendor store page

### Should Have (P1)
- [ ] Bulk product import
- [ ] Product reviews
- [ ] Vendor analytics dashboard
- [ ] Staff management

### Nice to Have (P2)
- [ ] Product export
- [ ] Advanced inventory tracking
- [ ] Vendor follow feature

---

## 11. Sign-off

| Role | Name | Signature | Date |
|------|------|-----------|------|
| Product Manager | | | |
| Tech Lead | | | |
| QA Lead | | | |
