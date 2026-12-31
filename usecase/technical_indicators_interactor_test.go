package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/Code0716/stock-price-repository/domain_service"
	mock_repositories "github.com/Code0716/stock-price-repository/mock/repositories"
	"github.com/Code0716/stock-price-repository/models"
)

// indicatorTestPrices 2026-01-05(月)から1日ずつ、終値が 100, 101, ... となる日足を作る
func indicatorTestPrices(n int) []*models.StockBrandDailyPrice {
	prices := make([]*models.StockBrandDailyPrice, n)
	for i := range prices {
		c := decimal.NewFromInt(int64(100 + i))
		prices[i] = &models.StockBrandDailyPrice{
			Date: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			Open: c, Close: c, High: c.Add(decimal.NewFromInt(2)), Low: c.Sub(decimal.NewFromInt(2)), Volume: 1000,
		}
	}
	return prices
}

func Test_technicalIndicatorsInteractorImpl_GetTechnicalIndicators(t *testing.T) {
	order := models.SortOrderAsc
	filter := models.ListDailyPricesBySymbolFilter{TickerSymbol: "7203", DateOrder: &order}
	tests := []struct {
		name       string
		prices     []*models.StockBrandDailyPrice
		err        error
		wantDays   int
		wantPoints int
		wantFuture int
		wantErr    bool
	}{
		{name: "正常系", prices: indicatorTestPrices(80), wantDays: 80, wantPoints: 80, wantFuture: ichimokuDisplacement},
		{name: "正常系: 日数不足は指標なし", prices: indicatorTestPrices(minTechnicalIndicatorDays - 1), wantDays: minTechnicalIndicatorDays - 1},
		{name: "異常系: 取得エラー", err: errors.New("db error"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mock_repositories.NewMockAdjustedDailyPriceRepository(ctrl)
			repo.EXPECT().ListDailyPricesBySymbol(gomock.Any(), gomock.Eq(filter)).Return(tt.prices, tt.err)

			got, err := NewTechnicalIndicatorsInteractor(repo).GetTechnicalIndicators(context.Background(), "7203", nil, nil)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantDays, got.TradingDays)
			assert.Len(t, got.Points, tt.wantPoints)
			assert.Len(t, got.FuturePoints, tt.wantFuture)
			assert.Equal(t, "2026-01-05", got.From)
		})
	}
}

func Test_buildTechnicalIndicatorPoints(t *testing.T) {
	prices := indicatorTestPrices(1)
	one := decimal.NewFromInt(1)
	points := buildTechnicalIndicatorPoints(prices,
		[]decimal.Decimal{one},
		[]domain_service.StochasticsResult{{K: one, D: one}},
		[]domain_service.ADXResult{{PlusDI: one, MinusDI: one, ADX: one}},
		[]decimal.Decimal{decimal.Zero},
		[]decimal.Decimal{one},
		nil)
	zero := decimal.Zero
	close := prices[0].Close
	assert.Equal(t, []models.TechnicalIndicatorPoint{{
		Date: "2026-01-05", Close: &close, ATR: &one, StochK: &one, StochD: &one,
		PlusDI: &one, MinusDI: &one, ADX: &one, OBV: &zero, VWAP: &one,
	}}, points)
}

func Test_applyIchimokuShift(t *testing.T) {
	n := ichimokuDisplacement + 1
	prices := indicatorTestPrices(n)
	ich := make([]domain_service.IchimokuResult, n)
	ich[0].SenkouA, ich[0].SenkouB = decimal.NewFromInt(3), decimal.NewFromInt(4)
	ich[n-1].Tenkan, ich[n-1].Kijun = decimal.NewFromInt(1), decimal.NewFromInt(2)

	var last models.TechnicalIndicatorPoint
	applyIchimokuShift(&last, prices, ich, n-1, n)
	assert.Equal(t, "1", last.Tenkan.String())
	assert.Equal(t, "2", last.Kijun.String())
	assert.Equal(t, "3", last.SenkouA.String())
	assert.Equal(t, "4", last.SenkouB.String())
	assert.Nil(t, last.Chikou)

	var first models.TechnicalIndicatorPoint
	applyIchimokuShift(&first, prices, ich, 0, n)
	assert.True(t, first.Chikou.Equal(prices[n-1].Close))
}

func Test_buildFuturePoints(t *testing.T) {
	prices := indicatorTestPrices(ichimokuDisplacement)
	ich := make([]domain_service.IchimokuResult, len(prices))
	ich[0].SenkouA, ich[0].SenkouB = decimal.NewFromInt(3), decimal.NewFromInt(4)

	got := buildFuturePoints(prices, ich)
	assert.Len(t, got, ichimokuDisplacement)
	assert.Equal(t, "3", got[0].SenkouA.String())
	assert.Equal(t, "4", got[0].SenkouB.String())
	assert.Empty(t, buildFuturePoints(prices, nil))
	assert.Empty(t, buildFuturePoints(nil, ich))
}

func Test_nextBusinessDays(t *testing.T) {
	friday := time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, []time.Time{friday.AddDate(0, 0, 3), friday.AddDate(0, 0, 4)}, nextBusinessDays(friday, 2))
}

func Test_buildSupportResistanceLevels(t *testing.T) {
	prices := indicatorTestPrices(2) // 直近終値は 101
	got := buildSupportResistanceLevels([]domain_service.SwingLevel{
		{Price: decimal.NewFromInt(90), Touches: 2, LastIdx: 0},
		{Price: decimal.NewFromInt(110), Touches: 3, LastIdx: -1},
	}, prices)
	low, high := decimal.NewFromInt(90), decimal.NewFromInt(110)
	assert.Equal(t, []models.SupportResistanceLevel{
		{Price: &low, Kind: "support", Touches: 2, LastDate: "2026-01-05"},
		{Price: &high, Kind: "resistance", Touches: 3},
	}, got)
	assert.Empty(t, buildSupportResistanceLevels(nil, prices))
}
