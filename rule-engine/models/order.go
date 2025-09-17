package models

type Order struct {
	UserID        string  `json:"user_id"`
	ItemName      string  `json:"item_name"`
	Price         float64 `json:"price"`
	CouponCode    string  `json:"coupon_code"`
	PaymentMethod string  `json:"payment_method"`
	IsFestival    bool    `json:"is_festival"`
	Discount      float64 `json:"discount"`
	FinalPrice    float64 `json:"final_price"`
}
