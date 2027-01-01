package shop

// BuyResult contains the result of a shop item purchase
type BuyResult struct {
	Spent         []CurrencySpent          `json:"spent,omitempty"`
	NewMoney      int64                    `json:"newMoney"`
	Cost          int64                    `json:"cost"`
	CurrencyType  int                      `json:"currencyType"`
	ItemData      map[string]interface{}   `json:"itemData"`
	AddedItemDTO  map[string]interface{}   `json:"addedItemDto"`
	AddedItemDTOs []map[string]interface{} `json:"addedItemDtos"`
}

// CurrencySpent is one event or medal currency a purchase used: the balance key the client knows, what was paid and
// what is left.
type CurrencySpent struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Amount int64  `json:"amount"`
	Left   int64  `json:"left"`
}

type SellResult struct {
	NewMoney int64 `json:"newMoney"`
	SlotSID  int   `json:"slotSid"`
}

type ExchangeResult struct {
	NewPoints     int                      `json:"newPoints"`
	CurrencyKey   string                   `json:"currencyKey,omitempty"`
	ItemData      map[string]interface{}   `json:"itemData"`
	AddedItemDTOs []map[string]interface{} `json:"addedItemDtos"`
	Used          map[string]int           `json:"used,omitempty"`
}

// RepairResult contains the result of repairing items
type RepairResult struct {
	NewMoney int64 `json:"newMoney"`
}

// UpdateLimitResult contains purchase limit information
type UpdateLimitResult struct {
	DayDict   map[string]int `json:"dayDict" amf0:"dayDict"`
	WeekDict  map[string]int `json:"weekDict" amf0:"weekDict"`
	MonthDict map[string]int `json:"monthDict" amf0:"monthDict"`
	TotalDict map[string]int `json:"totalDict" amf0:"totalDict"`
}

// ChangeMoneyTypeResult contains the result of changing money type
type ChangeMoneyTypeResult struct {
	Flag bool `json:"flag"`
	Num  int  `json:"num"`
}

// PurchaseRequest represents a single purchase item in batch purchases
type PurchaseRequest struct {
	ShopSlotID int `json:"shopSlotId"`
	Amount     int `json:"amount"`
}

// BuySystemItemMultiResult contains the result of buying multiple system shop items
type BuySystemItemMultiResult struct {
	Success       bool                     `json:"success"`
	Items         []map[string]interface{} `json:"items"`
	NewMoney      int64                    `json:"newMoney"`
	CurrencyType  int                      `json:"currencyType"`
	AddedItemDTOs []map[string]interface{} `json:"addedItemDtos"`
}

type VIPShopConfigResult struct {
	Flag        bool                     `json:"flag"`
	VIPShop     []map[string]interface{} `json:"vipShop"`
	ReflashTime int64                    `json:"reflashTime"`
	ShopDynamic []map[string]interface{} `json:"shopDynamic"`
	SyncGold    bool                     `json:"syncGold"`
	Gold        int64                    `json:"gold"`
}

type VIPShopPurchaseResult struct {
	Flag        bool                     `json:"flag"`
	ShopDynamic []map[string]interface{} `json:"shopDynamic"`
	Purchase    *BuyResult               `json:"purchase"`
}
