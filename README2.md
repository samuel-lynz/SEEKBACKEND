# Marketplace Workflow Explained

This document explains the code in `internal/integration/workflow_test.go` in plain English.

The file is not just a test for one API call. It simulates a full marketplace flow from product setup, to affiliate tracking, to checkout, payment, fulfilment, settlement, and refunds.

This is the beginner-friendly version. It keeps the same meaning, but explains the full path as a real business flow.

## Related guides

This workflow is also explained in the other companion documents:

- [MASTER_GUIDE.md](MASTER_GUIDE.md) — central overview and navigation
- [DEVELOPER_GUIDE.md](DEVELOPER_GUIDE.md) — code-focused walkthrough
- [BUSINESS_LOGIC_GUIDE.md](BUSINESS_LOGIC_GUIDE.md) — plain-language business rules

---

## Quick story version

Imagine this is a real marketplace:

1. A vendor creates a product.
2. The admin approves an affiliate promotion.
3. A customer clicks a referral link.
4. The customer browses and places an order.
5. The system calculates the total and reserves stock.
6. The app creates a payment link with a payment provider.
7. The provider confirms payment through a webhook.
8. The app updates accounting, vendor balances, and affiliate commissions.
9. The vendor fulfils the order.
10. The affiliate gets paid and the system records the final ledger state.

That is the full workflow this file is testing.

---

## Flow overview

```text
Vendor creates product
        |
        v
Admin approves affiliate promotion
        |
        v
Customer clicks referral link
        |
        v
Customer browses catalog
        |
        v
Checkout quote is calculated
        |
        v
Order is created with idempotency protection
        |
        v
Payment is initialized with Paystack
        |
        v
Webhook confirms payment success
        |
        v
Ledger balances are updated
        |
        v
Vendor fulfils order
        |
        v
Affiliate commission becomes available
        |
        v
Analytics and settlement records are checked
```

---

## 1) What this file is trying to test

The main test, `TestMarketplaceWorkflowIntegration`, acts like a realistic buyer and seller journey across the platform.

It verifies that these major steps work together correctly:

- Vendor creates and publishes a product
- Affiliate promotion is approved and tracked
- Customer browses products
- Customer gets a quote and places an order
- Payment is initialized through a provider
- Webhook confirms payment
- Ledger accounts are updated correctly
- Vendor fulfils the order
- Affiliate commission becomes available
- Analytics reflect the correct totals
- Refund and cancellation rules behave correctly

This is an end-to-end scenario test. It checks that multiple modules work together, not just one handler in isolation.

---

## 2) Test setup and data bootstrapping

At the start of the test, it creates a unique MongoDB database for the test run:

- `integrationDatabase(t)` creates a temporary database
- It loads values from `.env` if present
- It connects to MongoDB using `MONGODB_URI`
- If MongoDB is unavailable, the test is skipped

This makes the test isolated and safe, so it does not disturb real application data.

The test then inserts these base records:

- Two vendors
- One customer user
- A few auth tokens for different roles

The roles include:

- Vendor owner
- Another vendor
- Affiliate user
- Admin user
- Customer user

These are important because the system checks access rights throughout the flow.

---

## 3) Authentication and tokens

The code creates a token service with a secret and issuer:

- `auth.NewTokenService(...)`
- This generates JWT-like access tokens
- Each token includes user identity and capabilities such as:
  - `vendor:manage`
  - `vendor:read`
  - `admin:super`

Examples:

- Vendor token allows creating products and publishing them
- Admin token allows approving affiliate promotions
- Customer token allows placing orders and requesting refunds

The test verifies that only the correct people can access specific endpoints.

---

## 4) Mocked payment provider

The test uses a fake Paystack client:

- `providers.NewPaystackProvider("paystack-test-key")`
- It swaps in a custom HTTP transport using `roundTripFunc`
- This simulates Paystack's external API without actually calling the real service

The mock checks:

- The request is a `POST`
- The host is `api.paystack.co`
- Authorization header is correct
- The request body includes the correct email, currency, and payment reference
- A ledger allocation already exists before payment is initialized

It then returns a successful fake response with:

- `authorization_url`
- `access_code`
- `reference`

This means the test can validate the application's payment flow without depending on real Paystack.

---

## 5) API route registration

The test creates a local HTTP mux that registers all the endpoints involved in the flow:

- Product creation and publishing
- Vendor order management
- Vendor analytics
- Admin analytics
- Affiliate approval
- Referral redirect
- Affiliate balance and commissions
- Product browsing
- Checkout quote
- Order creation and fetching
- Cancel and refund requests
- Payment initialization and webhook handling

This is like building a mini app server just for the test so the code can exercise the real request handlers.

The helper function `request` wraps each HTTP call and adds the bearer token if one is supplied.

---

## 6) Product creation and publication flow

### Create product

The first real action is posting to `/vendor/products`.

The request includes:

- product name
- price in minor units (15000 = 15.00 GHS)
- currency `GHS`
- affiliate settings
- inventory

The test expects:

- status `201 Created`
- returned product has an ID
- vendor belongs to the correct seller
- product is initially in `draft` state

### Unauthorized publish attempt

It then tries to publish that product using another vendor's token.

Expected result:

- `404 Not Found`

This proves the system enforces ownership rules.

### Valid publish

The original vendor publishes the product and expects:

- `200 OK`
- product becomes active and visible in the catalog

---

## 7) Affiliate promotion workflow

Before the product is opened to customers, the test seeds an affiliate product record:

- `promo_workflow_test`
- product belongs to the vendor
- affiliate user is assigned
- promotion is initially `pending`
- referral code is `ref_workflow_test`

Then an admin approves it through:

- `POST /admin/affiliate-products/{id}/approve`

The code checks that the record becomes:

- `active`
- referral code preserved

This proves the admin approval flow works.

Next, the test simulates a customer visiting an affiliate referral URL:

- `GET /r/ref_workflow_test`

The app redirects the user and sets a signed cookie named `seek_attribution`.

This is important because later, when the customer places an order, the order is tracked as coming from the affiliate.

---

## 8) Catalog and checkout quote

After the product is active, the system exposes it through:

- `GET /products`

The test expects exactly one product to be visible and it should have `Status = active`.

Then it requests a checkout quote:

- `POST /checkout/quote`

Input:

- item with product ID and quantity 1

Expected output:

- total is `16500` minor units
- currency is `GHS`

The total is not just the product price. It includes the affiliate commission and platform fees. This is a good example of the system calculating a final checkout total before ordering.

---

## 9) Order creation and idempotency

The customer creates an order through:

- `POST /orders`

It sends:

- the product ID
- quantity
- `idempotency_key`: `workflow-order-1`

The app is expected to:

- create the order successfully
- return an `order_id`
- set the status to `pending_payment`

### Why idempotency matters

The test repeats the same order request with the same idempotency key and expects:

- the same order ID returned
- no duplicate order created

Then it sends the same idempotency key with a different cart payload and expects:

- `409 Conflict`

This proves the system protects against duplicate or conflicting payments/orders.

The test also checks inventory:

- product inventory available count drops from 5 to 4 after one order is reserved
- duplicate attempts do not reserve stock again
- cancellation restores stock

---

## 10) Payment initialization flow

The customer starts the payment process with:

- `POST /payments/initialize`

The request includes:

- order ID
- provider: `paystack`
- idempotency key

The test verifies:

- the provider receives the correct amount
- the amount equals the quote total
- the response contains:
  - authorization URL
  - payment reference
  - allocation ID

It also checks that a ledger allocation snapshot already exists before the external provider call is made.

This is a key safety pattern: the app prepares accounting data before moving money externally.

---

## 11) Ledger allocation before capture

Before Paystack is called, the app creates a ledger allocation with values like:

- vendor payable: `10800`
- affiliate commission: `2700`
- platform fee: `1500`
- shipping collected: `1500`

This is tracked in the `ledger_allocations` collection and later updated after payment capture.

The test confirms:

- status is `pending_payment`
- payment reference was assigned

This means the app splits funds before payment is approved, so accounting is consistent even if the payment provider responds later.

---

## 12) Webhook verification and payment completion

The test creates a fake Paystack webhook payload:

- event: `charge.success`
- data includes amount and currency
- signature is generated using HMAC-SHA512 with the shared secret

Then it sends two requests:

1. Without the signature -> expected `401 Unauthorized`
2. With the correct signature -> expected `200 OK`

This verifies that the system validates the provider's webhook security.

After the valid webhook:

- order status becomes `paid`
- order state becomes `confirmed`
- allocation status changes from `pending_payment` to `captured`
- vendor order record is created/updated

The vendor order is important because it tracks the order split per seller.

---

## 13) Affiliate payout and balance logic

After the payment is confirmed, the test checks the affiliate balance:

- `GET /affiliate/balance`

Expected result:

- pending balance = `2700`
- available balance = `0`

This means the affiliate earned a commission but it has not been released yet.

Later, after vendor fulfilment, the amount becomes available:

- pending = `0`
- available = `2700`

This shows a typical payout lifecycle:

- earned during sale
- held until fulfilment is complete
- then released to the affiliate

---

## 14) Fulfilment and settlement

The vendor is expected to fulfil its own order through:

- `POST /vendor/orders/{id}/fulfilment`

The test checks:

- another vendor cannot fulfil someone else's order
- the owner vendor can fulfil it

Once fulfilled:

- vendor order marks fulfilment as complete
- affiliate pending balance is moved to available
- ledger entries are written for payout release

The ledger checks include entries like:

- `liability:vendor_available:<vendor_id>`
- `liability:affiliate_available:<affiliate_user_id>`

This confirms the settlement logic is complete and funds are moved into a payable state.

---

## 15) Analytics checks

The test then verifies analytics endpoints:

- `GET /vendor/analytics/summary`
- `GET /admin/analytics/overview`

The vendor analytics summary expects:

- `gross_sales_minor = 15000`

The admin analytics overview expects:

- `global_gmv_minor = 16500`

This confirms the analytics layer is reading the correct underlying sales data for the marketplace.

---

## 16) Refund flow

A refund request is sent through:

- `POST /orders/{id}/refund-requests`

The test checks:

- a different user cannot request a refund for someone else's order
- the real customer can request a refund
- a refund exceeding the order amount is rejected with `422 Unprocessable Entity`

This proves refund validation is enforced.

---

## 17) Cancellation flow

A new order is created and then cancelled with:

- `POST /orders/{id}/cancel`

The test verifies:

- another user cannot cancel the order
- the correct customer can cancel it
- the order state becomes `cancelled`
- stock inventory is restored

This ensures the platform handles cancellations without leaving inventory or accounting in an inconsistent state.

---

## 18) Important patterns in the code

### 1. Real HTTP handlers, not fake business logic

The test uses actual HTTP routes and middleware, not just direct function calls. That means it validates the whole request pipeline including auth and routing.

### 2. External systems are mocked

Paystack is stubbed with a custom HTTP transport. This keeps the test deterministic and prevents dependency on a live third-party service.

### 3. Security is tested explicitly

The code checks unauthorized access, invalid webhook signatures, duplicate requests, and mismatched ownership.

### 4. Accounting is treated as a first-class concern

The test verifies ledger allocations, pending/available balances, payment capture, and settlement release. This is not just a shopping flow; it is a financial workflow.

### 5. Idempotency is enforced

The same request key is used to avoid duplicate orders and duplicate payments. This is especially important in commerce systems.

---

## 19) In one sentence

This test simulates the full lifecycle of a marketplace transaction: product creation, affiliate attribution, order placement, secure payment, ledger accounting, fulfilment, analytics, cancellations, and refunds — all in a single end-to-end validation.

---

## 20) File summary

Main workflow under review:

- `internal/integration/workflow_test.go`

This README explains the path and intent of those tests in plain language so the code is easier to understand for future developers.
