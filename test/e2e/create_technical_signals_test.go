package e2e

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/Code0716/stock-price-repository/infrastructure/cli/commands"
	"github.com/Code0716/stock-price-repository/infrastructure/database"
	genModel "github.com/Code0716/stock-price-repository/infrastructure/database/gen_model"
	mock_gateway "github.com/Code0716/stock-price-repository/mock/gateway"
	"github.com/Code0716/stock-price-repository/models"
	"github.com/Code0716/stock-price-repository/test/helper"
	"github.com/Code0716/stock-price-repository/usecase"
)

// TestE2E_CreateTechnicalSignals 2回実行しても重複せず、過去の基準日の行が残ることを確認する。
func TestE2E_CreateTechnicalSignals(t *testing.T) {
	db, cleanup := helper.SetupTestDB(t)
	defer cleanup()
	ctx := context.Background()
	helper.TruncateAllTables(t, db)

	now := time.Now()
	// 当日扱いは実行時刻で変わるため、日足とカレンダーは前日までにする。
	latest := time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, time.Local)
	calendarRepo := database.NewMarketCalendarRepositoryImpl(db)
	require.NoError(t, calendarRepo.UpsertDays(ctx, []*models.MarketCalendarDay{
		{Date: latest.AddDate(0, 0, -1), HolDiv: models.MarketHolDivOpen},
		{Date: latest, HolDiv: models.MarketHolDivOpen},
	}))

	require.NoError(t, database.NewStockBrandRepositoryImpl(db).UpsertStockBrands(ctx, []*models.StockBrand{
		{ID: "prime-1", TickerSymbol: "1001", Name: "Prime", MarketCode: "111", MarketName: "Prime", CreatedAt: now, UpdatedAt: now},
		{ID: "other-1", TickerSymbol: "9999", Name: "Other", MarketCode: "109", MarketName: "Other", CreatedAt: now, UpdatedAt: now},
	}))
	var prices []*genModel.StockBrandsDailyPriceForAnalyze
	for _, symbol := range []string{"1001", "9999"} {
		for i := range 30 {
			c := 100.0
			if i == 29 {
				c = 110
			}
			prices = append(prices, &genModel.StockBrandsDailyPriceForAnalyze{
				ID: fmt.Sprintf("%s-%d", symbol, i), TickerSymbol: symbol, Date: latest.AddDate(0, 0, i-29),
				OpenPrice: c, HighPrice: c, LowPrice: c, ClosePrice: c, AdjClosePrice: c, Volume: 100,
				CreatedAt: now, UpdatedAt: now,
			})
		}
	}
	require.NoError(t, db.Create(&prices).Error)

	past := latest.AddDate(0, 0, -7)
	signalRepo := database.NewTechnicalSignalRepositoryImpl(db)
	require.NoError(t, signalRepo.ReplaceByDate(ctx, past, []*models.TechnicalSignal{{
		AsOfDate: past, StockBrandID: "prime-1", TickerSymbol: "1001",
		SignalType: models.SignalTypeMACD, Side: models.SignalSideBuy,
		ClosePrice: decimal.NewFromInt(1), PrevClosePrice: decimal.NewFromInt(1), AvgTradingValue20d: decimal.NewFromInt(1),
	}}))

	ctrl := gomock.NewController(t)
	slack := mock_gateway.NewMockSlackAPIClient(ctrl)
	slack.EXPECT().SendBlockMessage(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	runner := helper.NewTestRunner(helper.TestRunnerOptions{
		CreateTechnicalSignalsV1Command: commands.NewCreateTechnicalSignalsV1Command(
			usecase.NewCreateTechnicalSignalsInteractor(
				database.NewTransaction(db),
				database.NewAdjustedDailyPriceRepositoryImpl(db),
				database.NewStockBrandRepositoryImpl(db),
				signalRepo,
				calendarRepo,
			)),
		SlackAPIClient: slack,
	})

	for range 2 {
		require.NoError(t, runner.Run(ctx, []string{"main", "create_technical_signals_v1"}))

		got, err := signalRepo.ListByDate(ctx, latest)
		require.NoError(t, err)
		types := []string{}
		for _, s := range got {
			assert.Equal(t, "1001", s.TickerSymbol, "主要市場以外は判定しない")
			assert.Equal(t, "110", s.ClosePrice.String())
			assert.Equal(t, "100", s.PrevClosePrice.String())
			types = append(types, s.SignalType)
		}
		assert.ElementsMatch(t, []string{models.SignalTypeSMA5x25, models.SignalTypeBollinger}, types)

		old, err := signalRepo.ListByDate(ctx, past)
		require.NoError(t, err)
		assert.Len(t, old, 1, "過去の基準日の行は残る")
	}
}
