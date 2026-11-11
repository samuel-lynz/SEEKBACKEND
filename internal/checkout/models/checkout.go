package models

type QuoteRequest struct {
	Items []CartItem `json:"items"`
}

type CartItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type QuotedItem struct {
	ProductID                   string `json:"product_id"`
	VendorID                    string `json:"vendor_id"`
	Name                        string `json:"name"`
	Quantity                    int    `json:"quantity"`
	UnitPriceMinor              int64  `json:"unit_price_minor"`
	LineTotalMinor              int64  `json:"line_total_minor"`
	PlatformFeeMinor            int64  `json:"-"`
	InventoryTracked            bool   `json:"-"`
	AffiliateEnabled            bool   `json:"-"`
	AffiliateCommissionType     string `json:"-"`
	AffiliateCommissionValueBps int64  `json:"-"`
}

type Quote struct {
	Items         []QuotedItem `json:"items"`
	SubtotalMinor int64        `json:"subtotal_minor"`
	ShippingMinor int64        `json:"shipping_minor"`
	TaxMinor      int64        `json:"tax_minor"`
	TotalMinor    int64        `json:"total_minor"`
	Currency      string       `json:"currency"`
}
