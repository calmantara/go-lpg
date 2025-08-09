package main

type Response struct {
	Success bool   `json:"success"`
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

type VerifyNik struct {
	NationalityID           string         `json:"nationalityId"`
	FamilyID                string         `json:"familyId"`
	FamilyIDEncrypted       string         `json:"familyIdEncrypted"`
	Name                    string         `json:"name"`
	Email                   string         `json:"email"`
	PhoneNumber             string         `json:"phoneNumber"`
	CustomerTypes           []CustomerType `json:"customerTypes"`
	ChannelInject           string         `json:"channelInject"`
	IsAgreedTermsConditions bool           `json:"isAgreedTermsConditions"`
	IsCompleted             bool           `json:"isCompleted"`
	IsSubsidi               bool           `json:"isSubsidi"`
	IsRecommendationLetter  bool           `json:"isRecommendationLetter"`
	IsBlocked               bool           `json:"isBlocked"`
	IsBusinessType          bool           `json:"isBusinessType"`
	IsBusinessName          bool           `json:"isBusinessName"`
	Token                   string         `json:"token"`
	CountDownTime           int            `json:"countDownTime"`
}

type CustomerType struct {
	Name          string `json:"name"`
	SourceTypeID  int    `json:"sourceTypeId"`
	Status        int    `json:"status"`
	Verifications []any  `json:"verifications"`
	Merchant      any    `json:"merchant"`
	IsBlocked     bool   `json:"isBlocked"`
	IsQuotaValid  bool   `json:"isQuotaValid"`
	RegisteredAt  string `json:"registeredAt"`
}

type Product struct {
	RegistrationID  string `json:"registrationId"`
	StoreName       string `json:"storeName"`
	ProductID       string `json:"productId"`
	ProductName     string `json:"productName"`
	StockAvailable  int    `json:"stockAvailable"`
	StockRedeem     int    `json:"stockRedeem"`
	Sold            int    `json:"sold"`
	Modal           int    `json:"modal"`
	Price           int    `json:"price"`
	ProductMinPrice int    `json:"productMinPrice"`
	ProductMaxPrice int    `json:"productMaxPrice"`
	Image           string `json:"image"`
	StockDate       string `json:"stockDate"`
	LastStock       int    `json:"lastStock"`
	LastStockDate   string `json:"lastStockDate"`
	LastSyncAt      string `json:"lastSyncAt"`
}

type QuotaRemaining struct {
	Daily   int `json:"daily"`
	Monthly int `json:"monthly"`
	All     int `json:"all"`
	Family  int `json:"family"`
}

type TransactionRequest struct {
	Products []ProductOrder `json:"products"`
	Subsidi  Subsidi        `json:"subsidi"`
	Token    string         `json:"token"`
}
type ProductOrder struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}
type Subsidi struct {
	Nik               string `json:"nik"`
	FamilyIDEncrypted string `json:"familyIdEncrypted"`
	Category          string `json:"category"`
	Nama              string `json:"nama"`
	ChannelInject     string `json:"channelInject"`
	SourceTypeID      int    `json:"sourceTypeId"`
}

type TransactionResponse struct {
	TransactionID      string `json:"transactionId"`
	TransactionUniqKey string `json:"transactionUniqKey"`
}
