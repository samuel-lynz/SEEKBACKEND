package models

type ShippingCalcRequest struct {
	Region      string  `json:"region"`       // e.g., "Greater Accra", "Ashanti"
	City        string  `json:"city"`         // e.g., "Accra", "Kumasi"
	TotalWeight float64 `json:"total_weight"` // in kilograms
}

type ShippingZone struct {
	Region        string `bson:"_id" json:"region"`
	BaseRateMinor int64  `bson:"base_rate_minor" json:"base_rate_minor"`
	Delivery      string `bson:"delivery" json:"delivery"`
}

type ShippingCalcResponse struct {
	Region            string `json:"region"`
	City              string `json:"city"`
	ShippingFeeMinor  int64  `json:"shipping_fee_minor"`
	Currency          string `json:"currency"`
	EstimatedDelivery string `json:"estimated_delivery"`
}
