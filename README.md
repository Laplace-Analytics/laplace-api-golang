# Laplace Go SDK

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Go Report Card](https://goreportcard.com/badge/github.com/Laplace-Analytics/laplace-api-golang)](https://goreportcard.com/report/github.com/Laplace-Analytics/laplace-api-golang)

The official Go SDK for the Laplace stock data platform. Get easy access to stock data, collections, financials, funds, and AI-powered insights.

## Features

- 🚀 **Easy to use**: Simple, intuitive API with Go idioms
- 📊 **Comprehensive data**: Stocks, collections, financials, funds, and AI insights
- 🔧 **Well-typed**: Full Go type safety with comprehensive structs
- 🧪 **Well-tested**: Comprehensive test coverage with real API integration
- 🌍 **Multi-region**: Support for US and Turkish markets
- ⚡ **Fast**: Built on Go's high-performance HTTP client
- 📚 **Well-documented**: Complete GoDoc documentation for all public methods

## Installation

```bash
go get github.com/Laplace-Analytics/laplace-api-golang/v3
```

> **Upgrading from v2?** v3 changes `GetWebSocketUrl` to return a `WebSocketUrlResponse` (with `URL` and `ExpiresAt`) instead of a string. Change your import to `laplace "github.com/Laplace-Analytics/laplace-api-golang/v3"` and run the `go get` above.

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	laplace "github.com/Laplace-Analytics/laplace-api-golang/v3"
)

func main() {
	// Initialize the client
	client := laplace.NewClient(laplace.LaplaceConfiguration{
		APIKey:  "your-api-key-here",
	})

	// Create a context
	ctx := context.Background()

	// Get stock details
	stock, err := client.GetStockDetailBySymbol(ctx, "AAPL", laplace.AssetClassEquity, laplace.RegionUs, laplace.LocaleEn)
	if err != nil {
		log.Fatal("Error fetching stock:", err)
	}
	fmt.Printf("%s: %s\n", stock.Name, stock.Description)

	// Get all stocks in a region
	stocks, err := client.GetAllStocks(ctx, laplace.RegionUs, 1, 10)
	if err != nil {
		log.Fatal("Error fetching stocks:", err)
	}
	for _, stock := range stocks {
		fmt.Printf("%s: %s\n", stock.Symbol, stock.Name)
	}

	// Get collections
	collections, err := client.GetAllCollections(ctx, laplace.RegionTr, laplace.LocaleEn)
	if err != nil {
		log.Fatal("Error fetching collections:", err)
	}
	for _, collection := range collections {
		fmt.Printf("%s: %d stocks\n", collection.Title, collection.NumStocks)
	}

	// Get collection details
	collectionDetail, err := client.GetCollectionDetail(ctx, "620f455a0187ade00bb0d55f", laplace.RegionTr, laplace.LocaleEn)
	if err != nil {
		log.Fatal("Error fetching collection detail:", err)
	}
	fmt.Printf("Stocks in %s:\n", collectionDetail.Title)
	for _, stock := range collectionDetail.Stocks {
		fmt.Printf("  %s: %s\n", stock.Symbol, stock.Name)
	}
}
```

## API Reference

### Stocks Client

```go
// Get all stocks with pagination
stocks, err := client.GetAllStocks(ctx, laplace.RegionUs, 1, 10)

// Get stock detail by symbol
stock, err := client.GetStockDetailBySymbol(ctx, "AAPL", laplace.AssetClassEquity, laplace.RegionUs, laplace.LocaleEn)

// Get stock detail by ID
stock, err := client.GetStockDetailByID(ctx, "stock-id", laplace.LocaleEn)

// Get historical prices
prices, err := client.GetHistoricalPrices(ctx, []string{"AAPL", "GOOGL"}, laplace.RegionUs, []laplace.HistoricalPricePeriod{laplace.HistoricalPricePeriodOneDay, laplace.HistoricalPricePeriodOneWeek})

// Get historical prices with custom interval
prices, err := client.GetCustomHistoricalPrices(ctx, "AAPL", laplace.RegionUs, "2024-01-01", "2024-01-31", laplace.HistoricalPriceIntervalOneMinute, true)

// Get tick rules (Turkey only)
rules, err := client.GetTickRules(ctx, "THYAO", laplace.RegionTr)

// Get restrictions (Turkey only)
restrictions, err := client.GetStockRestrictions(ctx, "THYAO", laplace.RegionTr)
```

### Collections Client

```go
// Get all collections
collections, err := client.GetAllCollections(ctx, laplace.RegionTr, laplace.LocaleEn)

// Get collection detail
detail, err := client.GetCollectionDetail(ctx, "collection-id", laplace.RegionTr, laplace.LocaleEn)

// Get themes
themes, err := client.GetAllThemes(ctx, laplace.RegionTr, laplace.LocaleEn)

// Get theme detail
themeDetail, err := client.GetThemeDetail(ctx, "theme-id", laplace.RegionTr, laplace.LocaleEn)

// Get industries
industries, err := client.GetAllIndustries(ctx, laplace.RegionTr, laplace.LocaleEn)

// Get industry detail
industryDetail, err := client.GetIndustryDetail(ctx, "industry-id", laplace.RegionTr, laplace.LocaleEn)

// Get sectors
sectors, err := client.GetAllSectors(ctx, laplace.RegionTr, laplace.LocaleEn)

// Get sector detail
sectorDetail, err := client.GetSectorDetail(ctx, "sector-id", laplace.RegionTr, laplace.LocaleEn)
```

### Funds Client

```go
// Get all funds
funds, err := client.GetFunds(ctx, laplace.RegionTr, 1, 10)

// Get fund statistics
stats, err := client.GetFundStats(ctx, "fund-symbol", laplace.RegionTr)

// Get fund distribution
distribution, err := client.GetFundDistribution(ctx, "fund-symbol", laplace.RegionTr)

// Get historical fund prices
prices, err := client.GetHistoricalFundPrices(ctx, "fund-symbol", laplace.RegionTr, laplace.HistoricalFundPricePeriodOneYear)

liquidating, err := client.GetFundsByStatus(ctx, laplace.RegionTr, laplace.FundStatusInLiquidation, 1, 10)
report, err := client.GetFundDistributionByDate(ctx, "fund-symbol", laplace.RegionTr, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC))
reports, err := client.GetFundDistributionHistory(ctx, "fund-symbol", laplace.RegionTr)
holders, err := client.GetFundMajorHolders(ctx, laplace.GetFundMajorHoldersParams{Region: laplace.RegionTr, Symbol: "fund-symbol"})
pricesWithStatus, err := client.GetHistoricalFundPricesV2(ctx, "fund-symbol", laplace.RegionTr, laplace.HistoricalFundPricePeriodOneYear)
```

### Financial Data Client

```go
// Get financial ratios
ratios, err := client.GetHistoricalRatios(ctx, "AAPL", []laplace.HistoricalRatiosKey{laplace.HistoricalRatiosKeyPERatio}, laplace.RegionUs)
ratioDescriptions, err := client.GetHistoricalRatiosDescriptionsV3(ctx, laplace.LocaleTr, laplace.RegionTr)

// Get financial ratio comparisons
comparisons, err := client.GetFinancialRatioComparison(ctx, "AAPL", laplace.RegionUs, laplace.PeerTypeSector)

// Get financial statements
statements, err := client.GetHistoricalFinancialSheets(ctx, "AAPL", laplace.FinancialSheetDate{Year: 2024, Month: 1, Day: 1}, laplace.FinancialSheetDate{Year: 2024, Month: 12, Day: 31}, laplace.FinancialSheetIncomeStatement, laplace.FinancialSheetPeriodAnnual, laplace.CurrencyUSD, laplace.RegionUs)

// Get stock dividends
dividends, err := client.GetStockDividends(ctx, "AAPL", laplace.RegionUs)

// Get stock statistics
stats, err := client.GetStockStats(ctx, []string{"AAPL", "GOOGL"}, laplace.RegionUs)

// Get top movers
movers, err := client.GetTopMovers(ctx, laplace.TopMoversDirectionGainers, laplace.AssetClassEquity, laplace.AssetTypeStock, 1, 10, laplace.RegionUs)
```

### Live Price Client

Every event on the price feeds is a `LiveMessageV2` envelope. Check `Type` before reading `Data`:

- `laplace.MessageTypePrice` (`"pr"`): a price tick, `Data` is populated.
- `laplace.MessageTypeHeartbeat` (`"heartbeat"`): sent every 10 seconds, `Data` is empty.
- `laplace.MessageTypeStateChange` (`"state_change"`): a BIST market or stock changed state. Market-level events reach every subscriber regardless of the symbol filter. `Data` is empty; the state payload is not decoded yet.

The channel returned by `Receive()` is closed when you call `Close()`, when the context passed to the stream is cancelled, or when the server ends the stream.

```go
// Live prices for BIST stocks (BISTStockLiveData payload)
stream, err := client.CreateLivePriceStreamForBIST(ctx, []string{"THYAO", "GARAN"})
if err != nil {
	log.Fatal(err)
}
defer stream.Close()

for msg := range stream.Receive() {
	if msg.Error != nil {
		log.Println(msg.Error)
		continue
	}
	if msg.Data.Type != laplace.MessageTypePrice {
		continue
	}
	tick := msg.Data.Data
	fmt.Printf("%s %.2f (%.2f%%)\n", tick.Symbol, tick.ClosePrice, tick.DailyPercentChange)
}
```

```go
// Live prices for US stocks (same envelope, USStockLiveData payload)
stream, err := client.CreateLivePriceStreamForUS(ctx, []string{"AAPL", "GOOGL"})
if err != nil {
	log.Fatal(err)
}
defer stream.Close()

for msg := range stream.Receive() {
	if msg.Error != nil {
		log.Println(msg.Error)
		continue
	}
	if msg.Data.Type != laplace.MessageTypePrice {
		continue
	}
	tick := msg.Data.Data
	fmt.Printf("%s %.2f (%+.2f / %.2f%%)\n", tick.Symbol, tick.Price, tick.AmountChange, tick.PercentChange)
}
```

### Brokers Client

```go
// Get all brokers
brokers, err := client.GetBrokers(ctx, laplace.RegionTr, 1, 10)

// Get market stocks with broker statistics
marketStocks, err := client.GetMarketStocks(ctx, laplace.RegionTr, laplace.BrokerSortNetAmount, laplace.SortDirectionDesc, "2024-01-01", "2024-01-31", 1, 10)

// Get brokers by stock
brokersByStock, err := client.GetBrokersByStock(ctx, "THYAO", laplace.RegionTr, laplace.BrokerSortNetAmount, laplace.SortDirectionDesc, "2024-01-01", "2024-01-31", 1, 10)
```

### Search Client

```go
// Search across stocks, collections, sectors, and industries
results, err := client.Search(ctx, "technology", []laplace.SearchType{laplace.SearchTypeStock, laplace.SearchTypeCollection}, laplace.RegionUs, laplace.LocaleEn, 1, laplace.PageSize20)
```

### WebSocket Client

```go
// Get WebSocket URL for real-time data.
// The link stops working at resp.ExpiresAt; request a new one before then.
resp, err := client.GetWebSocketUrl(ctx, "user-id", []laplace.FeedType{laplace.FeedTypeLivePriceTR})
```

### Capital Increase Client

```go
// Get all capital increases
increases, err := client.GetAllCapitalIncreases(ctx, 1, 10, laplace.RegionTr)

// Get capital increases for a specific instrument
instrumentIncreases, err := client.GetCapitalIncreasesForInstrument(ctx, "THYAO", 1, 10, laplace.RegionTr)

// Get active rights for an instrument
rights, err := client.GetActiveRightsForInstrument(ctx, "THYAO", "2024-01-15")
```

### Custom Themes Client

```go
// Get all custom themes
themes, err := client.GetAllCustomThemes(ctx, laplace.LocaleEn)

// Get custom theme detail
themeDetail, err := client.GetCustomThemeDetail(ctx, "theme-id", laplace.LocaleEn, laplace.SortByPriceChange)

// Create a custom theme
id, err := client.CreateCustomTheme(ctx, laplace.CreateCustomThemeParams{
	Title:       laplace.LocaleString{"en": "My Tech Portfolio"},
	Description: laplace.LocaleString{"en": "Technology stocks portfolio"},
	Region:      []laplace.Region{laplace.RegionUs},
	Stocks:      []primitive.ObjectID{/* stock IDs */},
	Status:      laplace.CollectionStatusActive,
})

// Update a custom theme
err = client.UpdateCustomTheme(ctx, *id, laplace.UpdateCustomThemeParams{
	Title: laplace.LocaleString{"en": "Updated Tech Portfolio"},
	Stocks: []primitive.ObjectID{/* updated stock IDs */},
})

// Delete a custom theme
err = client.DeleteCustomTheme(ctx, *id)
```

### Key Insights Client

```go
// Get key insights for a stock
insights, err := client.GetKeyInsights(ctx, "AAPL", laplace.RegionUs)
```

### News Client

`GetNewsV2Page` takes every `/v2/news` filter (`GetNewsV2Params` embeds the v1 `GetNewsParams` and adds the v2-only ones) and returns a `NewsV2Page` with `NextCursor` for cursor paging. `GetNewsV2` and `GetNews` keep their existing signatures. Unset filters aren't sent; boolean filters are `*bool` so `false` can be sent explicitly.

```go
// News about one company: drop table-only mentions and market wraps,
// cap any publisher at 25% of the result and show each story once.
page, err := client.GetNewsV2Page(ctx, laplace.GetNewsV2Params{
	GetNewsParams: laplace.GetNewsParams{
		Region:  laplace.RegionTr,
		Locale:  laplace.LocaleTr,
		Symbols: "THYAO",
	},
	TickerRelevance:     []laplace.NewsTickerRelevance{laplace.NewsTickerRelevancePrimary, laplace.NewsTickerRelevanceMentioned},
	ExcludeListArticles: &yes, // yes := true
	CollapseClusters:    &yes,
	MaxPublisherShare:   &share, // share := 25
	EventTypes:          []laplace.NewsEventType{laplace.NewsEventTypeFinancialResults, laplace.NewsEventTypeDividend},
	OrderByFields: []laplace.NewsOrder{
		{Field: laplace.NewsOrderByQualityScoreV2, Direction: laplace.SortDirectionDesc},
		{Field: laplace.NewsOrderByPublishedAt, Direction: laplace.SortDirectionDesc},
	},
})
for _, n := range page.Items {
	fmt.Println(n.PrimaryTicker, n.Content.Title, n.EventType, n.ClusterSize)
}
```

```go
// Cursor paging: ForEachNewsV2 follows NextCursor until the last page and
// sends includeTotal=false. Leave Page unset; returning an error from the
// callback stops the loop and is returned.
size := 100
err := client.ForEachNewsV2(ctx, laplace.GetNewsV2Params{
	GetNewsParams: laplace.GetNewsParams{Region: laplace.RegionTr, Locale: laplace.LocaleTr, Symbols: "THYAO", Size: &size},
	PublishedFrom: "2026-11-01",
}, func(n laplace.NewsV2) error {
	handle(n)
	return nil
})
```

```go
// Incremental sync: upsert by ID, then store the largest UpdatedAt minus
// 5 minutes as the next UpdatedSince. Send QualityScoreMin=0 so articles
// whose score is later lowered still arrive as updates.
zero, size := 0, 100
var latest time.Time
err := client.ForEachNewsV2(ctx, laplace.GetNewsV2Params{
	GetNewsParams: laplace.GetNewsParams{Region: laplace.RegionTr, Locale: laplace.LocaleTr, QualityScoreMin: &zero, Size: &size},
	UpdatedSince:  lastSync.Format(time.RFC3339),
}, func(n laplace.NewsV2) error {
	if n.UpdatedAt.After(latest) {
		latest = n.UpdatedAt
	}
	return store.Upsert(n.ID, n)
})
if err == nil && !latest.IsZero() {
	lastSync = latest.Add(-5 * time.Minute)
}
```

`NewsV2Page.RecordCount` is an `int`, as on `PaginatedResponse`. With `IncludeTotal: &false` (and in `ForEachNewsV2`) the API sends no total: `RecordCount` is then 0 and `HasRecordCount` is false.

`MaxPublisherShare` limits each publisher's share page by page; with a share below 100, cursor paging works for any `OrderByFields`. Otherwise a cursor needs the default order or a single-field `OrderByFields`. `AsOf` can't be earlier than `2026-11-12T11:04:00Z`. Unknown `Symbols` or `ApiSource` values return a `400` naming them.

`NewsV2.Publisher` carries `ID` (stable publisher key), `Name`, `URL` (website, empty when unknown) and `LogoUrl`.

`NewsV2.PublishedAt` and `ContentUpdatedAt` are `*time.Time` and are nil when unknown. `Timestamp` and the `TimestampFrom` / `TimestampTo` filters are deprecated: use `PublishedAt` and `PublishedFrom` / `PublishedTo`.

Typed constants exist for ticker relevance (`NewsTickerRelevance*`), event types (`NewsEventType*`) and sort fields (`NewsOrderBy*`). Values the SDK doesn't list yet can be passed as `laplace.NewsEventType("…")`; the API rejects unknown values with a `400` whose message is in `LaplaceHTTPError.Message.Message`.

```go
// Lookups
eventTypes, err := client.GetNewsEventTypes(ctx, laplace.LocaleTr)
categories, err := client.GetNewsCategories(ctx, laplace.LocaleTr) // IDs for CategoryIds
lanes, err := client.GetNewsLanes(ctx, laplace.GetNewsLanesParams{Region: laplace.RegionTr, Locale: laplace.LocaleTr}) // lane.ID, lane.Name (localized)

// Live news with the same content filters
stream, err := client.CreateNewsStream(ctx, laplace.StreamNewsParams{
	Region:              laplace.RegionTr,
	Locale:              laplace.LocaleTr,
	Symbols:             []string{"THYAO", "GARAN"},
	ExcludeListArticles: &yes,
	EventTypes:          []laplace.NewsEventType{laplace.NewsEventTypeFinancialResults},
})
defer stream.Close()
for msg := range stream.Receive() {
	// msg.Data is []laplace.NewsV2
}
```

## Supported Regions

- **US**: United States stock market
- **TR**: Turkey stock market (Borsa Istanbul)

## Error Handling

```go
import (
	"fmt"
	laplace "github.com/Laplace-Analytics/laplace-api-golang/v3"
)

client := laplace.NewClient(laplace.LaplaceConfiguration{
	APIKey:  "your-api-key",
})

ctx := context.Background()

stock, err := client.GetStockDetailBySymbol(ctx, "INVALID", laplace.AssetClassEquity, laplace.RegionUs, laplace.LocaleEn)
if err != nil {
	if laplaceErr, ok := err.(*laplace.LaplaceHTTPError); ok {
		fmt.Printf("API Error: %s\n", laplaceErr.Message)
		fmt.Printf("Status Code: %d\n", laplaceErr.HTTPStatus)
	} else {
		fmt.Printf("Error: %v\n", err)
	}
	return
}
```

## Authentication

Get your API key from the Laplace platform and initialize the client:

```go
client := laplace.NewClient(laplace.LaplaceConfiguration{
	APIKey:  "your-api-key-here",
})
```

## Configuration

You can also load configuration from environment variables:

```go
config, err := laplace.LoadGlobal("")
if err != nil {
	log.Fatal("Error loading config:", err)
}

client := laplace.NewClient(*config)
```

Environment variables:

- `LAPLACE_API_KEY`: Your API key
- `LAPLACE_BASE_URL`: API base URL

## Development

### Setup

```bash
git clone https://github.com/Laplace-Analytics/laplace-api-golang.git
cd laplace-api-golang
go mod download
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run integration tests (requires API key)
LAPLACE_API_KEY=your-key go test -tags=integration ./...
```

## Requirements

- Go 1.22+
- Standard library only (no external dependencies)

## Documentation

Full API documentation is available at [laplace.finfree.co/en/docs](https://laplace.finfree.co/en/docs)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
