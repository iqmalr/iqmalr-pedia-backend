package dto

type PromotionStatisticsQuery struct {
	StartDate string `form:"startDate"`
	EndDate   string `form:"endDate"`
}

type PromotionStatisticsResponse struct {
	PromotionID     string           `json:"promotionId"`
	Name            string           `json:"name"`
	Period          PeriodInfo       `json:"period"`
	Overview        StatOverview     `json:"overview"`
	RedemptionByDay []DayRedemption  `json:"redemptionByDay"`
	UserSegments    UserSegmentStat  `json:"userSegments"`
	ConversionRate  float64          `json:"conversionRate"`
}

type PeriodInfo struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type StatOverview struct {
	TotalRedemptions  int     `json:"totalRedemptions"`
	TotalDiscount     float64 `json:"totalDiscount"`
	TotalOrders       int     `json:"totalOrders"`
	TotalOrderValue   float64 `json:"totalOrderValue"`
	AverageOrderValue float64 `json:"averageOrderValue"`
	AverageDiscount   float64 `json:"averageDiscount"`
}

type DayRedemption struct {
	Date        string  `json:"date"`
	Redemptions int     `json:"redemptions"`
	Discount    float64 `json:"discount"`
}

type UserSegmentStat struct {
	NewCustomers      int `json:"newCustomers"`
	ExistingCustomers int `json:"existingCustomers"`
}

// UsageAggregateQuery binds GET /internal/coupons/usage-aggregate query params.
type UsageAggregateQuery struct {
	From string `form:"from"` // YYYY-MM-DD
	To   string `form:"to"`   // YYYY-MM-DD
}

// UsageAggregateItem is one coupon's aggregated usage within the queried period.
type UsageAggregateItem struct {
	CouponID      string  `json:"couponId"`
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	Redemptions   int     `json:"redemptions"`
	UniqueUsers   int     `json:"uniqueUsers"`
	DiscountTotal float64 `json:"discountTotal"`
	OrderRevenue  float64 `json:"orderRevenue"`
}

// UsageAggregateResponse is the response for /internal/coupons/usage-aggregate.
type UsageAggregateResponse struct {
	Coupons []UsageAggregateItem `json:"coupons"`
	Period  PeriodInfo           `json:"period"`
}
