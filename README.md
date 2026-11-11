# SEEK Backend

Go backend for the SEEK marketplace. The API uses MongoDB for persistence, bearer JWT middleware for protected routes, Paystack for payment initialization and webhook signature verification, and an asynchronous MongoDB outbox worker.

> **Implementation status:** This repository is an in-progress backend. Review [Known Limitations](#known-limitations) before using it with real customers or money.

## Requirements

- Go 1.22 or later
- MongoDB reachable from the API and test process
- MongoDB replica set or sharded cluster for transactional order, inventory, and payment updates
- Paystack secret key for live payment initialization and webhook verification
- SMTP credentials are optional; without an SMTP host, email delivery is simulated in logs

## Configuration

The API loads `.env` from its current working directory through `godotenv`. Copy the ignored local `.env` file or create one in the repository root. Never commit real credentials.

| Variable | Required | Default / purpose |
| --- | --- | --- |
| `PORT` | No | HTTP port; defaults to `8080` |
| `MONGODB_URI` | No | Defaults to `mongodb://localhost:27017/?replicaSet=rs0` |
| `DB_NAME` | No | MongoDB database name; defaults to `seek_db` |
| `JWT_SECRET` | Yes for API startup | HMAC signing secret; must be at least 32 bytes |
| `JWT_ISSUER` | No | Token issuer; defaults to `seek-backend` |
| `JWT_ACCESS_TOKEN_TTL` | No | Go duration such as `15m` or `1h`; defaults to `15m` |
| `PAYSTACK_SECRET_KEY` | Required for Paystack requests | Used to initialize transactions and verify webhook signatures |
| `PAYSTACK_CALLBACK_URL` | No | Optional callback URL sent to Paystack |
| `SMTP_HOST` | No | SMTP server host; empty means email is simulated |
| `SMTP_PORT` | Required when SMTP is configured | SMTP server port, commonly `587` |
| `SMTP_SENDER_EMAIL` | Required when SMTP is configured | Sender address and SMTP auth identity |
| `SMTP_SENDER_PASSWORD` | Required when SMTP is configured | SMTP password |
| `CORS_ALLOWED_ORIGINS` | No | Comma-separated browser origins, for example `http://localhost:3000,http://localhost:5173` |
| `CLOUDFLARE_ACCOUNT_ID` | Required for media uploads | Cloudflare account ID used for the R2 S3-compatible endpoint |
| `R2_ACCESS_KEY_ID` | Required for media uploads | R2 API token access key ID |
| `R2_SECRET_ACCESS_KEY` | Required for media uploads | R2 API token secret access key |
| `R2_BUCKET_NAME` | Required for media uploads | R2 bucket that receives uploaded assets |
| `R2_PUBLIC_BASE_URL` | Required for media uploads | Public bucket domain or custom domain, without a trailing slash |

To run the API, configure a strong `JWT_SECRET` and a reachable MongoDB replica set. Paystack and SMTP settings may be left blank for local development; payment initialization will return `503` when Paystack is not configured. Startup creates unique indexes for users, refresh sessions, orders, payment attempts, webhook events, ledger entries, affiliate applications/referral codes, and product search. Allocation snapshots are keyed by order ID in `ledger_allocations`.

## Run

From the repository root:

```bash
go run ./cmd/api
```

The server listens on `http://localhost:8080` by default. Check database health with:

```bash
curl -i http://localhost:8080/health
```

The API process starts the outbox worker automatically. It polls the `outbox_jobs` collection once per second and is stopped during graceful shutdown.

Registration requires a valid email address and a password between 12 and 72 bytes. Login returns a short-lived access token and a 30-day refresh token. Refresh tokens rotate on use; send the current refresh token in the `refresh_token` JSON field to `/auth/refresh`. To end the refresh session, call `/auth/logout` with a bearer access token and the refresh token in the request body. Access tokens tied to that session are invalidated immediately on logout.

## Tests

Run all package tests:

```bash
go test ./...
```

Run the MongoDB-backed end-to-end handler workflow:

```bash
go test -v ./internal/integration -run TestMarketplaceWorkflowIntegration -count=1
```

The integration test loads the repository-root `.env` and uses `MONGODB_URI`; an already-exported shell variable takes precedence. The test skips when MongoDB cannot be reached. It creates a uniquely named test database and drops it during cleanup. Paystack HTTP is mocked, so the integration test does not charge a real payment.

The auth lifecycle test is `TestAuthenticationLifecycleIntegration` in `internal/integration`; it exercises registration, login, refresh rotation/replay rejection, and logout. The concurrency test is in `internal/tests` and uses `MONGODB_URI`, or defaults to the local replica-set URI above. MongoDB-backed tests skip when MongoDB is unavailable.

## API Routes

Protected routes require `Authorization: Bearer <access-token>`. Capability-gated routes additionally require the capability shown below in the JWT claims.

| Method | Path | Access |
| --- | --- | --- |
| `POST` | `/auth/register` | Public |
| `POST` | `/auth/login` | Public |
| `POST` | `/auth/refresh` | Public |
| `POST` | `/auth/logout` | Bearer token |
| `GET` | `/me` | Bearer token |
| `GET` | `/events/stream` | Bearer token; Server-Sent Events |
| `POST` | `/assets/presign` | Bearer token; returns a 15-minute R2 `PUT` URL |
| `POST` | `/vendors` | Bearer token |
| `GET` | `/vendors/me` | Bearer token |
| `GET` | `/products` | Public |
| `GET` | `/products/search` | Public; text query, category and price filters, sorting, cursor pagination |
| `POST` | `/vendor/products` | `vendor:manage` |
| `PATCH` | `/vendor/products/{id}` | `vendor:manage` |
| `POST` | `/vendor/products/{id}/publish` | `vendor:manage` |
| `POST` | `/checkout/quote` | Public |
| `POST` | `/shipping/calculate` | Public; calculate a regional shipping quote |
| `POST` | `/orders` | Bearer token |
| `GET` | `/orders/{id}` | Bearer token; own order |
| `POST` | `/orders/{id}/cancel` | Bearer token |
| `POST` | `/orders/{id}/refund-requests` | Bearer token |
| `POST` | `/payments/initialize` | Bearer token; saves a `pending_payment` allocation snapshot before calling Paystack and returns `allocation_id` |
| `POST` | `/payments/webhooks/{provider}` | Paystack signature |
| `GET` | `/vendor/orders` | `vendor:manage` |
| `POST` | `/vendor/orders/{id}/fulfilment` | `vendor:manage` |
| `GET` | `/vendor/settlements` | `vendor:manage` |
| `GET` | `/vendor/analytics/summary` | `vendor:read` |
| `GET` | `/affiliate/products` | Public |
| `POST` | `/affiliate/products/{id}/apply` | Bearer token |
| `POST` | `/affiliate/products/{id}/promote` | Disabled; returns `503` until an explicit approval flow is defined |
| `GET` | `/affiliate/links` | Bearer token |
| `GET` | `/affiliate/commissions` | Bearer token |
| `GET` | `/affiliate/balance` | Bearer token |
| `POST` | `/affiliate/payouts` | Bearer token; currently unavailable until verified Paystack recipients and transfer reconciliation are implemented |
| `GET` | `/affiliate/payouts` | Bearer token |
| `GET` | `/r/{referral_code}` | Public |
| `POST` | `/admin/vendors/{id}/verify` | `vendor:verify` |
| `POST` | `/admin/products/{id}/moderate` | `product:moderate` |
| `GET` | `/admin/reconciliation/exceptions` | `reconciliation:resolve` |
| `POST` | `/admin/reconciliation/{id}/resolve` | `reconciliation:resolve` |
| `GET` | `/admin/analytics/overview` | `admin:super` |
| `POST` | `/admin/affiliate-products/{id}/approve` | `admin:super` |
| `GET` | `/health` | Public |

## Project Layout

```text
cmd/
  api/            API server entry point and route registration
  seed_admin/     One-time super-admin creation command
configs/          Environment-based application configuration
internal/
  admin/          Administrative handlers, audit, and security helpers
  affiliates/     Affiliate handlers and referral attribution
  auth/           JWT middleware, token service, and auth handlers
  catalog/        Product models, validation, and inventory operations
  checkout/       Checkout quote HTTP handler
  db/             MongoDB connection helper
  integration/    MongoDB-backed marketplace workflow test
  ledger/         Ledger operations
  middleware/     Request IDs, CORS, and per-IP rate limiting
  notifications/  Email and SMS notification service
  orders/         Order handlers, models, and checkout helpers
  payments/       Payment handlers, webhooks, and Paystack provider
  payouts/        Affiliate payout handlers
  refunds/        Refund request handlers and models
  settlements/    Vendor settlement handler and model
  tests/          MongoDB-backed concurrency tests
  vendors/         Vendor and vendor-operation handlers
  workers/         Durable outbox polling worker
```

## Middleware and Security Notes

- JWT access tokens use HS256 and include issuer, subject, expiry, and capabilities.
- Access tokens are bound to persisted sessions; logout revokes both access and refresh tokens immediately.
- The API generates or propagates `X-Request-ID`, logs request timing, applies CORS origin configuration, and rate-limits by remote IP using an in-memory token bucket (5 requests/second, burst 20).
- The limiter does not trust `X-Forwarded-For`; deployments behind a reverse proxy should configure trusted-proxy handling before relying on client IP rate limits.
- CORS allowed origins are configured with `CORS_ALLOWED_ORIGINS`. Browser preflight requests from origins not on the list are rejected.
- Paystack webhooks are checked using the `x-paystack-signature` HMAC-SHA512 header.

## Seed an Administrator

The seeder requires `ADMIN_EMAIL`, `ADMIN_PASSWORD`, and `MONGODB_URI` to be exported in the process environment:

```bash
ADMIN_EMAIL=admin@example.com \
ADMIN_PASSWORD='replace-with-a-strong-password' \
MONGODB_URI='mongodb://localhost:27017/?replicaSet=rs0' \
go run ./cmd/seed_admin
```

The current seeder writes to the hard-coded `seek_production` database. It does not load `.env` or use `DB_NAME`; configure accordingly before running it.

## Known Limitations

Payment initialization writes the order's product-level allocation to `ledger_allocations` before calling Paystack. Each line records gross amount, platform fee basis points and amount, affiliate basis points and amount when attributed, and vendor net. The snapshot is idempotent and hashed; retries must match the existing order snapshot and payment reference. This record is a pending allocation estimate, not a posted journal entry or spendable balance. Only a verified capture webhook posts balanced entries to `ledger_transactions` and changes the allocation status to `captured`.


## Remaining Production Work

The following items are not implemented or are intentionally disabled. Treat payout/refund/settlement figures as non-transferable until the relevant workflows below are complete. Do not remove the fail-closed responses just to make endpoints return success.

### Priority 1: Payout Transfers

Files: `internal/payouts/handlers.go`, `internal/payouts/payout.go`, `internal/payments/providers/paystack.go`, `configs/config.go`, `cmd/api/main.go`, `internal/ledger/ledger.go`.

Implement Mobile Money recipient onboarding and transfer execution only after confirming the supported Ghana networks, exact Paystack request/response fields, recipient verification behavior, transfer-fee quote behavior, and sandbox/production account capabilities. Require both successful provider verification and an admin approval state. Persist only a masked destination in API responses. Reserve the requested gross amount and apply the agreed transfer fee from the payout; never release a reservation merely because a transfer request timed out. Use an idempotency key and a state machine such as `requested -> reserved -> processing -> paid|failed|unknown`, with reconciliation for `unknown` before retrying.

Completion checks: duplicate payout requests reserve once; insufficient available balance is rejected atomically; provider timeout cannot trigger a second transfer; successful/failed provider callbacks make balanced ledger entries; tests cover each transition and replay.

### Priority 2: Refund Approval And Execution

Files: `internal/refunds/handlers.go`, `internal/refunds/model.go`, `internal/payments/providers/paystack.go`, `internal/admin/handlers.go`, `internal/ledger/ledger.go`.

The customer request path currently creates a bounded pending request, including proportional item shipping. Add a capability-protected review/decision endpoint, explicit eligible states, and a Paystack refund call using the original charge reference. Record approved, processing, completed, failed, and unknown outcomes. Reverse the appropriate vendor/platform/affiliate balances consistently; do not mutate or delete the original ledger entries.

Completion checks: customer cannot approve their own request; refund total cannot exceed captured funds; repeated approval/webhook delivery is idempotent; ambiguous provider outcomes are reconciled before retry.

### Priority 3: Vendor Settlements

Files: `internal/settlements/handlers.go`, `internal/settlements/model.go`, `internal/ledger/ledger.go`, `cmd/api/main.go`.

The endpoint only reads persisted settlement documents; there is no settlement-generation process. Define statement periods, eligible ledger accounts, treatment of refunds/fees/holds, and a cutoff rule. Generate immutable statements from ledger entries with deterministic IDs and a unique period/vendor key. Keep the existing vendor ownership filter.

Completion checks: repeated generation creates no duplicate statement; statement totals reconcile to ledger balances; refund and fulfilment boundary cases are covered.

### Priority 4: Reconciliation And Outbox

Files: `internal/workers/outbox.go`, `internal/workers/outbox_test.go`, `internal/payments/webhook.go`, `internal/payments/webhook_handler.go`, `internal/admin/handlers.go`.

The active Paystack success handler applies payment state and ledger entries transactionally. The generic `payments/webhook.go` helper still has a no-op `persistOutboxJob`, and the worker intentionally fails `process_financial_allocation` jobs instead of claiming success. Decide whether this job type should be removed or implement it as a durable reconciliation/repair task; do not reconnect the current no-op path. Add durable exception records for amount mismatches, missing attempts, and unresolved provider events, plus audited admin resolution with state-specific validation.

Completion checks: every accepted provider event is either applied or recorded as an actionable exception; retries are idempotent; stale `processing` jobs recover safely after a worker crash; admin resolutions have durable actor/time/reason audit data.

### Priority 5: Shipping And Checkout Consolidation

Files: `internal/checkout/handlers.go`, `internal/shipping/handlers.go`, `internal/orders/checkout.go`, `internal/orders/handlers.go`.

Checkout currently uses a flat 1,500-pesewa shipping fee while the public regional calculator uses separate hardcoded estimates. Choose a single trusted shipping quote source and pass validated destination data from a server-owned address. `internal/orders.ProcessCheckoutQuote` now delegates to the database-backed `internal/checkout.CalculateQuote`; keep that single pricing implementation authoritative.

Completion checks: order creation and quote endpoint use the same shipping calculation; clients cannot submit a shipping fee; zone/weight boundaries and changed-address retries are tested.

### Priority 6: Affiliate Route Cleanup And Admin Audit

Files: `internal/affiliates/handlers.go`, `internal/admin/handlers.go`, `internal/admin/audit.go`, `cmd/api/main.go`.

Promotion approval is implemented at `POST /admin/affiliate-products/{id}/approve`; the affiliate-facing `/affiliate/products/{id}/promote` endpoint is intentionally disabled and should either be removed or replaced with a clearly named owner-safe action. Review admin mutations for matched-document checks and durable audit entries: some handlers currently log success even if the target record did not match. Preserve capability middleware and resource ownership checks.

Completion checks: every admin mutation records actor, target, previous/new state, timestamp, and reason; nonexistent targets return `404`; retries do not duplicate audit effects.

### Priority 7: Deployment And Operations

Files: `cmd/seed_admin/main.go`, `configs/config.go`, `internal/middleware/ratelimit.go`, `cmd/api/main.go`, `README.md`.

The admin seeder hardcodes `seek_production`; make the database name configurable and distinguish “not found” from database errors. Before deployment, run an explicit migration/preflight for existing duplicate emails, idempotency keys, referral codes, and provider-event IDs before creating unique indexes. Add monitoring and alerts for failed outbox jobs, webhook exceptions, payout/refund unknown states, database connectivity, and ledger reconciliation. Configure trusted-proxy IP handling before relying on IP rate limits.

Completion checks: staging startup/migration rehearsal against a production-like data copy; restore-from-backup exercise; alert tests; no secrets in logs; documented rollback procedure.

### Other Constraints

- Product prices are tax-inclusive; the application does not calculate or remit tax. Confirm jurisdictional tax obligations before launch.
- Ledger capture/release entries are append-only, balanced, idempotent, and transactional. The agreed platform fee is 10% of item subtotal; commission rates come from product configuration and apply to vendor proceeds after that fee.
- Vendors and affiliates move from pending to available when a paid vendor order is marked fulfilled. This is the current agreed release policy; add dispute/chargeback holds if your operations require them.
- Refresh tokens are returned in JSON; clients must store them securely. Cookie-based refresh-token storage is not provided.
- SMS delivery is simulated/logged, not sent by an SMS provider.