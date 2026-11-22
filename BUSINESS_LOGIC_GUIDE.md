# Business Logic Guide: Marketplace Workflow

This guide explains the workflow in non-technical language.

Think of this file as the story of a real online marketplace.

---

## 1) The basic business story

A marketplace works like this:

1. A seller lists a product.
2. The product is approved for public sale.
3. An affiliate promotes the product.
4. A customer buys it.
5. The system handles payment.
6. The system splits money correctly.
7. The seller ships or completes the order.
8. The commission is released.
9. Reports are updated.
10. Refunds and cancellations are handled safely.

This workflow test checks that the whole process works in the correct order.

---

## 2) Who is involved

The system has a few kinds of users:

- Vendor: sells products
- Customer: buys products
- Affiliate: promotes products and earns commission
- Admin: approves promotional campaigns and oversees the marketplace

Each user has different permissions.

The system must ensure that:

- a vendor cannot publish someone else's product
- an admin approves promotions
- a customer can only cancel or refund their own order
- a vendor can only fulfil their own order

---

## 3) Product setup

A vendor creates a product with:

- a name
- a price
- a currency
- stock level
- affiliate settings

The product is created in a draft state first.

It cannot be sold yet.

When the vendor publishes it, the product becomes visible in the marketplace catalog.

This is the step that makes the product available to real customers.

---

## 4) Affiliate promotion

The marketplace allows affiliates to promote products.

The affiliate record is created in a pending state.

Before it becomes active, an admin must approve it.

Once approved, the affiliate can earn a commission from sales caused by their referral link.

The system also tracks the referral link with an attribution cookie, so it knows which affiliate generated the sale.

---

## 5) Customer shopping experience

The customer clicks a referral link and is taken to the marketplace.

They browse the public catalog and see the now-live product.

Before placing an order, the system calculates a quote so the customer knows the total price.

This quote includes:

- product price
- affiliate commission
- platform fee
- shipping component

The system calculates this before final order confirmation.

---

## 6) Order creation and preventing mistakes

When the customer places an order, the system records it with an idempotency key.

This is like a unique order fingerprint.

That prevents the following problems:

- duplicate orders
- accidental double charges
- repeated stock reservation
- conflicting order attempts with the same key

If the same request is sent again, the system returns the same order.

If the same key is used with a different cart, the system rejects it.

This protects the marketplace from bad retries and duplicate submissions.

---

## 7) Inventory control

The marketplace reserves stock when an order is created.

This means the product is no longer available for another order until the current order is completed or cancelled.

The test checks that available stock decreases correctly and that duplicate order attempts do not reduce stock multiple times.

This keeps stock accounting accurate and prevents overselling.

---

## 8) Payment flow

Once the order is ready, the customer starts payment.

The system initializes payment with a provider like Paystack.

It sends the payment amount and a unique reference.

Before payment is sent out, the marketplace creates an internal ledger allocation snapshot.

This protects the accounting records and ensures the system tracks who should receive money before it is actually captured.

---

## 9) Webhook confirmation

A payment provider does not always notify the app directly in a simple synchronous way.

Instead, the provider sends a webhook when the payment succeeds.

The app validates the webhook signature before trusting it.

This prevents fake or tampered payment events.

After validation, the order is marked as paid and confirmed.

This also updates the accounting records from pending to captured.

---

## 10) Money splitting and accounting

This is one of the core business rules of the marketplace.

The total order amount is split across:

- the vendor
- the affiliate
- the platform
- shipping-related liabilities

The system records all of this in ledger entries.

This makes the platform auditable and prevents financial confusion.

The test checks that the ledger balances match expected values.

---

## 11) Vendor fulfilment

Once payment is successful, the vendor completes the order.

This is called fulfilment.

The vendor cannot fulfil someone else's order.

When fulfilment happens, the pending affiliate commission becomes available.

This means the affiliate is only paid after the item has actually been fulfilled.

This is a common marketplace rule: commission is not fully released until the sale is completed.

---

## 12) Analytics and reporting

After payment and fulfilment, the marketplace calculates summary numbers for:

- vendors
- admins
- platform totals

The analytics checks confirm the numbers are coming from real orders and not from stale placeholders.

This matters because dashboards and reports are relied on by sellers and admins.

---

## 13) Refund handling

Sometimes a customer changes their mind or the order is damaged.

The platform allows a refund request only if:

- the user owns the order
- the refund amount is valid
- the refund is not larger than the order value

The system rejects invalid requests.

This protects the business from overpaying customers and prevents abuse.

---

## 14) Cancellation handling

A customer may cancel an order before it is completed.

The app must:

- allow only the real owner to cancel
- set the order to cancelled status
- restore reserved inventory

Without this, stock could remain incorrectly locked and the product could appear unavailable even though the order was cancelled.

---

## 15) Why this flow matters

This workflow is the heart of the platform because it covers the complete commercial life cycle:

- list product
- attract buyer
- track affiliate referral
- create order
- reserve stock
- authorize payment
- verify provider result
- settle money
- fulfil order
- release commission
- produce analytics
- support refund or cancellation

If any of those steps fail, the marketplace stops behaving like a trustworthy commerce system.

---

## 16) Simple summary

This test proves the platform can manage a real marketplace sale from start to finish without breaking trust, inventory, security, or accounting rules.

That is why this file is so important.
