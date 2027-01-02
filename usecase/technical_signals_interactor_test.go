package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	mock_repositories "github.com/Code0716/stock-price-repository/mock/repositories"
	"github.com/Code0716/stock-price-repository/models"
)

func calendarDay(month time.Month, day, holDiv int) *models.MarketCalendarDay {
	year := 2026
	if month == time.January {
		year = 2027
	}
	return &models.MarketCalendarDay{Date: time.Date(year, month, day, 0, 0, 0, 0, time.UTC), HolDiv: holDiv}
}

func TestLatestTradingDay(t *testing.T) {
	calendar := []*models.MarketCalendarDay{
		calendarDay(time.December, 29, models.MarketHolDivOpen),
		calendarDay(time.December, 30, models.MarketHolDivOpen),
		calendarDay(time.December, 31, models.MarketHolDivClosed),
		calendarDay(time.January, 1, models.MarketHolDivHolidayTrades),
		calendarDay(time.January, 4, models.MarketHolDivOpen),
	}
	tests := []struct {
		name string
		now  time.Time
		want string
	}{
		{"営業日の15:29は前営業日", time.Date(2027, 1, 4, 15, 29, 0, 0, time.UTC), "2026-12-30"},
		{"営業日の15:30は当日", time.Date(2027, 1, 4, 15, 30, 0, 0, time.UTC), "2027-01-04"},
		{"年末年始の休場日は直前の営業日", time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC), "2026-12-30"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mock_repositories.NewMockMarketCalendarRepository(ctrl)
			repo.EXPECT().ListDays(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, from, to time.Time) ([]*models.MarketCalendarDay, error) {
					assert.Equal(t, to.AddDate(0, 0, -tradingDayLookbackDays), from)
					assert.WithinDuration(t, tt.now, to, 24*time.Hour)
					var out []*models.MarketCalendarDay
					for _, d := range calendar {
						if d.Date.Format("2006-01-02") <= to.Format("2006-01-02") {
							out = append(out, d)
						}
					}
					return out, nil
				})
			u := &technicalSignalsInteractorImpl{marketCalendarRepository: repo}
			got, err := u.latestTradingDay(context.Background(), tt.now)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Format("2006-01-02"))
		})
	}
}

func TestGetTechnicalSignals(t *testing.T) {
	now := time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC)
	asOf := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	row := func(brandID, signalType, side string, avg int64) *models.TechnicalSignal {
		return &models.TechnicalSignal{
			AsOfDate: asOf, StockBrandID: brandID, SignalType: signalType, Side: side,
			ClosePrice: decimal.NewFromInt(102), PrevClosePrice: decimal.NewFromInt(100),
			AvgTradingValue20d: decimal.NewFromInt(avg),
		}
	}

	tests := []struct {
		name        string
		rows        []*models.TechnicalSignal
		wantUpdated bool
		wantSymbols []string
	}{
		{name: "当日分が無ければ未更新で空", rows: nil, wantSymbols: []string{}},
		{
			name: "銘柄ごとにまとめて売買代金順に並べる",
			rows: []*models.TechnicalSignal{
				row("a", models.SignalTypeMACD, models.SignalSideBuy, 100),
				row("b", models.SignalTypeRSI, models.SignalSideSell, 900),
				row("a", models.SignalTypeSMA5x25, models.SignalSideBuy, 100),
			},
			wantUpdated: true,
			wantSymbols: []string{"2000", "1000"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			signalRepo := mock_repositories.NewMockTechnicalSignalRepository(ctrl)
			calendarRepo := mock_repositories.NewMockMarketCalendarRepository(ctrl)
			brandRepo := mock_repositories.NewMockStockBrandRepository(ctrl)
			calendarRepo.EXPECT().ListDays(gomock.Any(), now.AddDate(0, 0, -tradingDayLookbackDays), now).
				Return([]*models.MarketCalendarDay{{Date: asOf, HolDiv: models.MarketHolDivOpen}}, nil)
			signalRepo.EXPECT().ListByDate(gomock.Any(), asOf).Return(tt.rows, nil)
			if tt.rows != nil {
				brandRepo.EXPECT().FindByIDs(gomock.Any(), []string{"a", "b"}).Return([]*models.StockBrand{
					{ID: "a", TickerSymbol: "1000", Name: "A", MarketCode: "111"},
					{ID: "b", TickerSymbol: "2000", Name: "B", MarketCode: "112"},
				}, nil)
			}

			got, err := NewTechnicalSignalsInteractor(signalRepo, calendarRepo, brandRepo).
				GetTechnicalSignals(context.Background(), now)
			require.NoError(t, err)
			assert.Equal(t, "2026-12-30", got.AsOfDate)
			assert.Equal(t, tt.wantUpdated, got.Updated)
			symbols := []string{}
			for _, s := range got.Stocks {
				symbols = append(symbols, s.TickerSymbol)
			}
			assert.Equal(t, tt.wantSymbols, symbols)
			if tt.wantUpdated {
				a := got.Stocks[1]
				assert.Equal(t, "0.02", a.ChangeRate.String())
				assert.Equal(t, []models.TechnicalSignalHit{
					{Type: models.SignalTypeSMA5x25, Side: models.SignalSideBuy},
					{Type: models.SignalTypeMACD, Side: models.SignalSideBuy},
				}, a.Signals)
			}
		})
	}
}
