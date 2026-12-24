package github

type User struct {
	Login string `json:"login"`
	Name  string `json:"name"`
}

type TimePeriod struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

type PremiumRequestUsageItem struct {
	Product          string  `json:"product"`
	SKU              string  `json:"sku"`
	Model            string  `json:"model"`
	UnitType         string  `json:"unitType"`
	PricePerUnit     float64 `json:"pricePerUnit"`
	GrossQuantity    float64 `json:"grossQuantity"`
	GrossAmount      float64 `json:"grossAmount"`
	DiscountQuantity float64 `json:"discountQuantity"`
	DiscountAmount   float64 `json:"discountAmount"`
	NetQuantity      float64 `json:"netQuantity"`
	NetAmount        float64 `json:"netAmount"`
}

type PremiumRequestUsageReport struct {
	TimePeriod TimePeriod                `json:"timePeriod"`
	User       string                    `json:"user"`
	Product    string                    `json:"product"`
	Model      string                    `json:"model"`
	UsageItems []PremiumRequestUsageItem `json:"usageItems"`
}

type AICreditUsageItem struct {
	Product          string  `json:"product"`
	SKU              string  `json:"sku"`
	Model            string  `json:"model"`
	UnitType         string  `json:"unitType"`
	PricePerUnit     float64 `json:"pricePerUnit"`
	GrossQuantity    float64 `json:"grossQuantity"`
	GrossAmount      float64 `json:"grossAmount"`
	DiscountQuantity float64 `json:"discountQuantity"`
	DiscountAmount   float64 `json:"discountAmount"`
	NetQuantity      float64 `json:"netQuantity"`
	NetAmount        float64 `json:"netAmount"`
	TokenInput       int64   `json:"tokenInput"`
	TokenOutput      int64   `json:"tokenOutput"`
	TokenImageInput  int64   `json:"tokenImageInput"`
	TokenImageOutput int64   `json:"tokenImageOutput"`
	TokenCacheRead   int64   `json:"tokenCacheRead"`
	TokenCacheWrite  int64   `json:"tokenCacheWrite"`
}

type AICreditUsageReport struct {
	TimePeriod TimePeriod          `json:"timePeriod"`
	User       string              `json:"user"`
	Product    string              `json:"product"`
	Model      string              `json:"model"`
	UsageItems []AICreditUsageItem `json:"usageItems"`
}

type UsageSummaryItem struct {
	Product          string  `json:"product"`
	SKU              string  `json:"sku"`
	UnitType         string  `json:"unitType"`
	PricePerUnit     float64 `json:"pricePerUnit"`
	GrossQuantity    float64 `json:"grossQuantity"`
	GrossAmount      float64 `json:"grossAmount"`
	DiscountQuantity float64 `json:"discountQuantity"`
	DiscountAmount   float64 `json:"discountAmount"`
	NetQuantity      float64 `json:"netQuantity"`
	NetAmount        float64 `json:"netAmount"`
}

type UsageSummaryReport struct {
	TimePeriod TimePeriod         `json:"timePeriod"`
	User       string             `json:"user"`
	Repository string             `json:"repository"`
	Product    string             `json:"product"`
	SKU        string             `json:"sku"`
	UsageItems []UsageSummaryItem `json:"usageItems"`
}

type BudgetAlerting struct {
	WillAlert       bool     `json:"will_alert"`
	AlertRecipients []string `json:"alert_recipients"`
}

type Budget struct {
	ID                  string         `json:"id"`
	BudgetType          string         `json:"budget_type"`
	BudgetAmount        float64        `json:"budget_amount"` // docs show integer but be tolerant
	PreventFurtherUsage bool           `json:"prevent_further_usage"`
	BudgetScope         string         `json:"budget_scope"`
	BudgetEntityName    string         `json:"budget_entity_name"`
	User                string         `json:"user"`
	ConsumedAmount      float64        `json:"consumed_amount"`
	BudgetProductSKU    string         `json:"budget_product_sku"`
	BudgetAlerting      BudgetAlerting `json:"budget_alerting"`
	ExpiresAt           string         `json:"expires_at"`
}

type BudgetsResponse struct {
	Budgets         []Budget `json:"budgets"`
	User            string   `json:"user"`
	HasNextPage     bool     `json:"has_next_page"`
	TotalCount      int      `json:"total_count"`
	EffectiveBudget *struct {
		ID             string  `json:"id"`
		BudgetAmount   float64 `json:"budget_amount"`
		ConsumedAmount float64 `json:"consumed_amount"`
	} `json:"effective_budget"`
}
