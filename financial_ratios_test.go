package laplace

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"
)

type FinancialRatiosTestSuite struct {
	*ClientTestSuite
}

func TestFinancialRatios(t *testing.T) {
	suite.Run(t, &FinancialRatiosTestSuite{
		NewClientTestSuite(),
	})
}

func (s *FinancialRatiosTestSuite) TestGetFinancialRatioComparison() {
	client := newTestClient(s.Config)

	ctx := context.Background()

	resp, err := client.GetFinancialRatioComparison(ctx, "TUPRS", RegionTr, PeerTypeSector)
	s.Require().NoError(err)
	s.Require().NotNil(resp)
	s.Require().Greater(len(resp), 0)

	comparison := resp[0]
	s.Require().NotEmpty(comparison.MetricName)
	s.Require().NotZero(comparison.NormalizedValue)
	s.Require().NotEmpty(comparison.Data)

	data := comparison.Data[0]
	s.Require().NotEmpty(data.Slug)
	s.Require().NotZero(data.Value)
	s.Require().NotZero(data.Average)
}

func (s *FinancialRatiosTestSuite) TestGetHistoricalRatios() {
	client := newTestClient(s.Config)

	ctx := context.Background()

	resp, err := client.GetHistoricalRatios(ctx, "TUPRS", []HistoricalRatiosKey{HistoricalRatiosKeyPERatio}, RegionTr)
	s.Require().NoError(err)
	s.Require().NotNil(resp)
	s.Require().Greater(len(resp), 0)

	ratio := resp[0]
	s.Require().NotEmpty(ratio.Items)
	s.Require().NotEmpty(ratio.Slug)
	s.Require().NotEmpty(ratio.Name)
	s.Require().NotEmpty(ratio.Format)
	s.Require().NotEmpty(ratio.Currency)
	s.Require().NotZero(ratio.FinalValue)
	s.Require().NotZero(ratio.YearGrowth)
	s.Require().NotZero(ratio.FinalSectorValue)

	item := ratio.Items[0]
	s.Require().NotEmpty(item.Period)
	s.Require().NotZero(item.Value)
	s.Require().NotZero(item.SectorMean)
}

func (s *FinancialRatiosTestSuite) TestGetHistoricalRatiosDescriptions() {
	client := newTestClient(s.Config)

	ctx := context.Background()

	resp, err := client.GetHistoricalRatiosDescriptions(ctx, LocaleTr, RegionTr)
	s.Require().NoError(err)
	s.Require().NotNil(resp)
	s.Require().Greater(len(resp), 0)

	desc := resp[0]
	s.Require().Greater(desc.ID, 0)
	s.Require().NotEmpty(desc.Slug)
	s.Require().NotEmpty(desc.Name)
	s.Require().NotEmpty(desc.Currency)
	s.Require().NotEmpty(desc.Format)
	s.Require().NotEmpty(desc.Description)
	s.Require().Equal(string(LocaleTr), desc.Locale)
	s.Require().NotEmpty(desc.CreatedAt)
	s.Require().NotEmpty(desc.UpdatedAt)
	s.Require().IsType(false, desc.IsRealtime)
}

func (s *FinancialRatiosTestSuite) TestGetHistoricalFinancialSheets() {
	client := newTestClient(s.Config)

	ctx := context.Background()

	resp, err := client.GetHistoricalFinancialSheets(ctx, "TUPRS", FinancialSheetDate{
		Year:  2022,
		Month: 1,
		Day:   1,
	}, FinancialSheetDate{
		Year:  2024,
		Month: 1,
		Day:   1,
	}, FinancialSheetBalanceSheet, FinancialSheetPeriodCumulative, CurrencyTRY, RegionTr)
	s.Require().NoError(err)
	s.Require().Greater(len(resp.Sheets), 0)

	sheet := resp.Sheets[0]
	s.Require().NotEmpty(sheet.Period)
	s.Require().Greater(len(sheet.Items), 0)

	item := sheet.Items[0]
	s.Require().NotEmpty(item.Description)
	s.Require().NotZero(item.SheetLineItemId)
	s.Require().GreaterOrEqual(item.Indent, 0)
}

func TestGetHistoricalRatiosDecodesHasSector(t *testing.T) {
	c := newMockClient(t, jsonHandler(`[{"slug":"pe-ratio","finalValue":10,"finalSectorValue":10,"hasSector":false,"items":[]},{"slug":"pe-ratio","finalValue":10,"finalSectorValue":11,"items":[]}]`))
	ratios, err := c.GetHistoricalRatios(context.Background(), "TUPRS", []HistoricalRatiosKey{HistoricalRatiosKeyPERatio}, RegionTr)
	if err != nil {
		t.Fatal(err)
	}
	if ratios[0].HasSector == nil || *ratios[0].HasSector {
		t.Errorf("HasSector = %v, want false", ratios[0].HasSector)
	}
	if ratios[1].HasSector != nil {
		t.Errorf("HasSector = %v, want nil", *ratios[1].HasSector)
	}
}

func TestGetHistoricalRatiosDecodesReportingFrequencyAndNote(t *testing.T) {
	c := newMockClient(t, jsonHandler(`[{"slug":"pe-ratio","reportingFrequency":"quarterly","reportingNote":"Reported twice a year","items":[]},{"slug":"pe-ratio","items":[]}]`))
	ratios, err := c.GetHistoricalRatios(context.Background(), "THYAO", []HistoricalRatiosKey{HistoricalRatiosKeyPERatio}, RegionTr)
	if err != nil {
		t.Fatal(err)
	}
	if ratios[0].ReportingFrequency != "quarterly" || ratios[0].ReportingNote != "Reported twice a year" {
		t.Errorf("ReportingFrequency, ReportingNote = %q, %q", ratios[0].ReportingFrequency, ratios[0].ReportingNote)
	}
	if ratios[1].ReportingFrequency != "" || ratios[1].ReportingNote != "" {
		t.Errorf("ReportingFrequency, ReportingNote = %q, %q, want empty", ratios[1].ReportingFrequency, ratios[1].ReportingNote)
	}
}

func TestGetHistoricalFinancialSheetsDecodesIsConsolidated(t *testing.T) {
	c := newMockClient(t, jsonHandler(`{"sheets":[{"period":"2024/12","isConsolidated":true,"items":[]},{"period":"2024/09","isConsolidated":false,"items":[]},{"period":"2024/06","items":[]}]}`))
	resp, err := c.GetHistoricalFinancialSheets(context.Background(), "THYAO", FinancialSheetDate{Year: 2024, Month: 1, Day: 1}, FinancialSheetDate{Year: 2024, Month: 12, Day: 31}, FinancialSheetBalanceSheet, FinancialSheetPeriodCumulative, CurrencyTRY, RegionTr)
	if err != nil {
		t.Fatal(err)
	}
	sheets := resp.Sheets
	if sheets[0].IsConsolidated == nil || !*sheets[0].IsConsolidated {
		t.Errorf("IsConsolidated = %v, want true", sheets[0].IsConsolidated)
	}
	if sheets[1].IsConsolidated == nil || *sheets[1].IsConsolidated {
		t.Errorf("IsConsolidated = %v, want false", sheets[1].IsConsolidated)
	}
	if sheets[2].IsConsolidated != nil {
		t.Errorf("IsConsolidated = %v, want nil", *sheets[2].IsConsolidated)
	}
}

func TestGetHistoricalRatiosDescriptionsV3RequestsV3AndDecodesSlugs(t *testing.T) {
	c := newMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/stock/historical-ratios/descriptions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query(); got.Get("locale") != "tr" || got.Get("region") != "tr" {
			t.Errorf("query = %v", got)
		}
		jsonHandler(`[{"id":112,"format":"percentage","currency":"TRY","slug_tr":"brut_kar_marji","slug_en":"gross-margin","createdAt":"2024-01-01T00:00:00Z","updatedAt":"2024-01-01T00:00:00Z","name":"Brüt Kâr Marjı","description":"d","locale":"tr","isRealtime":false}]`)(w, r)
	})
	descriptions, err := c.GetHistoricalRatiosDescriptionsV3(context.Background(), LocaleTr, RegionTr)
	if err != nil {
		t.Fatal(err)
	}
	if len(descriptions) != 1 || descriptions[0].SlugTR != "brut_kar_marji" || descriptions[0].SlugEN != "gross-margin" {
		t.Errorf("descriptions = %+v", descriptions)
	}
}
