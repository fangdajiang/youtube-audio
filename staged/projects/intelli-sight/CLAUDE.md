# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

IntelliSight is a Spring Boot backend service providing:
- **Image OCR** and text translation (OpenAI/Gemini)
- **OAuth login** (Google, Apple)
- **Email verification** and password reset
- **Multi-tier user management** with quotas and rate limiting
- **Account deletion** and privacy compliance (iOS App Store compliant)
- **BigDaddy Guardianship Subsystem**: Device binding, screenshot AI review pipeline & sensitivity gating, device app rules (Blacklist, Watchlist, Work App), whitelist with anti-poisoning safeguards, and daily AI digest reports

## General Rules
- Always respond in Chinese.
- Don't create documents(markdown etc.) after modifications.
- Try to avoid writing compatibility patches or historical platform branches.
- Change discussions are centered on user value and system stability, and do not proliferate extraneous information.
- Don't program defensively.

**Frontend Path**: `/Users/fangdajiang/projects/photo-talks`, `/Users/fangdajiang/projects/ReTagger`, and `/Users/fangdajiang/projects/big-daddy/big-daddy-dashboard`

## Architecture

### Core Components
- **Controllers**: HTTP requests (`controller/`, including `BigDaddy*Controller`)
- **Services**: Business logic (`service/`, including OCR/AI and `service/bigdaddy/` review & rule services)
- **Repositories**: Data access (`repository/`, JPA repositories)
- **DTOs**: API communication (`dto/`, including `BigDaddyDtos`)
- **Entities**: Database mapping (`entity/`, including `entity/bigdaddy/`)
- **Security**: Authentication (`security/`, JWT & ownership checks)

### Database (MySQL)
- `users`: User accounts with OAuth support
- `accounts`: Quotas and limits
- `auth_tokens`: Device tokens for non-registered users
- `email_verification_tokens`: Email verification and password reset
- `request_logs`: API usage tracking
- `quota_config`: Dynamic system configuration
- `account_deletion_logs`: Account deletion audit logs (iOS compliance)
- `operation_logs`: System operation audit logs
- `proxy_servers`: Proxy server configuration
- `bigdaddy_devices`: Device binding and fingerprint mapping
- `bigdaddy_device_configs`: Device guardianship and screenshot AI review settings
- `bigdaddy_screenshot_review`: AI review decisions, evidence, and audit logs
- `bigdaddy_ai_review_allowlist`: Per-device AI review bypass allowlist (with browser safeguards)
- `bigdaddy_device_app_rules`: Per-device app guard rules (BLACKLIST, WATCHLIST, WORK_APP)
- `bigdaddy_app_catalog`: Global application categorization directory

## Development Commands

### Build and Run
```bash
mvn clean compile    # Clean and compile
mvn test            # Run tests
mvn spring-boot:run # Run application locally
```

### Docker
```bash
docker-compose up -d    # Start all services
docker-compose down     # Stop services
docker-compose logs -f app  # View logs
```

### Deployment
Production runs on a single host (159.195.112.168, master role) from `/root/intelli-sight`, using `/root/intelli-sight/.env`. MySQL + phpMyAdmin (`docker-compose-from-sync-db.yml`) and Redis (`docker-compose-redis.yml`) run from the same directory and share the `intelli-sight` compose project with the app: never pass `--remove-orphans`.
```bash
# First install on a new host (Ubuntu, Debian, CentOS, RHEL, AlmaLinux, Rocky Linux); prepare /root/.env first
curl -fsSL https://raw.githubusercontent.com/fangdajiang/intelli-sight/main/quick-deploy.sh | sudo bash

# Update an existing host: git pull --ff-only, build the image while the old container serves, then replace it
sudo bash /root/intelli-sight/quick-deploy.sh update
docker logs -f --tail 200 intelli-sight-app
```

### Database
```bash
# Initialize a NEW EMPTY database (WARNING: Drops all data!)
mysql -u root -p intelli_sight < src/main/resources/db/init.sql
```

Schema changes go in `src/main/resources/db/flyway/V<yyyy.MM.dd.N>__<description>.sql` and are applied by Flyway when the app starts. `init.sql` is the 2026.11.11 snapshot (Flyway baseline): never add schema changes to it. `db/migrations/` holds the pre-Flyway hand-run scripts, kept for history only; an existing database must have all of them applied before its first Flyway start.

## Configuration

#### Environment Variables

#### Core
- `PORT`: Application port (default: 8009)
- `SPRING_PROFILES_ACTIVE`: dev/prod

#### Database
- `MYSQL_HOST`: MySQL host (default: localhost for dev, db for prod)
- `MYSQL_PORT`: MySQL port (default: 3309)
- `MYSQL_DATABASE`: Database name (default: intelli_sight)
- `MYSQL_USER`: Database username (default: ocr_user)
- `MYSQL_PASSWORD`: Database password

#### Redis
- `SPRING_REDIS_HOST`: Redis host (default: localhost for dev, redis for prod)
- `SPRING_REDIS_PORT`: Redis port (default: 6379)

#### OAuth
- `OAUTH_GOOGLE_CLIENT_ID`
- `OAUTH_APPLE_CLIENT_ID`, `OAUTH_APPLE_CLIENT_SECRET`
- `OAUTH_APPLE_TEAM_ID`, `OAUTH_APPLE_KEY_ID`, `OAUTH_APPLE_PRIVATE_KEY`

#### Email
- `AS_MAIL_SENDER_HOST`: SMTP server (default: smtp.gmail.com)
- `AS_MAIL_SENDER_PORT`: SMTP port (default: 587 for TLS, 465 for SSL)
- `AS_MAIL_SENDER_USER`, `AS_MAIL_SENDER_PASSWORD`: SMTP credentials
- `AS_MAIL_SENDER_AUTH`: Enable SMTP authentication (default: true)
- `APP_FRONTEND_BASE_URL`: Frontend URL for email links

## API Endpoints

### User Management (`/api/v1/users`)
- `POST /register` - User registration (sends verification email)
- `POST /login` - Authentication with JWT
- `POST /oauth` - OAuth login (Google/Apple)
- `POST /verify-email` - Verify email with token
- `POST /resend-verification` - Resend verification email
- `POST /forgot-password` - Request password reset
- `POST /reset-password` - Reset password with token
- `POST /delete-account` - Delete user account and all data (iOS compliance)

### Request Processing (`/api/v1/requests`)
- `POST /ocr` - Image OCR processing
- `POST /translate` - Text translation

### Token Management (`/api/v1/tokens`)
- `POST /device` - Generate device token for non-registered users
- `GET /check` - Check device token validity

### PhotoTalks In-App Purchases (`/api/v1/phototalks/iap`)
- `GET /catalog`, `GET /account`: five credit products and the shared account balance/token.
- `POST /apple/verify`, `POST /google/verify`: store verification and idempotent crediting. Google credits are added only after consumption succeeds; durable pending orders are completed every minute.
- `GET /purchases`: per-purchase consumption and unused-ratio refund estimates, with no penalty.
- `POST /purchases/{transactionId}/refund-consent`: the owning user controls sharing Apple consumption information.
- `POST /apple/notifications`: public, Apple-signed V2 refund/consumption notifications. Configure this URL in App Store Connect. Store reconciliation runs every 15 minutes.
- Old/gift credits are spent first, then newly tracked IAP credits across apps in store purchase-time order. The IAP tables are already in the `init.sql` baseline; only a pre-Flyway database needs `db/migrations/2026-10-06_phototalks_iap.sql` (see Database). Historical records remain untracked and balances are preserved.
- Apple reconciliation/consumption feedback needs an In-App Purchase `.p8` key, key ID and issuer ID. Google verification/consumption/order lookup needs a Play-authorized service account JSON. Set the variables in `.env.template`; production mounts `/etc/intelli-sight/keys` read-only.
- Local transaction tests and release builds have passed. Production deployment and actual store purchase/refund acceptance remain pending; sandbox balance handling, negative balances after refunds and the Apple 50-credit price still need confirmation.

### Privacy & Compliance (`/api/v1/privacy`)
- `GET /policy` - Get privacy policy (iOS compliance)
- `GET /data-usage` - Get data usage information
- `GET /account-deletion` - Public account deletion guide (Google Play compliance)

## Rate Limiting & Security

### Public Endpoint Rate Limiting (IP-based)
The system implements IP-based rate limiting for public endpoints to prevent abuse and DDoS attacks:

- **Registration/Login/OAuth**: 10 requests/minute per IP
  - `/api/v1/users/register`
  - `/api/v1/users/login`
  - `/api/v1/users/oauth`
  - `/api/v1/users/verify-email`
  - `/api/v1/users/reset-password`

- **Device Token Generation**: 5 requests/minute per IP
  - `/api/v1/tokens/device`

- **Privacy Policy**: 60 requests/minute per IP
  - `/api/v1/privacy/**`

- **Token Check**: 60 requests/minute per IP
  - `/api/v1/tokens/check`

When rate limit is exceeded, the system returns **HTTP 429** with `Retry-After` header and message:
```json
{
  "code": 429,
  "message": "访问该接口过于频繁，每分钟最多 N 次，请 M 秒后重试",
  "data": null
}
```

**Implementation**: `PublicEndpointRateLimitFilter` using Bucket4j token bucket algorithm

- **Registered users**: Configured in `quota_config` table (`registered_requests_per_minute`, default: 100/min)
- **Device users**: Configured in `quota_config` table (`non_registered_requests_per_minute`, default: 30/min)

**Implementation**: `RateLimitInterceptor` + `RateLimitConfig`

### Email Verification & Password Reset

#### Features
- **Secure tokens**: 32-byte random tokens with expiration (24h for email, 1h for password reset)
- **Rate limiting**: Max 3 token requests per hour per user
- **HTML templates**: Professional email design with Thymeleaf
- **Frontend integration**: Direct API access for verification and reset flows

### Password Requirements
- Minimum 8 characters
- Must contain English letters and numbers

## Port Configuration
- **Application**: 127.0.0.1:8009 (host, reachable only by the local Nginx) → 8080 (container)
- **MySQL**: 3309 (host) → 3306 (container)
- **Redis**: 6379
- **phpMyAdmin**: 8089 (host) → 80 (container)

## Nginx Routing (production)
Host nginx (`/etc/nginx/conf.d/`) must forward both `/api` and `/web/` to `127.0.0.1:8009`. `/web/**` serves public HTML pages (account deletion guide, email verification, password reset); a vhost that only proxies `/api` returns an nginx 404 for them.
- `phototalks.vip.conf` (proxy / proxy-ko.phototalks.vip) and `bigdaddy.mom.conf` (proxy / proxy-ko.bigdaddy.mom): explicit `location /api/v1/auth`, `location /api`, `location /web/`.
- `filetalks.vip.conf` and `proxy.retagger.vip.conf`: `location /` forwards everything.
- When adding a vhost, include `/web/` (or use `location /`).

## Quick Start Examples

### User Registration & Login
```bash
# Register user (sends verification email)
curl -X POST "http://localhost:8009/api/v1/users/register" \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "Pass123", "displayName": "Test User"}'

# Login
curl -X POST "http://localhost:8009/api/v1/users/login" \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "Pass123"}'
```

### OAuth Login (PKCE 支持)
```bash
# Google OAuth with PKCE (Recommended)
curl -X POST "http://localhost:8009/api/v1/users/oauth" \
  -H "Content-Type: application/json" \
  -d '{
    "provider": "google",
    "code": "4/0AX4XfWjGk5...",
    "redirectUri": "https://your-app.com/oauth/callback",
    "codeVerifier": "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk",
    "usePkce": true
  }'

# Apple OAuth (supports PKCE as additional security layer)
curl -X POST "http://localhost:8009/api/v1/users/oauth" \
  -H "Content-Type: application/json" \
  -d '{
    "provider": "apple",
    "code": "c1234567890...",
    "redirectUri": "https://your-app.com/oauth/callback",
    "codeVerifier": "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk",
    "usePkce": true
  }'
```

### OCR Processing
```bash
# With JWT token
curl -X POST "http://localhost:8009/api/v1/requests/ocr" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -F "image=@/path/to/image.jpg"

# With device token
curl -X POST "http://localhost:8009/api/v1/requests/ocr" \
  -H "X-API-Token: YOUR_DEVICE_TOKEN" \
  -F "image=@/path/to/image.jpg"
```

### Account Deletion (iOS Compliance)
```bash
# Delete user account and all associated data
curl -X POST "http://localhost:8009/api/v1/users/delete-account" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "password": "user_password", 
    "reason": "No longer using the app",
    "confirmDeletion": true
  }'
```

### Privacy Policy Access
```bash
# Get privacy policy
curl -X GET "http://localhost:8009/api/v1/privacy/policy"

# Get data usage information  
curl -X GET "http://localhost:8009/api/v1/privacy/data-usage"
```

## iOS App Store Compliance

### Account Deletion (Required by App Store Review Guidelines 5.1.1)
- **Complete data deletion**: Removes user account and all associated data
- **Security verification**: Password validation for authenticated users
- **OAuth support**: Handles Google/Apple OAuth token revocation
- **Audit logging**: Records deletion operations with IP and user agent
- **Data scope**: Deletes users, accounts, request logs, records, email tokens
- **Public guide**: `/account-deletion` serves the Google Play facing instructions page
- **Retention policy**: Scheduler purges `account_deletion_logs` after `ACCOUNT_DELETION_LOG_RETENTION_DAYS` (default 30 days)

### Privacy Features
- **In-app privacy policy**: Accessible via API endpoints
- **Data usage transparency**: Clear explanation of data collection and usage
- **Minimal data storage**: No long-term storage of user-uploaded files
- **GDPR compliance**: Right to be forgotten implementation
