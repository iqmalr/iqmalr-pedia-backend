# PRD Milestone M6: Admin & Reporting

## Document Information

| Attribute | Value |
|-----------|-------|
| Milestone | M6 - Admin & Reporting |
| Timeline | Week 15-16 (14 days) |
| Dependencies | M1-M5 |
| Status | Planning |
| Owner | Product Manager |
| Last Updated | 2024-01-15 |

---

## 1. Executive Summary

Milestone M6 berfokus pada pembangunan Admin Dashboard yang komprehensif dan sistem reporting untuk platform IqmalrPedia. Admin dashboard memungkinkan tim operasional untuk mengelola platform secara efektif, sementara sistem reporting memberikan insights yang dibutuhkan untuk pengambilan keputusan bisnis.

Dashboard akan mencakup semua aspek operasional: manajemen user, vendor, produk, pesanan, promosi, dan keuangan. Sistem reporting akan menyediakan berbagai laporan operasional dan analitik dengan kemampuan export untuk keperluan bisnis. Keamanan admin dashboard menjadi prioritas dengan role-based access control dan audit logging.

---

## 2. Goals & Objectives

### 2.1 Primary Goals

| Goal | Description | Success Criteria |
|------|-------------|------------------|
| G1 | Admin dashboard | Full CRUD for all entities |
| G2 | Reporting system | 15+ report types available |
| G3 | Analytics dashboard | Real-time metrics visible |
| G4 | Moderation system | Content/approval workflows |

### 2.2 Technical Objectives

| Objective | Target |
|-----------|--------|
| Dashboard load time | < 2 seconds |
| Report generation time | < 30 seconds |
| Real-time metrics delay | < 1 minute |
| Admin action audit | 100% logged |

---

## 3. Scope

### 3.1 In Scope

#### Admin Dashboard
- Dashboard overview (KPIs, charts, alerts)
- User management (list, view, edit, ban/unban)
- Vendor management (verification, approval, suspension)
- Product management (moderation, featured, takedown)
- Order management (view, override, resolve issues)
- Promotion management (create, edit, analytics)
- Content management (banners, landing pages)
- Settings management (platform configuration)

#### Reporting System
- Sales reports (daily, weekly, monthly)
- Order reports (status, fulfillment, cancellation)
- Product reports (performance, inventory)
- Vendor reports (sales, ratings, payouts)
- Customer reports (acquisition, behavior, segments)
- Financial reports (revenue, fees, commissions)
- Promotion reports (redemption, ROI)
- Shipping reports (courier performance, delivery times)

#### Analytics
- Real-time metrics dashboard
- Sales funnel visualization
- Traffic analytics integration (Google Analytics)
- Conversion tracking
- Cohort analysis
- Revenue forecasting

#### Moderation
- Vendor verification queue
- Product approval queue
- Review moderation
- Reported content handling
- Dispute resolution

### 3.2 Out of Scope (Deferred)

- Advanced BI/ML analytics (M8)
- Custom report builder (M8)
- Multi-tenant admin (future)
- Mobile admin app (M8)

---

## 4. User Stories

### 4.1 Admin Dashboard

**US-001: Dashboard Overview**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | See platform overview at a glance |
| So that | I can monitor platform health |

**Acceptance Criteria:**
```
GIVEN I am logged in as admin
WHEN I access admin dashboard
THEN I see:
  - Today's key metrics:
    - Total revenue
    - Total orders
    - New users
    - New vendors
  - Charts:
    - Revenue trend (7/30 days)
    - Order volume trend
    - User growth trend
  - Alerts:
    - Pending verifications
    - Unresolved disputes
    - Low stock products
    - System health status
```

**US-002: User Management**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | Manage platform users |
| So that | I can maintain platform integrity |

**Acceptance Criteria:**
```
GIVEN I am in user management section
WHEN I view user list
THEN I see:
  - User table with columns:
    - Name, email, role, status
    - Registration date
    - Last activity
    - Order count
  - Search and filter options
  - Actions per user:
    - View details
    - Edit profile
    - Ban/Unban
    - Reset password

GIVEN I view user details
WHEN I click on a user
THEN I see:
  - Profile information
  - Order history
  - Addresses
  - Activity log
  - Support tickets
```

**US-003: Vendor Management**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | Manage vendors |
| So that | I can ensure quality sellers on platform |

**Acceptance Criteria:**
```
GIVEN I am in vendor management
WHEN I view vendor list
THEN I see:
  - Vendor table with status
  - Verification status
  - Rating & review count
  - Product count
  - Sales volume
  - Actions:
    - Approve/Reject application
    - Suspend/Activate
    - View details
    - Adjust commission

GIVEN vendor is pending verification
WHEN I review their documents
THEN I can:
  - View uploaded documents
  - Verify NPWP
  - Verify bank account
  - Approve or reject with reason
```

**US-004: Product Moderation**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | Moderate products |
| So that | Platform maintains product quality |

**Acceptance Criteria:**
```
GIVEN products need moderation
WHEN I access moderation queue
THEN I see products flagged for:
  - New product approval (if enabled)
  - Reported content
  - Policy violations
  - Inappropriate images

GIVEN I review a product
WHEN I take action
THEN I can:
  - Approve (publish)
  - Request changes (with notes)
  - Reject (with reason)
  - Takedown (with reason)
```

**US-005: Order Management**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | View and manage orders |
| So that | I can resolve issues |

**Acceptance Criteria:**
```
GIVEN I am in order management
WHEN I view orders
THEN I can:
  - Filter by status, date, vendor
  - Search by order number
  - View order details
  - View customer info
  - Override status (with reason)
  - Process refunds
  - Resolve disputes

GIVEN order has dispute
WHEN I handle dispute
THEN I can:
  - View customer & vendor sides
  - Request additional info
  - Make decision
  - Process refund/partial refund
  - Document resolution
```

### 4.2 Reporting

**US-006: Sales Reports**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | View sales reports |
| So that | I can track business performance |

**Acceptance Criteria:**
```
GIVEN I access sales reports
WHEN I select date range
THEN I see:
  - Total revenue
  - Total orders
  - Average order value
  - Revenue by category
  - Revenue by vendor tier
  - Top selling products
  - Top vendors
  - Revenue comparison (vs previous period)
  - Export to Excel/CSV option
```

**US-007: Vendor Reports**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | View vendor performance reports |
| So that | I can manage seller quality |

**Acceptance Criteria:**
```
GIVEN I access vendor reports
WHEN I view the report
THEN I see per vendor:
  - Total sales
  - Order count
  - Cancellation rate
  - Return rate
  - Average rating
  - Response time
  - Fulfillment time
  - Commission earned
  - Payout history
```

**US-008: Financial Reports**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | View financial reports |
| So that | I can manage platform finances |

**Acceptance Criteria:**
```
GIVEN I access financial reports
WHEN I select period
THEN I see:
  - Gross Merchandise Value (GMV)
  - Platform revenue breakdown:
    - Commission fees
    - Payment fees
    - Shipping fees (if applicable)
    - Promotion costs
  - Pending payouts
  - Completed payouts
  - Refund totals
  - Tax summary (if applicable)
```

**US-009: Customer Reports**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | Understand customer behavior |
| So that | I can improve acquisition/retention |

**Acceptance Criteria:**
```
GIVEN I access customer reports
WHEN I view the report
THEN I see:
  - New registrations trend
  - Active users (DAU, MAU)
  - Customer segments
  - Repeat purchase rate
  - Customer lifetime value (CLV)
  - Cohort retention analysis
  - Acquisition channels
```

### 4.3 Settings & Configuration

**US-010: Platform Settings**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | Configure platform settings |
| So that | I can customize platform behavior |

**Acceptance Criteria:**
```
GIVEN I access platform settings
WHEN I navigate to different sections
THEN I can configure:
  - General:
    - Platform name, logo
    - Contact information
    - Social media links
  - Commission:
    - Default commission rate
    - Category-specific rates
    - Minimum payout
  - Shipping:
    - Default courier preferences
    - Insurance settings
  - Payment:
    - Payment methods
    - Fee structures
  - Notifications:
    - Email templates
    - SMS templates
```

**US-011: Admin User Management**

| Attribute | Value |
|-----------|-------|
| As a | Super Admin |
| I want to | Manage admin users |
| So that | I can control access to admin panel |

**Acceptance Criteria:**
```
GIVEN I am a super admin
WHEN I access admin user management
THEN I can:
  - Create admin accounts
  - Assign roles:
    - Super Admin (full access)
    - Admin (most access)
    - Moderator (limited)
    - Finance (financial reports)
    - Support (customer service)
  - Set permissions per role
  - Reset passwords
  - Deactivate accounts
  - View activity logs
```

### 4.4 Notifications & Alerts

**US-012: Admin Notifications**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | Receive important notifications |
| So that | I can respond to issues quickly |

**Acceptance Criteria:**
```
GIVEN there are important events
WHEN I log into admin panel
THEN I see notifications for:
  - New vendor applications
  - Product reports
  - Customer complaints
  - Payment failures
  - System errors
  - Unusual activity alerts

GIVEN I want to configure alerts
WHEN I access notification settings
THEN I can set:
  - Alert types to receive
  - Delivery method (email, dashboard, SMS)
  - Priority levels
```

---

## 5. Technical Specifications

### 5.1 Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                     ADMIN FRONTEND (Next.js)                     │
└─────────────────────────────┬───────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      API GATEWAY                                 │
│              (Admin-only routes, RBAC)                           │
└─────────────────────────────┬───────────────────────────────────┘
                              │
    ┌─────────┬───────────────┼───────────────┬─────────┐
    ▼         ▼               ▼               ▼         ▼
┌───────┐ ┌───────┐    ┌──────────┐    ┌──────────┐ ┌───────┐
│ User  │ │Vendor │    │ Product  │    │Transaction│ │Analytics│
│Service│ │Service│    │ Service  │    │ Service  │ │Service  │
└───┬───┘ └───┬───┘    └────┬─────┘    └────┬─────┘ └───┬───┘
    │         │             │               │           │
    └─────────┴─────────────┴───────────────┴───────────┘
                              │
              ┌───────────────┼───────────────┐
              ▼               ▼               ▼
        ┌──────────┐  ┌──────────┐  ┌──────────┐
        │PostgreSQL│  │  Redis   │  │ ClickHouse│
        │          │  │          │  │ (Analytics)│
        └──────────┘  └──────────┘  └──────────┘
```

### 5.2 Admin Roles & Permissions

```javascript
const ROLES = {
  SUPER_ADMIN: {
    permissions: ['*'],
    description: 'Full system access'
  },
  ADMIN: {
    permissions: [
      'users.*', 'vendors.*', 'products.*', 'orders.*',
      'promotions.*', 'reports.view', 'settings.view'
    ],
    description: 'Platform management'
  },
  MODERATOR: {
    permissions: [
      'vendors.view', 'vendors.verify',
      'products.view', 'products.moderate',
      'orders.view', 'reports.view'
    ],
    description: 'Content moderation'
  },
  FINANCE: {
    permissions: [
      'orders.view', 'reports.*', 'payouts.*'
    ],
    description: 'Financial operations'
  },
  SUPPORT: {
    permissions: [
      'users.view', 'orders.view', 'orders.update',
      'disputes.*', 'reports.view'
    ],
    description: 'Customer support'
  }
};
```

### 5.3 Report Generation

```javascript
// Report generation service
class ReportService {
  async generateSalesReport(startDate, endDate, filters = {}) {
    const cacheKey = `report:sales:${startDate}:${endDate}:${JSON.stringify(filters)}`;
    
    // Check cache
    const cached = await redis.get(cacheKey);
    if (cached) return JSON.parse(cached);
    
    // Query data
    const orders = await this.orderRepository.findByDateRange(startDate, endDate, filters);
    
    // Calculate metrics
    const metrics = {
      totalRevenue: orders.reduce((sum, o) => sum + o.total, 0),
      totalOrders: orders.length,
      averageOrderValue: 0,
      revenueByCategory: {},
      revenueByVendor: {},
      topProducts: [],
      dailyRevenue: []
    };
    
    // Cache for 1 hour
    await redis.setex(cacheKey, 3600, JSON.stringify(metrics));
    
    return metrics;
  }
}
```

### 5.4 API Endpoints

#### Admin Dashboard
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/admin/dashboard | Dashboard overview |
| GET | /api/v1/admin/metrics | Real-time metrics |
| GET | /api/v1/admin/alerts | Active alerts |

#### User Management
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/admin/users | List users |
| GET | /api/v1/admin/users/{id} | Get user details |
| PUT | /api/v1/admin/users/{id} | Update user |
| POST | /api/v1/admin/users/{id}/ban | Ban user |
| POST | /api/v1/admin/users/{id}/unban | Unban user |

#### Vendor Management
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/admin/vendors | List vendors |
| GET | /api/v1/admin/vendors/{id} | Get vendor details |
| PUT | /api/v1/admin/vendors/{id} | Update vendor |
| POST | /api/v1/admin/vendors/{id}/approve | Approve vendor |
| POST | /api/v1/admin/vendors/{id}/reject | Reject vendor |
| POST | /api/v1/admin/vendors/{id}/suspend | Suspend vendor |

#### Reports
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/admin/reports/sales | Sales report |
| GET | /api/v1/admin/reports/orders | Order report |
| GET | /api/v1/admin/reports/vendors | Vendor report |
| GET | /api/v1/admin/reports/customers | Customer report |
| GET | /api/v1/admin/reports/financial | Financial report |
| GET | /api/v1/admin/reports/export | Export report |

---

## 6. Dependencies

### 6.1 Technical Dependencies

| Dependency | Version | Purpose |
|------------|---------|---------|
| Next.js | 14.x | Admin frontend |
| NestJS | 10.x | Backend framework |
| PostgreSQL | 15.x | Primary database |
| ClickHouse | 23.x | Analytics database |
| Redis | 7.x | Caching |
| Chart.js / Recharts | - | Data visualization |

### 6.2 Team Dependencies

| Role | Responsibility | Availability |
|------|----------------|--------------|
| Frontend Engineer (2) | Admin dashboard UI | Full |
| Backend Engineer (1) | Admin APIs, reports | Full |
| DevOps Engineer | Analytics infra | 25% |
| QA Engineer | Testing | Week 16 |

---

## 7. Risks & Mitigations

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Data overload in reports | Medium | Medium | Pagination, export options |
| Unauthorized admin access | Low | Critical | MFA, IP restrictions, audit logs |
| Report performance | Medium | Medium | Caching, async generation |
| Permission misconfiguration | Medium | High | Default deny, regular audits |

---

## 8. Success Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Admin task completion time | < 5 min avg | User tracking |
| Report generation time | < 30 sec | Performance monitoring |
| Admin user satisfaction | > 4.0/5 | Feedback survey |
| Audit log coverage | 100% | Log verification |

---

## 9. Timeline

### Week 15: Admin Dashboard
- Day 1-2: Dashboard UI, user management
- Day 3: Vendor & product management
- Day 4: Order management, moderation
- Day 5: Settings & configuration

### Week 16: Reporting
- Day 1-2: Report generation backend
- Day 3: Report UI, analytics dashboard
- Day 4: Export functionality
- Day 5: Testing & optimization

---

## 10. Acceptance Criteria

### Must Have (P0)
- [ ] Dashboard overview with KPIs
- [ ] User management (CRUD, ban)
- [ ] Vendor management (verify, suspend)
- [ ] Order viewing and management
- [ ] Sales reports
- [ ] Basic analytics

### Should Have (P1)
- [ ] Product moderation
- [ ] Financial reports
- [ ] Customer reports
- [ ] Admin notifications
- [ ] Export functionality

### Nice to Have (P2)
- [ ] Advanced analytics
- [ ] Custom dashboards
- [ ] Scheduled reports

---

## 11. Sign-off

| Role | Name | Signature | Date |
|------|------|-----------|------|
| Product Manager | | | |
| Tech Lead | | | |
| Operations Lead | | | |
