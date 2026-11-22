# Developer Guide: Workflow Test

This guide explains the code in `internal/integration/workflow_test.go` in a developer-friendly way.

It connects each code block to the real business behavior it is validating.

---

## 1) Role of the file

This file is an integration test for the marketplace flow.

It does not test a single function in isolation. Instead, it spins up an in-memory HTTP server and exercises the actual routes used by the application.

The goal is to validate that modules like auth, catalog, checkout, payment, affiliate tracking, ledger accounting, and analytics work together correctly.

---

## 2) Test setup and environment

The helper `integrationDatabase(t)` does four important things:

1. Finds the project root
2. Loads `.env` if it exists
3. Reads `MONGODB_URI` from the environment
4. Creates a temporary MongoDB database for this run

If MongoDB is unavailable, the test is skipped.

This ensures the workflow test is isolated and does not affect the real database.

Relevant code path:

- `integrationDatabase(t)`
- `godotenv.Load(...)`
- `mongo.Connect(...)`
- `db := client.Database(...)`

---

## 3) Test data creation

The test seeds core marketplace records:

- vendor accounts
- customer user
- two vendors for ownership tests
- affiliate user
- admin user

The data is inserted into MongoDB collections like:

- `vendors`
- `users`
- `affiliate_products`
- `products`

This makes the flow realistic because later checks rely on ownership, roles, and product history.

---

## 4) Token generation and role-based access

The test creates JWT-like tokens using `auth.NewTokenService`.

Each token contains a session user:

- vendor owner with `vendor:manage`
- other vendor with `vendor:manage`
- affiliate user
- admin with `admin:super`
- customer user

This is used to validate authorization rules across the marketplace.

Examples from the test:

- only the owning vendor can publish a product
- only admin can approve a promotion
- only the real customer can cancel or refund their order

---

## 5) HTTP mux and route registration

The test builds a local `http.NewServeMux()` and registers all relevant endpoints:

- product creation
- product publish
- vendor order fulfilment
- vendor analytics
- admin analytics
- affiliate approval
- referral redirect
- affiliate balance
- catalog browsing
- checkout quote
- order creation
- order fetch / cancel
- refund requests
- payment initialization
- payment webhook handling

This is essential because it validates the end-to-end HTTP flow rather than just calling business logic methods directly.

The helper `request(...)` reduces repetition by wrapping each request with a token when one is needed.

---

## 6) Product lifecycle: create -> publish -> list

### Create product

Route:

- `POST /vendor/products`

Request fields include:

- name
- price in minor units
- currency
- affiliate settings
- inventory data

Expected result:

- HTTP `201 Created`
- product ID exists
- vendor ID matches the authenticated vendor
- initial status is `draft`

### Publish product

Route:

- `POST /vendor/products/{id}/publish`

The test confirms ownership enforcement:

- another vendor cannot publish this product
- the real vendor can

Then the product becomes visible in the public catalog:

- `GET /products`

This verifies the workflow from vendor creation to product availability.

---

## 7) Affiliate promotion approval

The test seeds an affiliate record in `affiliate_products`:

- product ID
- vendor ID
- affiliate user ID
- promotion status starts as `pending`
- referral code is `ref_workflow_test`

Then it calls:

- `POST /admin/affiliate-products/{id}/approve`

The expected result is:

- promotion status becomes `active`
- referral code stays intact

This tests the approval workflow and confirms the admin cannot accidentally approve the wrong product.

---

## 8) Referral redirect and attribution cookie

Route:

- `GET /r/{referral_code}`

This simulates a customer visiting an affiliate link.

The handler sets a signed cookie called `seek_attribution`.

This is important because the order later reads the attribution cookie and records that the sale came from the affiliate.

The test verifies the cookie was actually set.

---

## 9) Checkout quote and order creation

### Quote

Route:

- `POST /checkout/quote`

The code sends one product item.

The expected quote total is `16500` minor units.

The quote includes financial components such as:

- vendor payout
- affiliate commission
- platform fee
- shipping-related charge

### Order creation

Route:

- `POST /orders`

The payload includes:

- product ID
- quantity
- idempotency key

The app must:

- create a valid order
- set order status to `pending_payment`
- attach affiliate user data to the order item
- record the commission amount

The test verifies the persisted order in MongoDB matches the expected values.

---

## 10) Idempotency and inventory protection

This is one of the most important parts of the test.

The same `idempotency_key` is used twice:

- same payload -> same order returned
- different payload -> `409 Conflict`

This proves the system prevents accidental duplicates and conflicting order requests.

Inventory is also checked:

- available stock drops after order creation
- duplicate attempts do not re-reserve stock
- cancellation restores stock

This confirms the order flow respects stock integrity.

---

## 11) Payment initialization and allocation snapshot

Route:

- `POST /payments/initialize`

The app sends a request to a mocked Paystack provider.

The mock verifies:

- correct request host
- correct Bearer token
- correct email and currency
- correct payment reference
- ledger allocation already exists before provider call

This is a strong design check: the application prepares its internal allocation records before calling the external payment system.

The expected payment amount equals the quote total.

The response contains:

- authorization URL
- payment reference
- allocation ID

---

## 12) Ledger allocation expectations

The test checks a ledger allocation snapshot for the order before payment is approved.

It expects amounts such as:

- vendor payable: `10800`
- affiliate commission: `2700`
- platform fee: `1500`
- shipping collected: `1500`

This shows the system splits the total across parties before or at payment capture time.

This is directly tied to real accounting logic, not just order creation.

---

## 13) Webhook validation and capture

Route:

- `POST /payments/webhooks/paystack`

The test builds a fake Paystack event body and signs it using HMAC-SHA512.

The system expects:

- unsigned request -> `401 Unauthorized`
- signed request -> `200 OK`

After the valid webhook:

- order state becomes `confirmed`
- payment state becomes `paid`
- ledger allocation status becomes `captured`
- vendor order record is updated

This validates the entire payment confirmation path.

---

## 14) Affiliate payout state changes

After the payment succeeds, the test requests:

- `GET /affiliate/balance`

The result should show:

- pending balance = `2700`
- available balance = `0`

This identifies the commission as earned but not yet released.

After the vendor fulfils the order, the balance changes again:

- pending = `0`
- available = `2700`

This proves the commission moves from pending to available only when fulfilment is complete.

---

## 15) Fulfilment authority and settlement

Route:

- `POST /vendor/orders/{id}/fulfilment`

The test confirms:

- another vendor cannot complete someone else's fulfilment
- the correct vendor can fulfil the order

Then it asserts the ledger contains release entries for:

- vendor available liability account
- affiliate available liability account

So the app is not only marking fulfilment complete; it is also updating the financial settlement records.

---

## 16) Analytics summaries

Routes:

- `GET /vendor/analytics/summary`
- `GET /admin/analytics/overview`

The test checks the totals returned by the analytics layer.

Expected values:

- vendor gross sales = `15000`
- admin global GMV = `16500`

This confirms analytics are generated from post-payment, real order data rather than placeholder values.

---

## 17) Refund workflow

Route:

- `POST /orders/{id}/refund-requests`

The test verifies:

- another user cannot request a refund
- the real customer can request a refund
- an oversized refund is rejected with `422 Unprocessable Entity`

This validates business rules for refunds.

---

## 18) Cancellation flow

Route:

- `POST /orders/{id}/cancel`

The test checks:

- another user cannot cancel the order
- original owner can cancel
- order moves to `cancelled`
- reserved inventory is restored

This confirms cancellation does not leave stale data behind.

---

## 19) Key takeaways

This workflow test proves that the app handles the full marketplace lifecycle correctly:

- auth and permissions
- product publishing
- affiliate attribution
- order creation and idempotency
- stock reservation
- provider payment flow
- secure webhook handling
- accounting and ledger updates
- fulfilment and payout release
- analytics
- cancellation and refunds

In short, this is not a toy test. It simulates a real commerce system end-to-end.

---

## 20) If you are tracing code by feature

Use this quick map:

- Auth + permissions: `TestAuthenticationLifecycleIntegration`
- Marketplace flow: `TestMarketplaceWorkflowIntegration`
- Route setup: `mux.Handle(...)`
- Data preparation: Mongo inserts and token generation
- Payment mock: `roundTripFunc` and `providers.NewPaystackProvider`
- Ledger checks: `db.Collection("ledger_allocations")` and `db.Collection("ledger_transactions")`
- Final business validations: order status, affiliate balance, vendor fulfilment, refund/cancel behavior

This gives you a practical path to trace each feature in the codebase.
