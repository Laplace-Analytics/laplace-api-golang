package laplace

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type FundType string

const (
	FundTypeStockUmbrella           FundType = "STOCK_UMBRELLA_FUND"
	FundTypeVariableUmbrella        FundType = "VARIABLE_UMBRELLA_FUND"
	FundTypeParticipationUmbrella   FundType = "PARTICIPATION_UMBRELLA_FUND"
	FundTypeFlexibleUmbrella        FundType = "FLEXIBLE_UMBRELLA_FUND"
	FundTypeFundBasketUmbrella      FundType = "FUND_BASKET_UMBRELLA_FUND"
	FundTypeMoneyMarketUmbrella     FundType = "MONEY_MARKET_UMBRELLA_FUND"
	FundTypePreciousMetalsUmbrella  FundType = "PRECIOUS_METALS_UMBRELLA_FUND"
	FundTypeDebtInstrumentsUmbrella FundType = "DEBT_INSTRUMENTS_UMBRELLA_FUND"
	FundTypeMixedUmbrella           FundType = "MIXED_UMBRELLA_FUND"
	FundTypeUnknown                 FundType = "UNKNOWN_FUND_TYPE"
)

type FundContentType string

const (
	FundContentTypeBistStock         FundContentType = "BIST_STOCK"
	FundContentTypeOtherStock        FundContentType = "OTHER_STOCK"
	FundContentTypeTurkishEurobond   FundContentType = "TURKISH_EUROBOND"
	FundContentTypeForeignEurobond   FundContentType = "FOREIGN_EUROBOND"
	FundContentTypeLocalFund         FundContentType = "LOCAL_FUND"
	FundContentTypeForeignFund       FundContentType = "FOREIGN_FUND"
	FundContentTypeExchange          FundContentType = "EXCHANGE"
	FundContentTypeCommodity         FundContentType = "COMMODITY"
	FundContentTypeGovernmentBonds   FundContentType = "GOVERNMENT_BONDS"
	FundContentTypeRepo              FundContentType = "REPO"
	FundContentTypeReverseRepo       FundContentType = "REVERSE_REPO"
	FundContentTypePrivateSectorDebt FundContentType = "PRIVATE_SECTOR_DEBT"
	FundContentTypeViopCashGuarantee FundContentType = "VIOP_CASH_GUARANTEE"
	FundContentTypeDeposit           FundContentType = "DEPOSIT"
	FundContentTypeOther             FundContentType = "OTHER"
	FundContentTypeUnknown           FundContentType = "UNKNOWN"
)

type FundStatus string

const (
	FundStatusActive        FundStatus = "ACTIVE"
	FundStatusSuspended     FundStatus = "SUSPENDED"
	FundStatusInLiquidation FundStatus = "IN_LIQUIDATION"
	FundStatusLiquidated    FundStatus = "LIQUIDATED"
	FundStatusMerged        FundStatus = "MERGED"
	FundStatusUnknown       FundStatus = "UNKNOWN"
)

type FundHolderType string

const (
	FundHolderTypePortfolioManager FundHolderType = "PORTFOLIO_MANAGER"
	FundHolderTypePensionCompany   FundHolderType = "PENSION_COMPANY"
	FundHolderTypeUnknown          FundHolderType = "UNKNOWN"
)

type FundOwnershipBasis string

const (
	FundOwnershipBasisUnknown   FundOwnershipBasis = "UNKNOWN"
	FundOwnershipBasisCapital   FundOwnershipBasis = "CAPITAL"
	FundOwnershipBasisFreeFloat FundOwnershipBasis = "FREE_FLOAT"
)

type FundAssetCategory string

const (
	FundAssetCategoryOther                                  FundAssetCategory = "OTHER"
	FundAssetCategoryEquity                                 FundAssetCategory = "EQUITY"
	FundAssetCategoryLiquidDeposit                          FundAssetCategory = "LIQUID_DEPOSIT"
	FundAssetCategoryFuturesCashCollateral                  FundAssetCategory = "FUTURES_CASH_COLLATERAL"
	FundAssetCategoryInvestmentFunds                        FundAssetCategory = "INVESTMENT_FUNDS"
	FundAssetCategoryParticipationAccount                   FundAssetCategory = "PARTICIPATION_ACCOUNT"
	FundAssetCategoryPreciousMetals                         FundAssetCategory = "PRECIOUS_METALS"
	FundAssetCategoryCorporateBond                          FundAssetCategory = "CORPORATE_BOND"
	FundAssetCategoryCurrency                               FundAssetCategory = "CURRENCY"
	FundAssetCategoryPublicExternalDebtSecurities           FundAssetCategory = "PUBLIC_EXTERNAL_DEBT_SECURITIES"
	FundAssetCategoryPrivateSectorExternalDebtSecurities    FundAssetCategory = "PRIVATE_SECTOR_EXTERNAL_DEBT_SECURITIES"
	FundAssetCategoryPublicLeaseCertificates                FundAssetCategory = "PUBLIC_LEASE_CERTIFICATES"
	FundAssetCategoryPrivateSectorLeaseCertificates         FundAssetCategory = "PRIVATE_SECTOR_LEASE_CERTIFICATES"
	FundAssetCategoryForeignExchangeTradedFunds             FundAssetCategory = "FOREIGN_EXCHANGE_TRADED_FUNDS"
	FundAssetCategoryPublicLeaseCertificatesCurrency        FundAssetCategory = "PUBLIC_LEASE_CERTIFICATES_CURRENCY"
	FundAssetCategoryGovernmentBond                         FundAssetCategory = "GOVERNMENT_BOND"
	FundAssetCategoryPrivateSectorLeaseCertificatesCurrency FundAssetCategory = "PRIVATE_SECTOR_LEASE_CERTIFICATES_CURRENCY"
	FundAssetCategoryUnknown                                FundAssetCategory = "UNKNOWN"
)

type HistoricalFundPricePeriod string

const (
	HistoricalFundPricePeriodOneWeek    HistoricalFundPricePeriod = "1H"
	HistoricalFundPricePeriodOneMonth   HistoricalFundPricePeriod = "1A"
	HistoricalFundPricePeriodThreeMonth HistoricalFundPricePeriod = "3A"
	HistoricalFundPricePeriodOneYear    HistoricalFundPricePeriod = "1Y"
	HistoricalFundPricePeriodThreeYear  HistoricalFundPricePeriod = "3Y"
	HistoricalFundPricePeriodFiveYear   HistoricalFundPricePeriod = "5Y"
)

type FundStatusInfo struct {
	Active              bool        `json:"active"`
	Status              *FundStatus `json:"status,omitempty"`
	StatusEffectiveDate *time.Time  `json:"statusEffectiveDate,omitempty"`
	StatusSource        *string     `json:"statusSource,omitempty"`
}

type Fund struct {
	AssetType           AssetType   `json:"assetType"`
	Name                string      `json:"name"`
	Symbol              string      `json:"symbol"`
	Active              bool        `json:"active"`
	Status              *FundStatus `json:"status,omitempty"`
	StatusEffectiveDate *time.Time  `json:"statusEffectiveDate,omitempty"`
	StatusSource        *string     `json:"statusSource,omitempty"`
	ManagementFee       float64     `json:"managementFee"`
	RiskLevel           int         `json:"riskLevel"`
	FundType            FundType    `json:"fundType"`
	OwnerSymbol         string      `json:"ownerSymbol"`
}

type FundStats struct {
	YearBeta         float64         `json:"yearBeta"`
	YearStdev        float64         `json:"yearStdev"`
	YtdReturn        float64         `json:"ytdReturn"`
	YearMomentum     float64         `json:"yearMomentum"`
	YearlyReturn     float64         `json:"yearlyReturn"`
	MonthlyReturn    float64         `json:"monthlyReturn"`
	FiveYearReturn   float64         `json:"fiveYearReturn"`
	SixMonthReturn   float64         `json:"sixMonthReturn"`
	ThreeYearReturn  float64         `json:"threeYearReturn"`
	ThreeMonthReturn float64         `json:"threeMonthReturn"`
	FundStatus       *FundStatusInfo `json:"fundStatus,omitempty"`
}

type FundAsset struct {
	Type               FundContentType `json:"type"`
	Symbol             string          `json:"symbol"`
	WholePercentage    float64         `json:"wholePercentage"`
	CategoryPercentage float64         `json:"categoryPercentage"`
	Quantity           *float64        `json:"quantity"`
	MarketValue        *float64        `json:"marketValue"`
}

type FundOtherHolding struct {
	Type            FundContentType `json:"type"`
	Code            string          `json:"code"`
	Name            string          `json:"name,omitempty"`
	WholePercentage *float64        `json:"wholePercentage"`
	Quantity        *float64        `json:"quantity"`
	MarketValue     *float64        `json:"marketValue"`
}

type FundDistribution struct {
	Date                  time.Time                  `json:"date"`
	PublishedDate         *time.Time                 `json:"publishedDate,omitempty"`
	CategoryAsOfDate      time.Time                  `json:"categoryAsOfDate"`
	HoldingsPublishedDate *time.Time                 `json:"holdingsPublishedDate,omitempty"`
	PeriodEndDate         *time.Time                 `json:"periodEndDate,omitempty"`
	Categories            []FundDistributionCategory `json:"categories"`
	OtherHoldings         []FundOtherHolding         `json:"otherHoldings,omitempty"`
	FundStatus            *FundStatusInfo            `json:"fundStatus,omitempty"`
}

type FundDistributionCategory struct {
	Category   FundAssetCategory `json:"category"`
	Percentage float64           `json:"percentage"`
	Assets     []FundAsset       `json:"assets,omitempty"`
}

type FundHistoricalPrice struct {
	Aum           float64   `json:"aum"`
	Date          time.Time `json:"date"`
	Price         float64   `json:"price"`
	ShareCount    float64   `json:"shareCount"`
	InvestorCount int       `json:"investorCount"`
}

type FundPrices struct {
	FundStatus *FundStatusInfo       `json:"fundStatus,omitempty"`
	Prices     []FundHistoricalPrice `json:"prices"`
}

type FundMajorHolderPosition struct {
	Symbol                 string             `json:"symbol"`
	IssuerName             string             `json:"issuerName"`
	OwnershipRatio         *float64           `json:"ownershipRatio"`
	PreviousOwnershipRatio *float64           `json:"previousOwnershipRatio"`
	OwnershipBasis         FundOwnershipBasis `json:"ownershipBasis"`
	TransactionDate        *time.Time         `json:"transactionDate"`
}

type FundMajorHolderDisclosure struct {
	FundSymbols     []string                  `json:"fundSymbols"`
	HolderName      string                    `json:"holderName"`
	HolderType      FundHolderType            `json:"holderType"`
	PublishedDate   time.Time                 `json:"publishedDate"`
	DisclosureIndex int                       `json:"disclosureIndex"`
	KapUrl          string                    `json:"kapUrl"`
	Subject         string                    `json:"subject"`
	Positions       []FundMajorHolderPosition `json:"positions"`
}

type GetFundMajorHoldersParams struct {
	Region      Region
	Symbol      string
	StockSymbol string
	Page        *int
	PageSize    *int
}

// GetFunds retrieves a paginated list of investment funds for the specified region with basic fund information.
func (c *Client) GetFunds(ctx context.Context, region Region, page int, pageSize int) ([]Fund, error) {
	return c.getFunds(ctx, region, "", page, pageSize)
}

// GetFundsByStatus retrieves a paginated list of investment funds that have the given lifecycle status. GetFunds lists every fund, closed ones included.
func (c *Client) GetFundsByStatus(ctx context.Context, region Region, status FundStatus, page int, pageSize int) ([]Fund, error) {
	return c.getFunds(ctx, region, status, page, pageSize)
}

func (c *Client) getFunds(ctx context.Context, region Region, status FundStatus, page int, pageSize int) ([]Fund, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/fund", c.baseUrl), nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("region", string(region))
	q.Add("page", strconv.Itoa(page))
	q.Add("pageSize", strconv.Itoa(pageSize))
	if status != "" {
		q.Add("status", string(status))
	}
	req.URL.RawQuery = q.Encode()

	resp, err := sendRequest[[]Fund](ctx, c, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GetFundStats fetches comprehensive statistical data for a specific fund including returns, risk metrics, and performance indicators.
func (c *Client) GetFundStats(ctx context.Context, symbol string, region Region) (*FundStats, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/fund/stats", c.baseUrl), nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("symbol", symbol)
	q.Add("region", string(region))
	req.URL.RawQuery = q.Encode()

	resp, err := sendRequest[FundStats](ctx, c, req)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetFundDistribution retrieves detailed asset allocation and distribution information for a specific fund.
func (c *Client) GetFundDistribution(ctx context.Context, symbol string, region Region) (*FundDistribution, error) {
	return c.getFundDistribution(ctx, symbol, region, nil)
}

// GetFundDistributionByDate retrieves the distribution of the fund's KAP portfolio report published on the given day (only the date part is sent).
// It returns a *LaplaceHTTPError with HTTPStatus 404 when no report was published that day.
func (c *Client) GetFundDistributionByDate(ctx context.Context, symbol string, region Region, date time.Time) (*FundDistribution, error) {
	return c.getFundDistribution(ctx, symbol, region, &date)
}

func (c *Client) getFundDistribution(ctx context.Context, symbol string, region Region, date *time.Time) (*FundDistribution, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/fund/distribution", c.baseUrl), nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("symbol", symbol)
	q.Add("region", string(region))
	if date != nil {
		q.Add("date", date.Format(time.DateOnly))
	}
	req.URL.RawQuery = q.Encode()

	resp, err := sendRequest[FundDistribution](ctx, c, req)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetHistoricalFundPrices retrieves historical price data for a fund over the specified time period.
func (c *Client) GetHistoricalFundPrices(ctx context.Context, symbol string, region Region, period HistoricalFundPricePeriod) ([]FundHistoricalPrice, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/fund/price", c.baseUrl), nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("symbol", symbol)
	q.Add("region", string(region))
	q.Add("period", string(period))
	req.URL.RawQuery = q.Encode()

	resp, err := sendRequest[[]FundHistoricalPrice](ctx, c, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GetFundDistributionHistory retrieves every stored KAP portfolio distribution report of a fund, newest first. Items carry no FundStatus.
func (c *Client) GetFundDistributionHistory(ctx context.Context, symbol string, region Region) ([]FundDistribution, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/fund/distribution/history", c.baseUrl), nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("symbol", symbol)
	q.Add("region", string(region))
	req.URL.RawQuery = q.Encode()

	return sendRequest[[]FundDistribution](ctx, c, req)
}

// GetFundMajorHolders retrieves KAP disclosures in which a fund founder reports the combined stake its funds hold in a Borsa Istanbul company, newest first.
// Symbol (fund) and StockSymbol (stock) filter the disclosures; empty filters, nil Page and nil PageSize are not sent.
func (c *Client) GetFundMajorHolders(ctx context.Context, params GetFundMajorHoldersParams) ([]FundMajorHolderDisclosure, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/fund/major-holders", c.baseUrl), nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("region", string(params.Region))
	if params.Symbol != "" {
		q.Add("symbol", params.Symbol)
	}
	if params.StockSymbol != "" {
		q.Add("stockSymbol", params.StockSymbol)
	}
	if params.Page != nil {
		q.Add("page", strconv.Itoa(*params.Page))
	}
	if params.PageSize != nil {
		q.Add("pageSize", strconv.Itoa(*params.PageSize))
	}
	req.URL.RawQuery = q.Encode()

	return sendRequest[[]FundMajorHolderDisclosure](ctx, c, req)
}

// GetHistoricalFundPricesV2 retrieves the same prices as GetHistoricalFundPrices together with the fund's FundStatus, which is nil when the status cannot be retrieved.
func (c *Client) GetHistoricalFundPricesV2(ctx context.Context, symbol string, region Region, period HistoricalFundPricePeriod) (*FundPrices, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v2/fund/price", c.baseUrl), nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("symbol", symbol)
	q.Add("region", string(region))
	q.Add("period", string(period))
	req.URL.RawQuery = q.Encode()

	resp, err := sendRequest[FundPrices](ctx, c, req)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
