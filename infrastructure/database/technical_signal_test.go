package database

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	genModel "github.com/Code0716/stock-price-repository/infrastructure/database/gen_model"
	"github.com/Code0716/stock-price-repository/models"
	"github.com/Code0716/stock-price-repository/test/helper"
)

func technicalSignalFixture(date time.Time, signalType string) *models.TechnicalSignal {
	return &models.TechnicalSignal{
		AsOfDate: date, StockBrandID: "brand-1", TickerSymbol: "1001",
		SignalType: signalType, Side: models.SignalSideBuy,
		ClosePrice: decimal.RequireFromString("110.5"), PrevClosePrice: decimal.NewFromInt(100),
		AvgTradingValue20d: decimal.NewFromInt(500000000),
	}
}

func TestTechnicalSignalRepositoryImpl(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	helper.TruncateAllTables(t, db)
	ctx := context.Background()
	now := time.Now()
	require.NoError(t, NewStockBrandRepositoryImpl(db).UpsertStockBrands(ctx, []*models.StockBrand{
		{ID: "brand-1", TickerSymbol: "1001", Name: "A", MarketCode: "111", MarketName: "Prime", CreatedAt: now, UpdatedAt: now},
	}))
	repo := NewTechnicalSignalRepositoryImpl(db)
	day, past := mcDate(2026, 12, 25), mcDate(2026, 12, 24)

	require.NoError(t, repo.ReplaceByDate(ctx, past, []*models.TechnicalSignal{technicalSignalFixture(past, models.SignalTypeMACD)}))
	require.NoError(t, repo.ReplaceByDate(ctx, day, []*models.TechnicalSignal{technicalSignalFixture(day, models.SignalTypeMACD)}))
	require.NoError(t, repo.ReplaceByDate(ctx, day, []*models.TechnicalSignal{technicalSignalFixture(day, models.SignalTypeRSI)}))

	got, err := repo.ListByDate(ctx, day)
	require.NoError(t, err)
	require.Len(t, got, 1, "同じ基準日は洗い替え")
	assert.Equal(t, models.SignalTypeRSI, got[0].SignalType)
	assert.Equal(t, "110.5", got[0].ClosePrice.String())
	assert.Equal(t, "500000000", got[0].AvgTradingValue20d.String())

	old, err := repo.ListByDate(ctx, past)
	require.NoError(t, err)
	assert.Len(t, old, 1, "他の基準日は残る")

	require.NoError(t, repo.ReplaceByDate(ctx, day, nil))
	got, err = repo.ListByDate(ctx, day)
	require.NoError(t, err)
	assert.Empty(t, got, "空なら削除だけ")
}

func TestTechnicalSignalRepositoryImpl_convertToDBModel(t *testing.T) {
	m := technicalSignalFixture(time.Date(2026, 12, 25, 17, 30, 0, 0, time.Local), models.SignalTypeMACD)
	got := (&TechnicalSignalRepositoryImpl{}).convertToDBModel(m)
	assert.Equal(t, mcDate(2026, 12, 25), got.AsOfDate, "時刻は落とす")
	assert.Equal(t, 110.5, got.ClosePrice)
	assert.Equal(t, "brand-1", got.StockBrandID)
}

func TestTechnicalSignalRepositoryImpl_convertToDomainModel(t *testing.T) {
	got := (&TechnicalSignalRepositoryImpl{}).convertToDomainModel(&genModel.TechnicalSignal{
		AsOfDate: mcDate(2026, 12, 25), StockBrandID: "brand-1", TickerSymbol: "1001",
		SignalType: models.SignalTypeMACD, Side: models.SignalSideSell, ClosePrice: 110.5,
	})
	assert.Equal(t, "110.5", got.ClosePrice.String())
	assert.Equal(t, models.SignalSideSell, got.Side)
}
