package laplace

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type FundsTestSuite struct {
	*ClientTestSuite
}

func TestFunds(t *testing.T) {
	suite.Run(t, &FundsTestSuite{
		NewClientTestSuite(),
	})
}

func getAllFundTypes() []FundType {
	return []FundType{
		FundTypeStockUmbrella,
		FundTypeVariableUmbrella,
		FundTypeParticipationUmbrella,
		FundTypeFlexibleUmbrella,
		FundTypeFundBasketUmbrella,
		FundTypeMoneyMarketUmbrella,
		FundTypePreciousMetalsUmbrella,
		FundTypeDebtInstrumentsUmbrella,
		FundTypeMixedUmbrella,
		FundTypeUnknown,
	}
}

func (s *FundsTestSuite) getTestFundSymbol() string {
	client := newTestClient(s.Config)
	ctx := context.Background()
	resp, err := client.GetFunds(ctx, RegionTr, 0, 10)
	s.Require().NoError(err)
	s.Require().Greater(len(resp), 0)
	return resp[0].Symbol
}

func (s *FundsTestSuite) TestGetFunds() {
	client := newTestClient(s.Config)

	ctx := context.Background()

	resp, err := client.GetFunds(ctx, RegionTr, 0, 10)
	s.Require().NoError(err)
	s.Require().NotNil(resp)
	s.Require().Greater(len(resp), 0)

	fund := resp[0]
	s.Require().NotEmpty(fund.Symbol)
	s.Require().NotEmpty(fund.Name)
	s.Require().NotEmpty(fund.OwnerSymbol)
	s.Require().Equal(AssetTypeFund, fund.AssetType)
	s.Require().GreaterOrEqual(fund.ManagementFee, 0.0)
	s.Require().GreaterOrEqual(fund.RiskLevel, 0)
	s.Require().Contains(getAllFundTypes(), fund.FundType)
}

func (s *FundsTestSuite) TestGetFundStats() {
	client := newTestClient(s.Config)
	ctx := context.Background()
	symbol := s.getTestFundSymbol()

	resp, err := client.GetFundStats(ctx, symbol, RegionTr)
	s.Require().NoError(err)
	s.Require().NotNil(resp)
}

func (s *FundsTestSuite) TestGetFundDistribution() {
	client := newTestClient(s.Config)
	ctx := context.Background()
	symbol := s.getTestFundSymbol()

	resp, err := client.GetFundDistribution(ctx, symbol, RegionTr)
	s.Require().NoError(err)
	s.Require().NotNil(resp)
	s.Require().Greater(len(resp.Categories), 0)

	for _, category := range resp.Categories {
		s.Require().NotEmpty(category.Category)
		s.Require().Greater(category.Percentage, 0.0)
	}
}

func (s *FundsTestSuite) TestGetHistoricalFundPrices() {
	client := newTestClient(s.Config)
	ctx := context.Background()
	symbol := s.getTestFundSymbol()

	resp, err := client.GetHistoricalFundPrices(ctx, symbol, RegionTr, HistoricalFundPricePeriodOneMonth)
	s.Require().NoError(err)
	s.Require().NotNil(resp)
	s.Require().Greater(len(resp), 0)

	price := resp[0]
	s.Require().NotZero(price.Date)
	s.Require().Greater(price.Price, 0.0)
	s.Require().Greater(price.Aum, 0.0)
	s.Require().Greater(price.ShareCount, 0.0)
	s.Require().Greater(price.InvestorCount, 0)
}

func TestFundRequestsBuildPathAndQuery(t *testing.T) {
	page, pageSize := 0, 25
	cases := []struct {
		name      string
		call      func(c *Client) error
		wantPath  string
		wantQuery url.Values
	}{
		{
			name: "funds without status omit status",
			call: func(c *Client) error {
				_, err := c.GetFunds(context.Background(), RegionTr, 1, 10)
				return err
			},
			wantPath:  "/api/v1/fund",
			wantQuery: url.Values{"region": {"tr"}, "page": {"1"}, "pageSize": {"10"}},
		},
		{
			name: "funds by status send status",
			call: func(c *Client) error {
				_, err := c.GetFundsByStatus(context.Background(), RegionTr, FundStatusInLiquidation, 1, 10)
				return err
			},
			wantPath:  "/api/v1/fund",
			wantQuery: url.Values{"region": {"tr"}, "page": {"1"}, "pageSize": {"10"}, "status": {"IN_LIQUIDATION"}},
		},
		{
			name: "latest distribution omits date",
			call: func(c *Client) error {
				_, err := c.GetFundDistribution(context.Background(), "ABC", RegionTr)
				return err
			},
			wantPath:  "/api/v1/fund/distribution",
			wantQuery: url.Values{"symbol": {"ABC"}, "region": {"tr"}},
		},
		{
			name: "distribution by date sends date only",
			call: func(c *Client) error {
				_, err := c.GetFundDistributionByDate(context.Background(), "ABC", RegionTr, time.Date(2026, 3, 7, 15, 4, 5, 0, time.UTC))
				return err
			},
			wantPath:  "/api/v1/fund/distribution",
			wantQuery: url.Values{"symbol": {"ABC"}, "region": {"tr"}, "date": {"2026-03-07"}},
		},
		{
			name: "distribution history",
			call: func(c *Client) error {
				_, err := c.GetFundDistributionHistory(context.Background(), "ABC", RegionTr)
				return err
			},
			wantPath:  "/api/v1/fund/distribution/history",
			wantQuery: url.Values{"symbol": {"ABC"}, "region": {"tr"}},
		},
		{
			name: "major holders with only region omit filters",
			call: func(c *Client) error {
				_, err := c.GetFundMajorHolders(context.Background(), GetFundMajorHoldersParams{Region: RegionTr})
				return err
			},
			wantPath:  "/api/v1/fund/major-holders",
			wantQuery: url.Values{"region": {"tr"}},
		},
		{
			name: "major holders with all filters send them including zero page",
			call: func(c *Client) error {
				_, err := c.GetFundMajorHolders(context.Background(), GetFundMajorHoldersParams{Region: RegionTr, Symbol: "HEB", StockSymbol: "TUPRS", Page: &page, PageSize: &pageSize})
				return err
			},
			wantPath:  "/api/v1/fund/major-holders",
			wantQuery: url.Values{"region": {"tr"}, "symbol": {"HEB"}, "stockSymbol": {"TUPRS"}, "page": {"0"}, "pageSize": {"25"}},
		},
		{
			name: "v2 prices",
			call: func(c *Client) error {
				_, err := c.GetHistoricalFundPricesV2(context.Background(), "ABC", RegionTr, HistoricalFundPricePeriodOneYear)
				return err
			},
			wantPath:  "/api/v2/fund/price",
			wantQuery: url.Values{"symbol": {"ABC"}, "region": {"tr"}, "period": {"1Y"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newMockClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.wantPath {
					t.Errorf("path = %s, want %s", r.URL.Path, tc.wantPath)
				}
				if got := r.URL.Query(); !reflect.DeepEqual(got, tc.wantQuery) {
					t.Errorf("query = %v, want %v", got, tc.wantQuery)
				}
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/api/v1/fund/distribution" || r.URL.Path == "/api/v2/fund/price" {
					_, _ = w.Write([]byte("{}"))
					return
				}
				_, _ = w.Write([]byte("[]"))
			})
			if err := tc.call(c); err != nil {
				t.Fatalf("call: %v", err)
			}
		})
	}
}

func jsonHandler(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}
}

func TestGetFundsByStatusDecodesFlatStatus(t *testing.T) {
	c := newMockClient(t, jsonHandler(`[{"assetType":"fund","name":"X","symbol":"ABC","active":false,"status":"IN_LIQUIDATION","statusEffectiveDate":"2026-09-17T00:00:00Z","statusSource":"SPK 2026/60","managementFee":2.8,"riskLevel":4,"fundType":"STOCK_UMBRELLA_FUND","ownerSymbol":"VVP"},{"assetType":"fund","name":"Y","symbol":"DEF","active":true}]`))
	funds, err := c.GetFundsByStatus(context.Background(), RegionTr, FundStatusInLiquidation, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	f := funds[0]
	if f.Active || f.Status == nil || *f.Status != FundStatusInLiquidation || f.StatusSource == nil || *f.StatusSource != "SPK 2026/60" {
		t.Errorf("status fields = %+v", f)
	}
	if f.StatusEffectiveDate == nil || !f.StatusEffectiveDate.Equal(time.Date(2026, 9, 17, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("StatusEffectiveDate = %v", f.StatusEffectiveDate)
	}
	if g := funds[1]; g.Status != nil || g.StatusEffectiveDate != nil || g.StatusSource != nil {
		t.Errorf("absent status fields not nil: %+v", g)
	}
}

func TestGetFundDistributionByDateDecodesReport(t *testing.T) {
	c := newMockClient(t, jsonHandler(`{"date":"2026-11-28T00:00:00Z","publishedDate":"2026-11-30T13:03:57Z","categoryAsOfDate":"2026-11-28T00:00:00Z","holdingsPublishedDate":"2026-11-30T13:03:57Z","periodEndDate":"2026-10-31T00:00:00Z","categories":[{"category":"EQUITY","percentage":80,"assets":[{"type":"BIST_STOCK","symbol":"TUPRS","wholePercentage":10,"categoryPercentage":12.5,"quantity":1500,"marketValue":250000.5},{"type":"BIST_STOCK","symbol":"THYAO","wholePercentage":5,"categoryPercentage":6.25,"quantity":null,"marketValue":null}]}],"otherHoldings":[{"type":"REVERSE_REPO","code":"TRTR","name":"Ters Repo","wholePercentage":12.5,"quantity":1000000,"marketValue":1005000},{"type":"OTHER","code":"F_ISCTR0526","name":"ISCTR Vadeli İşlem Sözleşmesi","wholePercentage":null,"quantity":-50,"marketValue":null}],"fundStatus":{"active":false,"status":"SUSPENDED","statusEffectiveDate":"2026-11-01T00:00:00Z","statusSource":"SPK 2026/61"}}`))
	d, err := c.GetFundDistributionByDate(context.Background(), "ABC", RegionTr, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	published := time.Date(2026, 11, 30, 13, 3, 57, 0, time.UTC)
	asOf := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	if !d.Date.Equal(asOf) || !d.CategoryAsOfDate.Equal(asOf) {
		t.Errorf("Date = %v, CategoryAsOfDate = %v", d.Date, d.CategoryAsOfDate)
	}
	if d.PublishedDate == nil || !d.PublishedDate.Equal(published) || d.HoldingsPublishedDate == nil || !d.HoldingsPublishedDate.Equal(published) {
		t.Errorf("PublishedDate = %v, HoldingsPublishedDate = %v", d.PublishedDate, d.HoldingsPublishedDate)
	}
	if d.PeriodEndDate == nil || !d.PeriodEndDate.Equal(time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("PeriodEndDate = %v", d.PeriodEndDate)
	}
	assets := d.Categories[0].Assets
	if assets[0].Quantity == nil || *assets[0].Quantity != 1500 || assets[0].MarketValue == nil || *assets[0].MarketValue != 250000.5 {
		t.Errorf("asset[0] = %+v", assets[0])
	}
	if assets[1].Quantity != nil || assets[1].MarketValue != nil {
		t.Errorf("asset[1] nulls not nil: %+v", assets[1])
	}
	other := d.OtherHoldings
	if len(other) != 2 || other[0].Type != FundContentTypeReverseRepo || other[0].Code != "TRTR" || other[0].Name != "Ters Repo" || *other[0].WholePercentage != 12.5 || *other[0].Quantity != 1000000 || *other[0].MarketValue != 1005000 {
		t.Errorf("otherHoldings[0] = %+v", other)
	}
	if other[1].Type != FundContentTypeOther || other[1].WholePercentage != nil || other[1].MarketValue != nil || other[1].Quantity == nil || *other[1].Quantity != -50 {
		t.Errorf("otherHoldings[1] = %+v", other[1])
	}
	if s := d.FundStatus; s == nil || s.Active || s.Status == nil || *s.Status != FundStatusSuspended || s.StatusSource == nil || *s.StatusSource != "SPK 2026/61" || s.StatusEffectiveDate == nil {
		t.Errorf("FundStatus = %+v", d.FundStatus)
	}
}

func TestGetFundDistributionHistoryDecodesReportsWithoutStatus(t *testing.T) {
	c := newMockClient(t, jsonHandler(`[{"date":"2026-11-28T00:00:00Z","categoryAsOfDate":"2026-11-28T00:00:00Z","categories":[]}]`))
	ds, err := c.GetFundDistributionHistory(context.Background(), "ABC", RegionTr)
	if err != nil {
		t.Fatal(err)
	}
	if len(ds) != 1 || ds[0].FundStatus != nil || ds[0].PublishedDate != nil || ds[0].PeriodEndDate != nil || ds[0].OtherHoldings != nil {
		t.Errorf("history = %+v", ds)
	}
}

func TestGetFundMajorHoldersDecodesDisclosures(t *testing.T) {
	c := newMockClient(t, jsonHandler(`[{"fundSymbols":["HEB","HES"],"holderName":"AXA HAYAT VE EMEKLİLİK A.Ş.","holderType":"PENSION_COMPANY","publishedDate":"2026-11-30T10:22:00Z","disclosureIndex":1703610,"kapUrl":"https://www.kap.org.tr/tr/Bildirim/1703610","subject":"Fon Kurucusu Tarafından Yapılan Pay Alım Satım Bildirimi","positions":[{"symbol":"VBTYZ","issuerName":"VBT YAZILIM A.Ş.","ownershipRatio":2.99,"previousOwnershipRatio":3.01,"ownershipBasis":"FREE_FLOAT","transactionDate":"2026-11-27T00:00:00Z"},{"symbol":"TUPRS","issuerName":"TÜPRAŞ-TÜRKİYE PETROL RAFİNERİLERİ A.Ş.","ownershipRatio":5.02,"previousOwnershipRatio":null,"ownershipBasis":"CAPITAL","transactionDate":null}]}]`))
	hs, err := c.GetFundMajorHolders(context.Background(), GetFundMajorHoldersParams{Region: RegionTr})
	if err != nil {
		t.Fatal(err)
	}
	h := hs[0]
	if !reflect.DeepEqual(h.FundSymbols, []string{"HEB", "HES"}) || h.HolderType != FundHolderTypePensionCompany || h.DisclosureIndex != 1703610 || h.KapUrl != "https://www.kap.org.tr/tr/Bildirim/1703610" || !h.PublishedDate.Equal(time.Date(2026, 11, 30, 10, 22, 0, 0, time.UTC)) {
		t.Errorf("disclosure = %+v", h)
	}
	p0, p1 := h.Positions[0], h.Positions[1]
	if *p0.OwnershipRatio != 2.99 || *p0.PreviousOwnershipRatio != 3.01 || p0.OwnershipBasis != FundOwnershipBasisFreeFloat || p0.TransactionDate == nil || !p0.TransactionDate.Equal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("position[0] = %+v", p0)
	}
	if p1.PreviousOwnershipRatio != nil || p1.TransactionDate != nil || p1.OwnershipBasis != FundOwnershipBasisCapital || *p1.OwnershipRatio != 5.02 {
		t.Errorf("position[1] = %+v", p1)
	}
}

func TestGetHistoricalFundPricesV2DecodesStatusAndPrices(t *testing.T) {
	c := newMockClient(t, jsonHandler(`{"fundStatus":{"active":true,"status":"ACTIVE"},"prices":[{"aum":1000.5,"date":"2026-11-30T00:00:00Z","price":1.25,"shareCount":800,"investorCount":42}]}`))
	p, err := c.GetHistoricalFundPricesV2(context.Background(), "ABC", RegionTr, HistoricalFundPricePeriodOneYear)
	if err != nil {
		t.Fatal(err)
	}
	if s := p.FundStatus; s == nil || !s.Active || *s.Status != FundStatusActive || s.StatusEffectiveDate != nil || s.StatusSource != nil {
		t.Errorf("FundStatus = %+v", p.FundStatus)
	}
	want := FundHistoricalPrice{Aum: 1000.5, Date: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), Price: 1.25, ShareCount: 800, InvestorCount: 42}
	if len(p.Prices) != 1 || !p.Prices[0].Date.Equal(want.Date) || p.Prices[0].Aum != want.Aum || p.Prices[0].InvestorCount != want.InvestorCount {
		t.Errorf("Prices = %+v", p.Prices)
	}
}

func TestGetFundStatsDecodesMissingFundStatusAsNil(t *testing.T) {
	c := newMockClient(t, jsonHandler(`{"yearBeta":1.1}`))
	s, err := c.GetFundStats(context.Background(), "ABC", RegionTr)
	if err != nil {
		t.Fatal(err)
	}
	if s.FundStatus != nil {
		t.Errorf("FundStatus = %+v, want nil", s.FundStatus)
	}
}
