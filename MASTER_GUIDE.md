# Workflow Master Guide

This is the master overview for the marketplace workflow test in `internal/integration/workflow_test.go`.

It ties together the three companion documents so you can read the same workflow at different levels of detail:

- [README.md](README.md) — beginner-friendly overview
- [DEVELOPER_GUIDE.md](DEVELOPER_GUIDE.md) — code-focused explanation
- [BUSINESS_LOGIC_GUIDE.md](BUSINESS_LOGIC_GUIDE.md) — business flow explanation

---

## 1) What this workflow is testing

This test simulates a full marketplace lifecycle from start to finish.

It checks that the app can handle:

- vendor product creation and publishing
- affiliate promotion approval
- customer referral attribution
- catalog browsing and checkout quote generation
- order creation with idempotency protection
- stock reservation
- payment initialization
- provider webhook validation
- ledger accounting updates
- vendor fulfilment
- affiliate commission release
- analytics summaries
- cancellation and refund rules

This is an end-to-end test of the business flow, not a single isolated API call.

---

## 2) High-level flow

```text
Vendor creates product
        |
        v
Product is published
        |
        v
Affiliate promotion is approved
        |
        v
Customer visits referral link
        |
        v
Customer browses catalog
        |
        v
Checkout quote is generated
        |
        v
Order is created and stock is reserved
        |
        v
Payment is initialized
        |
        v
Payment webhook confirms success
        |
        v
Ledger records are updated
        |
        v
Vendor fulfils the order
        |
        v
Affiliate commission becomes available
        |
        v
Analytics and settlement checks pass
```

---

## 3) Why the test matters

This workflow protects the business from the biggest kinds of failures:

- duplicate orders
- over-selling inventory
- unauthorized access
- wrong affiliate attribution
- fake webhook payments
- incorrect accounting splits
- payout errors
- invalid refund or cancellation behavior

If a marketplace cannot handle those properly, it becomes risky for both customers and sellers.

---

## 4) Which guide should I read?

Use these depending on your goal:

- If you want the quick story: [README.md](README.md)
- If you want to trace the code line by line: [DEVELOPER_GUIDE.md](DEVELOPER_GUIDE.md)
- If you want the business rules in plain language: [BUSINESS_LOGIC_GUIDE.md](BUSINESS_LOGIC_GUIDE.md)

---

## 5) Important note

The original documents were kept in place and are still available. This master file is just the central index and overview so you can navigate the workflow more easily.
