package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/ledger/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/ledger/repositories"
)

const DefaultPlatformFeeBasisPoints int64 = 1000

type LedgerService struct {
	repo *repositories.LedgerRepository
}

func NewLedgerService(repo *repositories.LedgerRepository) *LedgerService {
	return &LedgerService{repo: repo}
}

// BuildOrderAllocation snapshots the configured split before a payment provider is called.
func (s *LedgerService) BuildOrderAllocation(orderID string, paymentReference string, currency string, subtotalMinor int64, shippingMinor int64, totalMinor int64, inputs []models.AllocationInputLine, now time.Time) (models.OrderAllocation, error) {
	if orderID == "" || paymentReference == "" || currency == "" || subtotalMinor <= 0 || shippingMinor < 0 || totalMinor <= 0 || len(inputs) == 0 {
		return models.OrderAllocation{}, models.ErrInvalidAllocation
	}
	if subtotalMinor > int64(^uint64(0)>>1)-shippingMinor || subtotalMinor+shippingMinor != totalMinor {
		return models.OrderAllocation{}, models.ErrInvalidAllocation
	}
	allocation := models.OrderAllocation{
		ID:                   orderID,
		PaymentReference:     paymentReference,
		Status:               "pending_payment",
		Currency:             currency,
		ItemSubtotalMinor:    subtotalMinor,
		ShippingMinor:        shippingMinor,
		TotalMinor:           totalMinor,
		Lines:                make([]models.AllocationLine, 0, len(inputs)),
		VendorSubtotals:      make(map[string]int64),
		PlatformFeesByVendor: make(map[string]int64),
		CommissionsByVendor:  make(map[string]map[string]int64),
		CreatedAt:            now.UTC(),
		UpdatedAt:            now.UTC(),
	}
	var grossTotal int64
	for _, input := range inputs {
		if input.ProductID == "" || input.VendorID == "" || input.Quantity <= 0 || input.GrossMinor <= 0 ||
			grossTotal > int64(^uint64(0)>>1)-input.GrossMinor {
			return models.OrderAllocation{}, models.ErrInvalidAllocation
		}
		platformFee, err := s.BasisPointAmountMinor(input.GrossMinor, DefaultPlatformFeeBasisPoints)
		if err != nil || platformFee != input.PlatformFeeMinor {
			return models.OrderAllocation{}, fmt.Errorf("%w: platform fee snapshot mismatch for product %s", models.ErrInvalidAllocation, input.ProductID)
		}
		if input.AffiliateUserID == "" {
			if input.AffiliateCommissionBps != 0 || input.AffiliateCommissionMinor != 0 {
				return models.OrderAllocation{}, models.ErrInvalidAllocation
			}
		} else {
			if input.AffiliateCommissionBps <= 0 || input.AffiliateCommissionBps > 10000 {
				return models.OrderAllocation{}, models.ErrInvalidAllocation
			}
			expectedCommission, feeErr := s.BasisPointAmountMinor(input.GrossMinor-platformFee, input.AffiliateCommissionBps)
			if feeErr != nil || expectedCommission != input.AffiliateCommissionMinor {
				return models.OrderAllocation{}, fmt.Errorf("%w: affiliate commission snapshot mismatch for product %s", models.ErrInvalidAllocation, input.ProductID)
			}
		}
		if platformFee > input.GrossMinor || input.AffiliateCommissionMinor > input.GrossMinor-platformFee {
			return models.OrderAllocation{}, models.ErrInvalidAllocation
		}
		line := models.AllocationLine{
			ProductID:                input.ProductID,
			VendorID:                 input.VendorID,
			Quantity:                 input.Quantity,
			GrossMinor:               input.GrossMinor,
			PlatformFeeBps:           DefaultPlatformFeeBasisPoints,
			PlatformFeeMinor:         platformFee,
			AffiliateUserID:          input.AffiliateUserID,
			AffiliateCommissionBps:   input.AffiliateCommissionBps,
			AffiliateCommissionMinor: input.AffiliateCommissionMinor,
			VendorPayableMinor:       input.GrossMinor - platformFee - input.AffiliateCommissionMinor,
		}
		allocation.Lines = append(allocation.Lines, line)
		grossTotal += input.GrossMinor
		allocation.VendorSubtotals[input.VendorID] += input.GrossMinor
		allocation.PlatformFeesByVendor[input.VendorID] += platformFee
		allocation.PlatformFeeTotalMinor += platformFee
		allocation.AffiliateCommissionTotal += input.AffiliateCommissionMinor
		allocation.VendorPayableTotalMinor += line.VendorPayableMinor
		if input.AffiliateUserID != "" {
			if allocation.CommissionsByVendor[input.VendorID] == nil {
				allocation.CommissionsByVendor[input.VendorID] = make(map[string]int64)
			}
			allocation.CommissionsByVendor[input.VendorID][input.AffiliateUserID] += input.AffiliateCommissionMinor
		}
	}
	if grossTotal != subtotalMinor || allocation.PlatformFeeTotalMinor+allocation.AffiliateCommissionTotal+allocation.VendorPayableTotalMinor != subtotalMinor {
		return models.OrderAllocation{}, models.ErrInvalidAllocation
	}
	sort.Slice(allocation.Lines, func(i int, j int) bool {
		if allocation.Lines[i].VendorID == allocation.Lines[j].VendorID {
			return allocation.Lines[i].ProductID < allocation.Lines[j].ProductID
		}
		return allocation.Lines[i].VendorID < allocation.Lines[j].VendorID
	})
	snapshot := models.AllocationSnapshot{
		OrderID:          orderID,
		PaymentReference: paymentReference,
		Currency:         currency,
		SubtotalMinor:    subtotalMinor,
		ShippingMinor:    shippingMinor,
		TotalMinor:       totalMinor,
		Lines:            allocation.Lines,
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return models.OrderAllocation{}, err
	}
	hash := sha256.Sum256(encoded)
	allocation.SnapshotHash = hex.EncodeToString(hash[:])
	return allocation, nil
}

func (s *LedgerService) PersistOrderAllocation(ctx context.Context, allocation models.OrderAllocation) (models.OrderAllocation, error) {
	return s.repo.PersistOrderAllocation(ctx, allocation)
}

func (s *LedgerService) ValidateBalancedEntries(txs []models.LedgerTransaction) error {
	if len(txs) < 2 {
		return models.ErrInvalidEntry
	}
	currency := txs[0].Currency
	keys := make(map[string]struct{}, len(txs))
	var debits, credits int64
	for _, tx := range txs {
		if tx.ID == "" || tx.Account == "" || tx.Reference == "" || tx.IdempotencyKey == "" ||
			tx.Amount <= 0 || tx.Currency == "" || tx.Currency != currency {
			return models.ErrInvalidEntry
		}
		if _, exists := keys[tx.IdempotencyKey]; exists {
			return fmt.Errorf("%w: duplicate idempotency key", models.ErrInvalidEntry)
		}
		keys[tx.IdempotencyKey] = struct{}{}
		switch tx.Direction {
		case "debit":
			if debits > math.MaxInt64-tx.Amount {
				return models.ErrInvalidEntry
			}
			debits += tx.Amount
		case "credit":
			if credits > math.MaxInt64-tx.Amount {
				return models.ErrInvalidEntry
			}
			credits += tx.Amount
		default:
			return models.ErrInvalidEntry
		}
	}
	if debits != credits {
		return models.ErrUnbalancedEntries
	}
	return nil
}

func (s *LedgerService) InsertBalancedEntries(ctx context.Context, txs []models.LedgerTransaction) error {
	if err := s.ValidateBalancedEntries(txs); err != nil {
		return err
	}
	return s.repo.InsertBalancedEntries(ctx, txs)
}

func (s *LedgerService) AccountBalances(ctx context.Context, accounts ...string) (map[string]int64, error) {
	return s.repo.AccountBalances(ctx, accounts...)
}

func (s *LedgerService) PostBalancedEntries(ctx context.Context, txs []models.LedgerTransaction) error {
	if err := s.ValidateBalancedEntries(txs); err != nil {
		return err
	}
	return s.repo.PostBalancedEntries(ctx, txs)
}

func (s *LedgerService) PlatformFeeMinor(subtotalMinor int64) (int64, error) {
	return PlatformFeeMinor(subtotalMinor)
}

func PlatformFeeMinor(subtotalMinor int64) (int64, error) {
	if subtotalMinor < 0 {
		return 0, models.ErrInvalidEntry
	}
	fee := subtotalMinor / 10000 * DefaultPlatformFeeBasisPoints
	remainder := subtotalMinor % 10000
	fee += (remainder*DefaultPlatformFeeBasisPoints + 5000) / 10000
	return fee, nil
}

func (s *LedgerService) BasisPointAmountMinor(amountMinor int64, basisPoints int64) (int64, error) {
	if amountMinor < 0 || basisPoints < 0 || basisPoints > 10000 {
		return 0, models.ErrInvalidEntry
	}
	amount := amountMinor / 10000 * basisPoints
	remainder := amountMinor % 10000
	return amount + (remainder*basisPoints+5000)/10000, nil
}

func (s *LedgerService) BuildOrderPaymentEntries(reference string, currency string, totalMinor int64, shippingMinor int64, vendorSubtotals map[string]int64, now time.Time) ([]models.LedgerTransaction, error) {
	return s.BuildOrderPaymentEntriesWithCommissions(reference, currency, totalMinor, shippingMinor, vendorSubtotals, nil, now)
}

func (s *LedgerService) BuildOrderPaymentEntriesWithCommissions(reference string, currency string, totalMinor int64, shippingMinor int64, vendorSubtotals map[string]int64, commissionsByVendor map[string]map[string]int64, now time.Time) ([]models.LedgerTransaction, error) {
	return s.BuildOrderPaymentEntriesWithAllocations(reference, currency, totalMinor, shippingMinor, vendorSubtotals, nil, commissionsByVendor, now)
}

func (s *LedgerService) BuildOrderPaymentEntriesWithAllocations(reference string, currency string, totalMinor int64, shippingMinor int64, vendorSubtotals map[string]int64, platformFeesByVendor map[string]int64, commissionsByVendor map[string]map[string]int64, now time.Time) ([]models.LedgerTransaction, error) {
	if reference == "" || currency == "" || totalMinor <= 0 || shippingMinor < 0 || len(vendorSubtotals) == 0 {
		return nil, models.ErrInvalidEntry
	}
	var subtotal int64
	for vendorID, amount := range vendorSubtotals {
		if vendorID == "" || amount <= 0 || subtotal > math.MaxInt64-amount {
			return nil, models.ErrInvalidEntry
		}
		subtotal += amount
	}
	if subtotal > math.MaxInt64-shippingMinor || subtotal+shippingMinor != totalMinor {
		return nil, models.ErrInvalidEntry
	}
	txs := make([]models.LedgerTransaction, 0, len(vendorSubtotals)+3)
	appendEntry := func(account string, amount int64, direction string) {
		if amount <= 0 {
			return
		}
		key := reference + ":payment:" + account + ":" + direction
		txs = append(txs, models.LedgerTransaction{
			ID:             key,
			Account:        account,
			Reference:      reference,
			Amount:         amount,
			Currency:       currency,
			Direction:      direction,
			IdempotencyKey: key,
			CreatedAt:      now.UTC(),
		})
	}
	appendEntry("asset:paystack_clearing", totalMinor, "debit")
	var platformFeeTotal int64
	affiliateTotals := make(map[string]int64)
	for vendorID, amount := range vendorSubtotals {
		fee, hasSnapshottedFee := platformFeesByVendor[vendorID]
		if !hasSnapshottedFee {
			var err error
			fee, err = s.PlatformFeeMinor(amount)
			if err != nil {
				return nil, err
			}
		}
		if fee < 0 || fee > amount || platformFeeTotal > math.MaxInt64-fee {
			return nil, models.ErrInvalidEntry
		}
		platformFeeTotal += fee
		var vendorCommission int64
		for affiliateID, commission := range commissionsByVendor[vendorID] {
			if affiliateID == "" || commission < 0 || vendorCommission > math.MaxInt64-commission {
				return nil, models.ErrInvalidEntry
			}
			vendorCommission += commission
			affiliateTotals[affiliateID] += commission
		}
		if vendorCommission > amount-fee {
			return nil, models.ErrInvalidEntry
		}
		appendEntry("liability:vendor_pending:"+vendorID, amount-fee-vendorCommission, "credit")
	}
	for vendorID := range platformFeesByVendor {
		if _, ok := vendorSubtotals[vendorID]; !ok {
			return nil, models.ErrInvalidEntry
		}
	}
	for vendorID := range commissionsByVendor {
		if _, ok := vendorSubtotals[vendorID]; !ok {
			return nil, models.ErrInvalidEntry
		}
	}
	for affiliateID, commission := range affiliateTotals {
		appendEntry("liability:affiliate_pending:"+affiliateID, commission, "credit")
	}
	appendEntry("revenue:platform_fee", platformFeeTotal, "credit")
	appendEntry("liability:shipping_collected", shippingMinor, "credit")
	if err := s.ValidateBalancedEntries(txs); err != nil {
		return nil, err
	}
	return txs, nil
}

func (s *LedgerService) BuildVendorReleaseEntries(reference string, vendorID string, currency string, amountMinor int64, now time.Time) ([]models.LedgerTransaction, error) {
	if reference == "" || vendorID == "" || currency == "" || amountMinor <= 0 {
		return nil, models.ErrInvalidEntry
	}
	return []models.LedgerTransaction{
		{
			ID:             reference + ":release:pending:" + vendorID,
			Account:        "liability:vendor_pending:" + vendorID,
			Reference:      reference,
			Amount:         amountMinor,
			Currency:       currency,
			Direction:      "debit",
			IdempotencyKey: reference + ":release:pending:" + vendorID,
			CreatedAt:      now.UTC(),
		},
		{
			ID:             reference + ":release:available:" + vendorID,
			Account:        "liability:vendor_available:" + vendorID,
			Reference:      reference,
			Amount:         amountMinor,
			Currency:       currency,
			Direction:      "credit",
			IdempotencyKey: reference + ":release:available:" + vendorID,
			CreatedAt:      now.UTC(),
		},
	}, nil
}

func (s *LedgerService) BuildAffiliateReleaseEntries(reference string, affiliateID string, currency string, amountMinor int64, now time.Time) ([]models.LedgerTransaction, error) {
	if reference == "" || affiliateID == "" || currency == "" || amountMinor <= 0 {
		return nil, models.ErrInvalidEntry
	}
	return []models.LedgerTransaction{
		{
			ID:             reference + ":affiliate-release:pending:" + affiliateID,
			Account:        "liability:affiliate_pending:" + affiliateID,
			Reference:      reference,
			Amount:         amountMinor,
			Currency:       currency,
			Direction:      "debit",
			IdempotencyKey: reference + ":affiliate-release:pending:" + affiliateID,
			CreatedAt:      now.UTC(),
		},
		{
			ID:             reference + ":affiliate-release:available:" + affiliateID,
			Account:        "liability:affiliate_available:" + affiliateID,
			Reference:      reference,
			Amount:         amountMinor,
			Currency:       currency,
			Direction:      "credit",
			IdempotencyKey: reference + ":affiliate-release:available:" + affiliateID,
			CreatedAt:      now.UTC(),
		},
	}, nil
}
