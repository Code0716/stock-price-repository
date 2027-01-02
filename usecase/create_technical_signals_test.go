package usecase

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	mock_repositories "github.com/Code0716/stock-price-repository/mock/repositories"
	"github.com/Code0716/stock-price-repository/models"
)

func TestCreateTechnicalSignals(t *testing.T) {
	now := time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC)
	asOf := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	prev := asOf.AddDate(0, 0, -1)
	from := asOf.AddDate(0, 0, -technicalSignalLookbackDays)

	// 101銘柄（塊の境目をまたぐ）。
	brands := make([]*models.StockBrand, 0, 101)
	symbols := make([]string, 0, 101)
	for i := range 101 {
		symbol := fmt.Sprintf("%04d", 1000+i)
		brands = append(brands, &models.StockBrand{ID: "id-" + symbol, TickerSymbol: symbol})
		symbols = append(symbols, symbol)
	}
	filter := func(s []string) models.ListRangePricesBySymbolsFilter {
		return models.ListRangePricesBySymbolsFilter{Symbols: s, DateFrom: &from, DateTo: &asOf}
	}
	// 30日横ばいの後、当日に上昇（SMA5/25 と ボリンジャーの買い）。
	jumpPrices := func(symbol string) []*models.StockBrandDailyPrice {
		out := make([]*models.StockBrandDailyPrice, 0, 30)
		for i := range 30 {
			c := decimal.NewFromInt(100)
			if i == 29 {
				c = decimal.NewFromInt(110)
			}
			out = append(out, &models.StockBrandDailyPrice{
				TickerSymbol: symbol, Date: asOf.AddDate(0, 0, i-29), High: c, Low: c, Close: c, Volume: 100,
			})
		}
		return out
	}
	// chunkPrices jumped の銘柄は当日に上昇し、他の銘柄は横ばい（シグナルなし）。
	chunkPrices := func(chunk []string, jumped string) []*models.StockBrandDailyPrice {
		var out []*models.StockBrandDailyPrice
		for _, symbol := range chunk {
			prices := jumpPrices(symbol)
			if symbol != jumped {
				last := prices[len(prices)-1]
				last.High, last.Low, last.Close = prices[0].High, prices[0].Low, prices[0].Close
			}
			out = append(out, prices...)
		}
		return out
	}
	wantSignal := func(symbol, signalType string) *models.TechnicalSignal {
		return &models.TechnicalSignal{
			AsOfDate: asOf, StockBrandID: "id-" + symbol, TickerSymbol: symbol,
			SignalType: signalType, Side: models.SignalSideBuy,
			ClosePrice: decimal.NewFromInt(110), PrevClosePrice: decimal.NewFromInt(100),
			AvgTradingValue20d: decimal.NewFromInt(10050),
		}
	}

	type mocks struct {
		tx     *mock_repositories.MockTransaction
		prices *mock_repositories.MockAdjustedDailyPriceRepository
		brands *mock_repositories.MockStockBrandRepository
		signal *mock_repositories.MockTechnicalSignalRepository
		cal    *mock_repositories.MockMarketCalendarRepository
	}
	dates := func(m mocks, d []time.Time) {
		m.cal.EXPECT().ListDays(gomock.Any(), now.AddDate(0, 0, -tradingDayLookbackDays), now).
			Return([]*models.MarketCalendarDay{
				{Date: prev, HolDiv: models.MarketHolDivOpen},
				{Date: asOf, HolDiv: models.MarketHolDivOpen},
			}, nil)
		m.prices.EXPECT().ListRecentTradingDates(gomock.Any(), now, 2).Return(d, nil)
	}
	doInTx := func(m mocks) {
		m.tx.EXPECT().DoInTx(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
	}

	tests := []struct {
		name    string
		setup   func(t *testing.T, m mocks)
		wantErr bool
	}{
		{
			name: "100銘柄ずつ読み、当日までの範囲で判定して洗い替える",
			setup: func(t *testing.T, m mocks) {
				dates(m, []time.Time{asOf, prev})
				m.brands.EXPECT().FindAllMainMarkets(gomock.Any()).Return(brands, nil)
				m.prices.EXPECT().ListRangePricesBySymbols(gomock.Any(), filter(symbols[:100])).Return(chunkPrices(symbols[:100], "1000"), nil)
				m.prices.EXPECT().ListRangePricesBySymbols(gomock.Any(), filter(symbols[100:])).Return(chunkPrices(symbols[100:], "1100"), nil)
				doInTx(m)
				m.signal.EXPECT().ReplaceByDate(gomock.Any(), asOf, gomock.Any()).DoAndReturn(
					func(_ context.Context, _ time.Time, got []*models.TechnicalSignal) error {
						want := []*models.TechnicalSignal{
							wantSignal("1000", models.SignalTypeSMA5x25), wantSignal("1000", models.SignalTypeBollinger),
							wantSignal("1100", models.SignalTypeSMA5x25), wantSignal("1100", models.SignalTypeBollinger),
						}
						assert.Len(t, got, len(want))
						for i := range want {
							assert.Equal(t, want[i].TickerSymbol, got[i].TickerSymbol)
							assert.Equal(t, want[i].SignalType, got[i].SignalType)
							assert.Equal(t, want[i].Side, got[i].Side)
							assert.True(t, want[i].AvgTradingValue20d.Equal(got[i].AvgTradingValue20d))
						}
						return nil
					})
			},
		},
		{
			name: "途中の塊で失敗したら保存しない",
			setup: func(_ *testing.T, m mocks) {
				dates(m, []time.Time{asOf, prev})
				m.brands.EXPECT().FindAllMainMarkets(gomock.Any()).Return(brands, nil)
				m.prices.EXPECT().ListRangePricesBySymbols(gomock.Any(), filter(symbols[:100])).Return(jumpPrices("1000"), nil)
				m.prices.EXPECT().ListRangePricesBySymbols(gomock.Any(), filter(symbols[100:])).Return(nil, errors.New("db error"))
			},
			wantErr: true,
		},
		{
			name: "判定できた銘柄が9割未満なら既存の行を消さずにエラー",
			setup: func(_ *testing.T, m mocks) {
				dates(m, []time.Time{asOf, prev})
				m.brands.EXPECT().FindAllMainMarkets(gomock.Any()).Return(brands[:3], nil)
				m.prices.EXPECT().ListRangePricesBySymbols(gomock.Any(), filter(symbols[:3])).Return(jumpPrices("1000"), nil)
			},
			wantErr: true,
		},
		{
			name: "判定できた銘柄が無ければ既存の行を消さずにエラー",
			setup: func(_ *testing.T, m mocks) {
				dates(m, []time.Time{asOf, prev})
				m.brands.EXPECT().FindAllMainMarkets(gomock.Any()).Return(brands[:1], nil)
				m.prices.EXPECT().ListRangePricesBySymbols(gomock.Any(), filter(symbols[:1])).Return(nil, nil)
			},
			wantErr: true,
		},
		{
			name:    "日足が2営業日分ない",
			setup:   func(_ *testing.T, m mocks) { dates(m, []time.Time{asOf}) },
			wantErr: true,
		},
		{
			name:    "当日の日足が未取得なら前日分を作り直さない",
			setup:   func(_ *testing.T, m mocks) { dates(m, []time.Time{prev, prev.AddDate(0, 0, -1)}) },
			wantErr: true,
		},
		{
			name:    "前営業日の日足が丸ごと欠けていれば判定しない",
			setup:   func(_ *testing.T, m mocks) { dates(m, []time.Time{asOf, prev.AddDate(0, 0, -1)}) },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := mocks{
				tx:     mock_repositories.NewMockTransaction(ctrl),
				prices: mock_repositories.NewMockAdjustedDailyPriceRepository(ctrl),
				brands: mock_repositories.NewMockStockBrandRepository(ctrl),
				signal: mock_repositories.NewMockTechnicalSignalRepository(ctrl),
				cal:    mock_repositories.NewMockMarketCalendarRepository(ctrl),
			}
			tt.setup(t, m)
			u := NewCreateTechnicalSignalsInteractor(m.tx, m.prices, m.brands, m.signal, m.cal)
			err := u.CreateTechnicalSignals(context.Background(), now)
			assert.Equal(t, tt.wantErr, err != nil, "err=%v", err)
		})
	}
}
