# PRD Milestone M1: Foundation & Authentication

## Document Information

| Attribute | Value |
|-----------|-------|
| Milestone | M1 - Foundation & Authentication |
| Timeline | Week 1-3 (21 days) |
| Status | Planning |
| Owner | Product Manager |
| Last Updated | 2024-01-15 |

---

## 1. Executive Summary

Milestone M1 adalah fondasi utama dari platform IqmalrPedia. Milestone ini mencakup pembangunan infrastruktur dasar, arsitektur microservices, dan sistem autentikasi yang aman. Keberhasilan M1 sangat kritis karena akan menjadi landasan untuk semua milestone selanjutnya.

Target utama M1 adalah membangun sistem yang dapat menangani registrasi, login, dan manajemen sesi pengguna dengan aman, sekaligus menyiapkan infrastruktur yang scalable untuk pengembangan fitur-fitur selanjutnya. Tim akan fokus pada tiga area utama: infrastruktur cloud, Auth Service, dan User Service, dengan pendekatan "security-first" yang memastikan setiap komponen dibangun dengan standar keamanan tinggi dari awal.

---

## 2. Goals & Objectives

### 2.1 Primary Goals

| Goal | Description | Success Criteria |
|------|-------------|------------------|
| G1 | Establish microservices infrastructure | All 9 services scaffolded, running in Kubernetes |
| G2 | Implement secure authentication system | OAuth 2.0 + JWT working, penetration test passed |
| G3 | Build user management foundation | CRUD operations for users, profiles, addresses |
| G4 | Set up CI/CD pipeline | Automated testing & deployment to staging |

### 2.2 Technical Objectives

| Objective | Target |
|-----------|--------|
| Service uptime | 99.9% availability |
| API response time | < 200ms for auth endpoints |
| Authentication success rate | > 99% for valid credentials |
| Security vulnerabilities | 0 critical, 0 high |
| Test coverage | > 80% for auth service |

---

## 3. Scope

### 3.1 In Scope

#### Infrastructure Setup
- Kubernetes cluster configuration (EKS/GKE)
- Database provisioning (PostgreSQL instances)
- Redis cache cluster
- RabbitMQ message broker
- API Gateway (Kong/Nginx)
- Service mesh (Istio) - optional for M1
- Monitoring stack (Prometheus, Grafana, Loki)
- CI/CD pipeline (GitHub Actions/GitLab CI)

#### Auth Service
- User registration (email/password)
- Email verification
- Login with email/password
- OAuth 2.0 integration (Google, optional: Facebook)
- JWT token generation & validation
- Refresh token rotation
- Password reset flow
- Session management
- Two-factor authentication (TOTP)
- Account lockout mechanism
- Audit logging

#### User Service
- User profile management
- Multiple address management
- User preferences
- Avatar upload
- Account settings

#### Shared Libraries
- Common utilities package
- Authentication middleware
- Logging utilities
- Error handling framework
- Database connection pooling
- gRPC client/server utilities

### 3.2 Out of Scope (Deferred to Later Milestones)

- Vendor registration & management (M2)
- Product catalog features (M2)
- Search functionality (M3)
- Payment integration (M4)
- Admin dashboard (M6)
- Mobile applications (M8)
- Advanced security features (device fingerprinting, risk scoring)

---

## 4. User Stories

### 4.1 Authentication - Registration

**US-001: Email Registration**

| Attribute | Value |
|-----------|-------|
| As a | New customer |
| I want to | Register an account using my email |
| So that | I can access the platform features |

**Acceptance Criteria:**
```
GIVEN I am a new user on the registration page
WHEN I enter valid email, password, and personal details
AND I agree to the terms of service
THEN my account is created with status "unverified"
AND I receive a verification email within 30 seconds
AND I see a success message with instructions to verify

GIVEN I try to register with an existing email
WHEN I submit the registration form
THEN I see an error message "Email already registered"
AND I am offered a link to login or reset password

GIVEN I try to register with a weak password
WHEN I submit the form
THEN I see validation error explaining password requirements:
  - Minimum 8 characters
  - At least 1 uppercase letter
  - At least 1 lowercase letter
  - At least 1 number
  - At least 1 special character
```

**US-002: Email Verification**

| Attribute | Value |
|-----------|-------|
| As a | Newly registered user |
| I want to | Verify my email address |
| So that | I can fully access my account |

**Acceptance Criteria:**
```
GIVEN I have a pending email verification
WHEN I click the verification link in the email
THEN my account status changes to "verified"
AND I am redirected to the login page
AND I see a success message "Email verified successfully"

GIVEN the verification link has expired (after 24 hours)
WHEN I click the link
THEN I see an error message "Link expired"
AND I am offered to request a new verification email
```

### 4.2 Authentication - Login

**US-003: Email/Password Login**

| Attribute | Value |
|-----------|-------|
| As a | Registered user |
| I want to | Login with my email and password |
| So that | I can access my account securely |

**Acceptance Criteria:**
```
GIVEN I am a registered user with verified email
WHEN I enter correct email and password
THEN I receive access token and refresh token
AND I am redirected to my dashboard
AND my login is logged in audit trail

GIVEN I enter incorrect password
WHEN I submit the login form
THEN I see error "Invalid email or password"
AND failed attempt counter is incremented
AND after 5 failed attempts, my account is locked for 15 minutes

GIVEN my account is locked
WHEN I try to login
THEN I see message "Account temporarily locked"
AND I am offered to unlock via email or contact support
```

**US-004: OAuth Login (Google)**

| Attribute | Value |
|-----------|-------|
| As a | User |
| I want to | Login using my Google account |
| So that | I can register/login quickly without password |

**Acceptance Criteria:**
```
GIVEN I click "Login with Google"
WHEN I complete Google OAuth flow successfully
THEN I am logged into the platform
AND if new user, my account is created automatically
AND my profile is populated with Google data (name, avatar)

GIVEN I already have an account with same email
WHEN I login with Google
THEN my accounts are linked
AND I can login with either method
```

**US-005: Two-Factor Authentication**

| Attribute | Value |
|-----------|-------|
| As a | Security-conscious user |
| I want to | Enable two-factor authentication |
| So that | My account is protected from unauthorized access |

**Acceptance Criteria:**
```
GIVEN I am logged into my account
WHEN I navigate to security settings
AND I enable 2FA
THEN I see a QR code to scan with authenticator app
AND after scanning, I enter verification code
AND my 2FA is enabled

GIVEN 2FA is enabled for my account
WHEN I login with correct credentials
THEN I am prompted for 2FA code
AND after entering valid code, I am logged in
AND if I enter wrong code 3 times, my session is terminated
```

### 4.3 User Profile Management

**US-006: Profile Management**

| Attribute | Value |
|-----------|-------|
| As a | Authenticated user |
| I want to | Update my profile information |
| So that | My account reflects my current details |

**Acceptance Criteria:**
```
GIVEN I am on my profile page
WHEN I update my name, phone number, or avatar
AND I save the changes
THEN my profile is updated
AND I see a success message
AND the changes are reflected immediately

GIVEN I upload a new avatar
WHEN the upload completes
THEN my avatar is processed (resized, cropped)
AND I see the new avatar on my profile
AND old avatar is deleted
```

**US-007: Address Management**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Manage multiple shipping addresses |
| So that | I can choose different delivery locations |

**Acceptance Criteria:**
```
GIVEN I am on my addresses page
WHEN I add a new address with all required fields
AND I mark it as default
THEN the address is saved
AND it becomes my default shipping address

GIVEN I have multiple addresses
WHEN I delete an address
THEN it is removed from my list
AND if it was default, another address becomes default
```

### 4.4 Password Management

**US-008: Password Reset**

| Attribute | Value |
|-----------|-------|
| As a | User who forgot password |
| I want to | Reset my password via email |
| So that | I can regain access to my account |

**Acceptance Criteria:**
```
GIVEN I click "Forgot Password"
WHEN I enter my registered email
THEN I receive password reset email within 30 seconds
AND the reset link expires in 1 hour

GIVEN I have a valid reset link
WHEN I enter a new password meeting requirements
THEN my password is updated
AND all my active sessions are terminated
AND I receive a notification email about password change
```

---

## 5. Technical Specifications

### 5.1 Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        CLIENT APPLICATIONS                       │
│         (Web App - Next.js | Mobile App - React Native)         │
└─────────────────────────────┬───────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      API GATEWAY (Kong)                          │
│   - Rate Limiting  - Authentication  - Request Routing           │
└─────────────────────────────┬───────────────────────────────────┘
                              │
              ┌───────────────┼───────────────┐
              ▼               ▼               ▼
       ┌──────────┐    ┌──────────┐    ┌──────────┐
       │   Auth   │    │   User   │    │  Media   │
       │ Service  │    │ Service  │    │ Service  │
       └────┬─────┘    └────┬─────┘    └────┬─────┘
            │               │               │
            └───────────────┼───────────────┘
                            │
              ┌─────────────┼─────────────┐
              ▼             ▼             ▼
        ┌──────────┐  ┌──────────┐  ┌──────────┐
        │PostgreSQL│  │  Redis   │  │ RabbitMQ │
        │  (Auth)  │  │  (Cache) │  │  (Queue) │
        └──────────┘  └──────────┘  └──────────┘
```

### 5.2 Database Schema (Auth Service)

```sql
-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'customer',
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    email_verified BOOLEAN DEFAULT false,
    google_id VARCHAR(255) UNIQUE,
    failed_login_attempts INTEGER DEFAULT 0,
    locked_until TIMESTAMP,
    last_login TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Refresh tokens table
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    device_info JSONB,
    ip_address VARCHAR(45),
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Verification tokens table
CREATE TABLE verification_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL, -- 'email_verification', 'password_reset'
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Two-factor authentication
CREATE TABLE user_2fa (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    secret VARCHAR(255) NOT NULL,
    enabled BOOLEAN DEFAULT false,
    backup_codes TEXT[],
    created_at TIMESTAMP DEFAULT NOW()
);

-- Audit logs
CREATE TABLE auth_audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    action VARCHAR(100) NOT NULL,
    ip_address VARCHAR(45),
    user_agent TEXT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_hash ON refresh_tokens(token_hash);
CREATE INDEX idx_auth_logs_user ON auth_audit_logs(user_id);
CREATE INDEX idx_auth_logs_created ON auth_audit_logs(created_at);
```

### 5.3 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/auth/register | User registration |
| POST | /api/v1/auth/verify-email | Email verification |
| POST | /api/v1/auth/resend-verification | Resend verification email |
| POST | /api/v1/auth/login | Email/password login |
| POST | /api/v1/auth/google | Google OAuth initiate |
| GET | /api/v1/auth/google/callback | Google OAuth callback |
| POST | /api/v1/auth/refresh | Refresh access token |
| POST | /api/v1/auth/logout | Logout current session |
| POST | /api/v1/auth/logout-all | Logout all sessions |
| POST | /api/v1/auth/forgot-password | Request password reset |
| POST | /api/v1/auth/reset-password | Reset password |
| GET | /api/v1/auth/sessions | List active sessions |
| DELETE | /api/v1/auth/sessions/{id} | Revoke specific session |
| POST | /api/v1/auth/2fa/setup | Setup 2FA |
| POST | /api/v1/auth/2fa/verify | Verify and enable 2FA |
| POST | /api/v1/auth/2fa/validate | Validate 2FA code |
| GET | /api/v1/users/me | Get current user profile |
| PUT | /api/v1/users/me | Update profile |
| POST | /api/v1/users/me/avatar | Upload avatar |
| GET | /api/v1/users/me/addresses | List addresses |
| POST | /api/v1/users/me/addresses | Add address |
| PUT | /api/v1/users/me/addresses/{id} | Update address |
| DELETE | /api/v1/users/me/addresses/{id} | Delete address |

### 5.4 Security Requirements

#### Password Security
- Bcrypt hashing with cost factor 12
- Password strength validation (zxcvbn score ≥ 3)
- Check against known breached passwords (HaveIBeenPwned API)
- No password in logs or responses

#### Token Security
- JWT signed with RS256 (asymmetric)
- Access token: 15 minutes expiry
- Refresh token: 7 days expiry, single-use with rotation
- Token binding to device fingerprint
- Secure HttpOnly, SameSite cookies for web

#### Rate Limiting
| Endpoint | Limit | Window |
|----------|-------|--------|
| POST /auth/login | 5 | 15 minutes |
| POST /auth/register | 3 | 1 hour |
| POST /auth/forgot-password | 3 | 1 hour |
| POST /auth/2fa/validate | 5 | 5 minutes |

#### Input Validation
- Email: RFC 5322 compliant
- Password: 8-128 characters, complexity rules
- Phone: International format (E.164)
- All inputs sanitized against XSS
- SQL injection prevention via parameterized queries

---

## 6. Dependencies

### 6.1 Technical Dependencies

| Dependency | Version | Purpose |
|------------|---------|---------|
| Go (Golang) | 1.22+ | Runtime environment |
| Gin | v1.9+ | Backend framework |
| PostgreSQL | 15.x | Primary database |
| Redis | 7.x | Cache, session store |
| RabbitMQ | 3.12 | Message broker |
| Kubernetes | 1.28 | Container orchestration |
| Kong | 3.x | API Gateway |
| golang-jwt/jwt | v5 | JWT handling |
| golang.org/x/crypto | latest | Password hashing (bcrypt) |
| Google Wire | v0.5 | Dependency injection |
| class-validator | 0.14.x | Input validation |

### 6.2 External Services

| Service | Purpose | Integration |
|---------|---------|-------------|
| Google OAuth | Social login | OAuth 2.0 |
| SendGrid | Transactional email | REST API |
| Cloudinary | Media storage | REST API |
| Sentry | Error tracking | SDK |
| Datadog | Monitoring | Agent |

### 6.3 Team Dependencies

| Role | Responsibility | Availability |
|------|----------------|--------------|
| Backend Engineer (2) | Auth Service, User Service | Full |
| DevOps Engineer | Infrastructure setup | 50% |
| Frontend Engineer | Login/Register UI | Week 2-3 |
| QA Engineer | Testing | Week 3 |
| Security Engineer | Security review | Week 3 |

---

## 7. Risks & Mitigations

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| OAuth provider downtime | Low | High | Implement fallback to email/password; cache tokens |
| Database migration issues | Medium | High | Staged rollout, rollback scripts, backup strategy |
| Security vulnerabilities | Medium | Critical | Security review, penetration testing, bug bounty |
| Scope creep | Medium | Medium | Strict acceptance criteria, change control process |
| Key person dependency | Medium | Medium | Documentation, knowledge sharing, pair programming |
| Third-party service changes | Low | Medium | Abstract integration layer, monitor deprecations |
| Performance bottlenecks | Medium | Medium | Load testing, caching strategy, database optimization |

---

## 8. Success Metrics

### 8.1 Key Performance Indicators (KPIs)

| Metric | Target | Measurement |
|--------|--------|-------------|
| Registration completion rate | > 85% | Analytics funnel |
| Login success rate | > 99% | Service metrics |
| Average login time | < 2 seconds | Performance monitoring |
| Email delivery time | < 30 seconds | Email service metrics |
| System uptime | 99.9% | Monitoring dashboard |
| Error rate | < 0.1% | Application logs |
| Test coverage | > 80% | CI/CD reports |

### 8.2 Security Metrics

| Metric | Target |
|--------|--------|
| Critical vulnerabilities | 0 |
| High vulnerabilities | 0 |
| Failed login lockout effectiveness | 100% |
| 2FA adoption rate | > 20% (after launch) |

---

## 9. Timeline & Milestones

### 9.1 Week 1: Infrastructure & Foundation

| Day | Tasks | Deliverables |
|-----|-------|--------------|
| 1-2 | Kubernetes cluster setup, database provisioning | Running cluster, DB connections |
| 3-4 | API Gateway configuration, service scaffolding | Gateway routes, service templates |
| 5 | CI/CD pipeline, monitoring setup | Automated builds, dashboards |

### 9.2 Week 2: Core Authentication

| Day | Tasks | Deliverables |
|-----|-------|--------------|
| 1-2 | Registration flow, email verification | Working registration |
| 3-4 | Login flow, JWT implementation | Working login |
| 5 | OAuth integration (Google) | Google login working |

### 9.3 Week 3: User Management & Polish

| Day | Tasks | Deliverables |
|-----|-------|--------------|
| 1-2 | User profile, addresses | Profile management complete |
| 3 | Password reset, 2FA | Security features complete |
| 4 | Integration testing, bug fixes | Test suite passing |
| 5 | Security review, deployment prep | Ready for staging |

---

## 10. Acceptance Criteria for Milestone Completion

### Must Have (P0)
- [ ] User can register with email/password
- [ ] User can verify email address
- [ ] User can login with email/password
- [ ] User can login with Google OAuth
- [ ] User can reset password
- [ ] User can manage profile and addresses
- [ ] All endpoints have proper error handling
- [ ] Rate limiting implemented
- [ ] Security audit passed
- [ ] Test coverage > 80%

### Should Have (P1)
- [ ] Two-factor authentication
- [ ] Session management UI
- [ ] Account lockout mechanism
- [ ] Audit logging

### Nice to Have (P2)
- [ ] Facebook OAuth
- [ ] Device fingerprinting
- [ ] Advanced security analytics

---

## 11. Testing Strategy

### 11.1 Unit Tests
- Service layer methods
- Utility functions
- Validation logic
- Token generation/validation

### 11.2 Integration Tests
- API endpoint testing
- Database operations
- Cache operations
- Message queue operations

### 11.3 End-to-End Tests
- Complete registration flow
- Complete login flow
- Password reset flow
- OAuth flow

### 11.4 Security Tests
- OWASP Top 10
- SQL injection attempts
- XSS attempts
- CSRF protection
- Token manipulation
- Rate limiting effectiveness

---

## 12. Deployment Plan

### 12.1 Environments

| Environment | Purpose | URL |
|-------------|---------|-----|
| Development | Feature development | dev.iqmalrpedia.com |
| Staging | Integration testing | staging.iqmalrpedia.com |
| Production | Live system | iqmalrpedia.com |

### 12.2 Deployment Process
1. Code review approval (2 reviewers)
2. Automated tests pass
3. Security scan pass
4. Deploy to staging
5. QA testing
6. Deploy to production (blue-green)
7. Smoke tests
8. Monitor for 24 hours

---

## 13. Documentation Requirements

- [ ] API documentation (OpenAPI/Swagger)
- [ ] Architecture decision records
- [ ] Runbook for operations
- [ ] Security documentation
- [ ] Onboarding guide for developers
- [ ] Database schema documentation

---

## 14. Sign-off

| Role | Name | Signature | Date |
|------|------|-----------|------|
| Product Manager | | | |
| Tech Lead | | | |
| Security Lead | | | |
| QA Lead | | | |
