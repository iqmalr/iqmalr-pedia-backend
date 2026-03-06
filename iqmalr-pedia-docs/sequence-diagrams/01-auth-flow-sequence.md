# Sequence Diagram: Authentication Flow

## 1. User Registration Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant AS as Auth Service
    participant US as User Service
    participant DB as Auth Database
    participant UDB as User Database
    participant RMQ as RabbitMQ
    participant NS as Notification Service

    C->>AG: POST /api/v1/auth/register
    Note over C,AG: {email, password, name, phone}
    
    AG->>AS: Forward Request
    
    AS->>AS: Validate Input Format
    AS->>DB: SELECT * FROM users WHERE email = ?
    
    alt Email Already Exists
        DB-->>AS: User Found
        AS-->>AG: 409 Conflict
        AG-->>C: Error: Email already registered
    else Email Available
        DB-->>AS: No User Found
        
        AS->>AS: Hash Password (bcrypt)
        AS->>DB: INSERT INTO users (email, password_hash, role)
        DB-->>AS: User Created (user_id)
        
        AS->>US: Create User Profile (gRPC)
        US->>UDB: INSERT INTO user_profiles (user_id, name, phone)
        UDB-->>US: Profile Created
        US-->>AS: Success
        
        AS->>AS: Generate Email Verification Token
        AS->>DB: INSERT INTO verification_tokens (user_id, token, expires_at)
        
        AS->>RMQ: Publish Event: user.registered
        Note over AS,RMQ: {userId, email, name, verificationToken}
        
        RMQ->>NS: Consume Event
        NS->>NS: Prepare Welcome Email
        NS->>NS: Send Verification Email
        
        AS-->>AG: 201 Created
        Note over AS,AG: {userId, email, requiresVerification: true}
        AG-->>C: Registration Success
    end
```

## 2. User Login Flow (Email/Password)

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant AS as Auth Service
    participant DB as Auth Database
    participant RDS as Redis Cache

    C->>AG: POST /api/v1/auth/login
    Note over C,AG: {email, password, deviceInfo}
    
    AG->>AS: Forward Request
    
    AS->>AS: Validate Input
    AS->>DB: SELECT * FROM users WHERE email = ?
    
    alt User Not Found
        DB-->>AS: No Result
        AS-->>AG: 401 Unauthorized
        AG-->>C: Error: Invalid credentials
    else User Found
        DB-->>AS: User Record
        
        AS->>AS: Verify Password (bcrypt.compare)
        
        alt Invalid Password
            AS->>DB: UPDATE users SET failed_login_attempts += 1
            AS-->>AG: 401 Unauthorized
            AG-->>C: Error: Invalid credentials
        else Valid Password
            AS->>AS: Check Account Status
            
            alt Account Locked
                AS-->>AG: 423 Locked
                AG-->>C: Error: Account locked, please contact support
            else Account Active
                AS->>AS: Generate Access Token (JWT, 15min)
                AS->>AS: Generate Refresh Token (JWT, 7d)
                
                AS->>DB: UPDATE users SET failed_login_attempts = 0, last_login = NOW()
                AS->>DB: INSERT INTO refresh_tokens (user_id, token_hash, device_info, expires_at)
                
                AS->>RDS: SET user:{userId}:session:{deviceId} = sessionData
                Note over AS,RDS: TTL = 15 minutes (access token lifetime)
                
                AS-->>AG: 200 OK
                Note over AS,AG: {accessToken, refreshToken, expiresIn, user}
                AG-->>C: Login Success with Tokens
            end
        end
    end
```

## 3. OAuth Login Flow (Google)

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant AS as Auth Service
    participant GO as Google OAuth
    participant DB as Auth Database
    participant US as User Service
    participant UDB as User Database

    C->>AG: GET /api/v1/auth/google
    AG->>AS: Forward Request
    AS->>AS: Generate State Token
    AS->>DB: Store State Token
    AS-->>C: 302 Redirect to Google OAuth URL
    Note over AS,C: {clientId, redirectUri, state, scope}
    
    C->>GO: Redirect to Google Consent Screen
    User->>GO: Authenticate & Authorize
    GO-->>C: 302 Redirect to Callback URL
    Note over GO,C: {code, state}
    
    C->>AG: GET /api/v1/auth/google/callback?code={code}&state={state}
    AG->>AS: Forward Request
    
    AS->>DB: Verify State Token
    
    alt Invalid State
        AS-->>AG: 400 Bad Request
        AG-->>C: Error: Invalid state token
    else Valid State
        AS->>GO: POST /oauth2/v4/token
        Note over AS,GO: {code, clientId, clientSecret, redirectUri}
        GO-->>AS: {access_token, id_token}
        
        AS->>GO: GET /oauth2/v3/userinfo
        Note over AS,GO: Authorization: Bearer {access_token}
        GO-->>AS: {sub, email, name, picture}
        
        AS->>DB: SELECT * FROM users WHERE email = ? OR google_id = ?
        
        alt New User
            AS->>AS: Generate Random Password
            AS->>DB: INSERT INTO users (email, password_hash, role, google_id, email_verified)
            DB-->>AS: userId
            
            AS->>US: Create User Profile (gRPC)
            US->>UDB: INSERT INTO user_profiles (user_id, name, avatar_url)
            UDB-->>US: Success
            US-->>AS: Success
        else Existing User
            DB-->>AS: User Record
            AS->>DB: UPDATE users SET google_id = ? WHERE user_id = ?
        end
        
        AS->>AS: Generate Access Token
        AS->>AS: Generate Refresh Token
        AS->>DB: Store Refresh Token
        
        AS-->>AG: 302 Redirect to App
        Note over AS,AG: Set HttpOnly Cookie with tokens
        AG-->>C: Redirect to Dashboard with Success
    end
```

## 4. Token Refresh Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant AS as Auth Service
    participant DB as Auth Database
    participant RDS as Redis Cache

    C->>AG: POST /api/v1/auth/refresh
    Note over C,AG: {refreshToken} in HttpOnly Cookie
    
    AG->>AS: Forward Request
    
    AS->>AS: Verify Refresh Token Signature
    
    alt Invalid Token Signature
        AS-->>AG: 401 Unauthorized
        AG-->>C: Error: Invalid token
    else Valid Signature
        AS->>AS: Extract userId from Token
        AS->>DB: SELECT * FROM refresh_tokens WHERE user_id = ? AND token_hash = ?
        
        alt Token Not Found / Revoked
            AS->>DB: DELETE FROM refresh_tokens WHERE user_id = ?
            Note over AS,DB: Revoke all user sessions (security measure)
            AS-->>AG: 401 Unauthorized
            AG-->>C: Error: Session expired, please login again
        else Token Found
            DB-->>AS: Refresh Token Record
            
            alt Token Expired
                AS->>DB: DELETE FROM refresh_tokens WHERE id = ?
                AS-->>AG: 401 Unauthorized
                AG-->>C: Error: Session expired
            else Token Valid
                AS->>DB: DELETE FROM refresh_tokens WHERE id = ?
                Note over AS,DB: Delete old token (rotation)
                
                AS->>AS: Generate New Access Token
                AS->>AS: Generate New Refresh Token
                
                AS->>DB: INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
                
                AS->>RDS: SET user:{userId}:session = active
                Note over AS,RDS: Update session cache
                
                AS-->>AG: 200 OK
                Note over AS,AG: {accessToken, refreshToken, expiresIn}
                AG-->>C: Tokens Refreshed
            end
        end
    end
```

## 5. Logout Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant AS as Auth Service
    participant DB as Auth Database
    participant RDS as Redis Cache

    C->>AG: POST /api/v1/auth/logout
    Note over C,AG: Authorization: Bearer {accessToken}
    
    AG->>AS: Forward Request
    Note over AG,AS: Validate Access Token at Gateway
    
    AS->>AS: Decode Access Token (userId, sessionId)
    
    alt Logout Current Session
        AS->>DB: DELETE FROM refresh_tokens WHERE user_id = ? AND session_id = ?
        AS->>RDS: DEL user:{userId}:session:{sessionId}
    else Logout All Sessions
        AS->>DB: DELETE FROM refresh_tokens WHERE user_id = ?
        AS->>RDS: DEL user:{userId}:session:*
    end
    
    AS->>DB: INSERT INTO token_blacklist (token_jti, expires_at)
    Note over AS,DB: Blacklist current access token until expiry
    
    AS-->>AG: 200 OK
    AG-->>C: Logout Success
    Note over AG,C: Clear HttpOnly Cookies
```

## 6. Password Reset Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant AS as Auth Service
    participant DB as Auth Database
    participant RMQ as RabbitMQ
    participant NS as Notification Service

    rect rgb(240, 248, 255)
        Note over C,NS: Phase 1: Request Reset
        C->>AG: POST /api/v1/auth/forgot-password
        Note over C,AG: {email}
        
        AG->>AS: Forward Request
        AS->>DB: SELECT * FROM users WHERE email = ?
        
        alt User Not Found
            DB-->>AS: No Result
            AS-->>AG: 200 OK (Security: Don't reveal if email exists)
            AG-->>C: If email exists, reset link sent
        else User Found
            DB-->>AS: User Record
            AS->>AS: Generate Reset Token (random 32 bytes)
            AS->>AS: Hash Token (SHA-256)
            
            AS->>DB: DELETE FROM password_reset_tokens WHERE user_id = ?
            Note over AS,DB: Invalidate previous tokens
            
            AS->>DB: INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
            Note over AS,DB: expires_at = NOW() + 1 hour
            
            AS->>RMQ: Publish Event: password.reset_requested
            Note over AS,RMQ: {userId, email, resetToken}
            
            RMQ->>NS: Consume Event
            NS->>NS: Compose Reset Email
            NS->>C: Send Password Reset Email
            Note over NS,C: Contains reset link with token
            
            AS-->>AG: 200 OK
            AG-->>C: If email exists, reset link sent
        end
    end
    
    rect rgb(255, 250, 240)
        Note over C,NS: Phase 2: Confirm Reset
        C->>AG: POST /api/v1/auth/reset-password
        Note over C,AG: {token, newPassword}
        
        AG->>AS: Forward Request
        AS->>AS: Hash Provided Token
        AS->>DB: SELECT * FROM password_reset_tokens WHERE token_hash = ?
        
        alt Invalid Token
            AS-->>AG: 400 Bad Request
            AG-->>C: Error: Invalid or expired token
        else Valid Token
            DB-->>AS: Token Record
            
            alt Token Expired
                AS->>DB: DELETE FROM password_reset_tokens WHERE id = ?
                AS-->>AG: 400 Bad Request
                AG-->>C: Error: Token expired, please request new one
            else Token Valid
                AS->>AS: Validate Password Strength
                AS->>AS: Hash New Password (bcrypt)
                
                AS->>DB: UPDATE users SET password_hash = ?, updated_at = NOW() WHERE user_id = ?
                AS->>DB: DELETE FROM password_reset_tokens WHERE user_id = ?
                AS->>DB: DELETE FROM refresh_tokens WHERE user_id = ?
                Note over AS,DB: Invalidate all sessions
                
                AS->>RMQ: Publish Event: password.changed
                Note over AS,RMQ: {userId, timestamp}
                
                RMQ->>NS: Consume Event
                NS->>C: Send Password Changed Notification
                
                AS-->>AG: 200 OK
                AG-->>C: Password Reset Successful
            end
        end
    end
```

## 7. Email Verification Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant AS as Auth Service
    participant DB as Auth Database
    participant US as User Service

    C->>AG: POST /api/v1/auth/verify-email
    Note over C,AG: {token}
    
    AG->>AS: Forward Request
    
    AS->>AS: Hash Token
    AS->>DB: SELECT * FROM verification_tokens WHERE token_hash = ?
    
    alt Invalid Token
        AS-->>AG: 400 Bad Request
        AG-->>C: Error: Invalid verification token
    else Valid Token
        DB-->>AS: Token Record
        
        alt Token Expired
            AS->>DB: DELETE FROM verification_tokens WHERE id = ?
            AS-->>AG: 410 Gone
            AG-->>C: Error: Token expired, please request new one
        else Token Valid
            AS->>DB: UPDATE users SET email_verified = true, updated_at = NOW() WHERE user_id = ?
            AS->>DB: DELETE FROM verification_tokens WHERE id = ?
            
            AS->>US: Update User Profile Status (gRPC)
            US-->>AS: Success
            
            AS-->>AG: 200 OK
            Note over AS,AG: {verified: true, message}
            AG-->>C: Email Verified Successfully
        end
    end
```

## 8. Session Management Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant AS as Auth Service
    participant DB as Auth Database

    C->>AG: GET /api/v1/auth/sessions
    Note over C,AG: Authorization: Bearer {accessToken}
    
    AG->>AS: Forward Request
    
    AS->>AS: Decode Access Token (userId)
    AS->>DB: SELECT id, device_info, ip_address, created_at, expires_at FROM refresh_tokens WHERE user_id = ? ORDER BY created_at DESC
    
    DB-->>AS: List of Sessions
    
    AS-->>AG: 200 OK
    Note over AS,AG: {sessions: [{id, deviceName, ipAddress, lastActive, isCurrent}]}
    AG-->>C: Sessions List
    
    Note over C,DB: Revoke Specific Session
    C->>AG: DELETE /api/v1/auth/sessions/{sessionId}
    AG->>AS: Forward Request
    
    AS->>DB: DELETE FROM refresh_tokens WHERE id = ? AND user_id = ?
    DB-->>AS: Deleted
    
    AS-->>AG: 200 OK
    AG-->>C: Session Revoked
```

## 9. Two-Factor Authentication Setup Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant AS as Auth Service
    participant DB as Auth Database

    rect rgb(240, 255, 240)
        Note over C,DB: Setup 2FA
        C->>AG: POST /api/v1/auth/2fa/setup
        Note over C,AG: Authorization: Bearer {accessToken}
        
        AG->>AS: Forward Request
        AS->>DB: SELECT * FROM users WHERE user_id = ?
        DB-->>AS: User Record
        
        AS->>AS: Generate TOTP Secret (base32)
        AS->>AS: Generate QR Code URL
        Note over AS: otpauth://totp/IqmalrPedia:{email}?secret={secret}&issuer=IqmalrPedia
        
        AS->>DB: UPDATE users SET two_factor_secret = ?, two_factor_enabled = false WHERE user_id = ?
        
        AS-->>AG: 200 OK
        Note over AS,AG: {secret, qrCodeUrl, recoveryCodes}
        AG-->>C: Display QR Code for Authenticator App
    end
    
    rect rgb(255, 255, 240)
        Note over C,DB: Verify & Enable 2FA
        C->>AG: POST /api/v1/auth/2fa/verify
        Note over C,AG: {code}
        
        AG->>AS: Forward Request
        AS->>DB: SELECT two_factor_secret FROM users WHERE user_id = ?
        DB-->>AS: Secret
        
        AS->>AS: Verify TOTP Code
        Note over AS: Compare code with expected value using secret
        
        alt Invalid Code
            AS-->>AG: 400 Bad Request
            AG-->>C: Error: Invalid verification code
        else Valid Code
            AS->>DB: UPDATE users SET two_factor_enabled = true WHERE user_id = ?
            AS->>AS: Generate Recovery Codes (8 codes)
            AS->>DB: INSERT INTO recovery_codes (user_id, code_hash, used)
            
            AS-->>AG: 200 OK
            Note over AS,AG: {enabled: true, recoveryCodes: [...]}
            AG-->>C: 2FA Enabled Successfully
        end
    end
```

## 10. Login with 2FA Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant AS as Auth Service
    participant DB as Auth Database

    C->>AG: POST /api/v1/auth/login
    Note over C,AG: {email, password}
    
    AG->>AS: Forward Request
    AS->>DB: SELECT * FROM users WHERE email = ?
    DB-->>AS: User Record
    
    AS->>AS: Verify Password
    
    alt Invalid Password
        AS-->>AG: 401 Unauthorized
        AG-->>C: Error: Invalid credentials
    else Valid Password
        AS->>DB: Check two_factor_enabled
        
        alt 2FA Disabled
            AS->>AS: Generate Tokens
            AS->>DB: Store Refresh Token
            AS-->>AG: 200 OK
            Note over AS,AG: {accessToken, refreshToken}
            AG-->>C: Login Success
        else 2FA Enabled
            AS->>AS: Generate Temporary Token (5 min)
            AS->>DB: Store Temporary Token
            AS-->>AG: 200 OK
            Note over AS,AG: {requires2FA: true, tempToken}
            AG-->>C: 2FA Required
            
            C->>AG: POST /api/v1/auth/2fa/validate
            Note over C,AG: {tempToken, code}
            
            AG->>AS: Forward Request
            AS->>DB: Validate Temp Token
            
            alt Temp Token Invalid
                AS-->>AG: 401 Unauthorized
                AG-->>C: Error: Session expired
            else Valid Temp Token
                AS->>DB: Get 2FA Secret
                AS->>AS: Verify TOTP Code
                
                alt Invalid Code
                    AS->>DB: Increment failed_attempts
                    AS-->>AG: 400 Bad Request
                    AG-->>C: Error: Invalid code
                else Valid Code
                    AS->>AS: Generate Access Token
                    AS->>AS: Generate Refresh Token
                    AS->>DB: Store Refresh Token
                    AS->>DB: Delete Temp Token
                    
                    AS-->>AG: 200 OK
                    Note over AS,AG: {accessToken, refreshToken}
                    AG-->>C: Login Success
                end
            end
        end
    end
```

## Error Handling Summary

| Error Code | Description | Action |
|------------|-------------|--------|
| 400 | Invalid input format | Display validation errors |
| 401 | Invalid credentials/token | Redirect to login |
| 403 | Account locked/banned | Show support contact |
| 409 | Email already exists | Suggest login or password reset |
| 410 | Token expired | Request new verification |
| 423 | Account locked | Contact support message |
| 429 | Too many attempts | Show cooldown timer |

## Security Considerations

### Token Security
- **Access Token**: JWT signed with RS256, 15-minute expiry
- **Refresh Token**: Random 256-bit token, stored hashed, 7-day expiry
- **Token Rotation**: New refresh token issued on each refresh
- **Token Binding**: Device fingerprint and IP address binding

### Rate Limiting
| Endpoint | Limit | Window |
|----------|-------|--------|
| POST /auth/login | 5 attempts | 15 minutes |
| POST /auth/register | 3 attempts | 1 hour |
| POST /auth/forgot-password | 3 attempts | 1 hour |
| POST /auth/2fa/validate | 5 attempts | 5 minutes |

### Audit Logging
All authentication events are logged to `auth_audit_logs` table:
- Login attempts (success/failure)
- Token refresh
- Password changes
- 2FA enable/disable
- Session revocation
