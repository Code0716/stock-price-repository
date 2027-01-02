package database

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	genModel "github.com/Code0716/stock-price-repository/infrastructure/database/gen_model"
	genQuery "github.com/Code0716/stock-price-repository/infrastructure/database/gen_query"
	"github.com/Code0716/stock-price-repository/models"
	"github.com/Code0716/stock-price-repository/repositories"
)

// technicalSignalBatchSize 一括登録の1回あたりの行数。
const technicalSignalBatchSize = 500

type TechnicalSignalRepositoryImpl struct {
	query *genQuery.Query
}

func NewTechnicalSignalRepositoryImpl(db *gorm.DB) repositories.TechnicalSignalRepository {
	return &TechnicalSignalRepositoryImpl{query: genQuery.Use(db)}
}

func (ti *TechnicalSignalRepositoryImpl) ReplaceByDate(ctx context.Context, asOfDate time.Time, signals []*models.TechnicalSignal) error {
	tx := TxOrDefault(ctx, ti.query)

	if _, err := tx.TechnicalSignal.WithContext(ctx).
		Where(tx.TechnicalSignal.AsOfDate.Eq(dateOnlyOf(asOfDate))).
		Delete(); err != nil {
		return errors.Wrap(err, "TechnicalSignalRepositoryImpl.ReplaceByDate delete error")
	}
	if len(signals) == 0 {
		return nil
	}

	rows := make([]*genModel.TechnicalSignal, 0, len(signals))
	for _, s := range signals {
		rows = append(rows, ti.convertToDBModel(s))
	}
	if err := tx.TechnicalSignal.WithContext(ctx).CreateInBatches(rows, technicalSignalBatchSize); err != nil {
		return errors.Wrap(err, "TechnicalSignalRepositoryImpl.ReplaceByDate create error")
	}
	return nil
}

func (ti *TechnicalSignalRepositoryImpl) ListByDate(ctx context.Context, asOfDate time.Time) ([]*models.TechnicalSignal, error) {
	tx := TxOrDefault(ctx, ti.query)

	rows, err := tx.TechnicalSignal.WithContext(ctx).
		Where(tx.TechnicalSignal.AsOfDate.Eq(dateOnlyOf(asOfDate))).
		Find()
	if err != nil {
		return nil, errors.Wrap(err, "TechnicalSignalRepositoryImpl.ListByDate error")
	}

	signals := make([]*models.TechnicalSignal, 0, len(rows))
	for _, r := range rows {
		signals = append(signals, ti.convertToDomainModel(r))
	}
	return signals, nil
}

func (ti *TechnicalSignalRepositoryImpl) convertToDBModel(s *models.TechnicalSignal) *genModel.TechnicalSignal {
	return &genModel.TechnicalSignal{
		AsOfDate:           dateOnlyOf(s.AsOfDate),
		StockBrandID:       s.StockBrandID,
		TickerSymbol:       s.TickerSymbol,
		SignalType:         s.SignalType,
		Side:               s.Side,
		ClosePrice:         s.ClosePrice.Round(4).InexactFloat64(),
		PrevClosePrice:     s.PrevClosePrice.Round(4).InexactFloat64(),
		AvgTradingValue20D: s.AvgTradingValue20d.Round(4).InexactFloat64(),
	}
}

func (ti *TechnicalSignalRepositoryImpl) convertToDomainModel(m *genModel.TechnicalSignal) *models.TechnicalSignal {
	return &models.TechnicalSignal{
		AsOfDate:           m.AsOfDate,
		StockBrandID:       m.StockBrandID,
		TickerSymbol:       m.TickerSymbol,
		SignalType:         m.SignalType,
		Side:               m.Side,
		ClosePrice:         decimal.NewFromFloat(m.ClosePrice),
		PrevClosePrice:     decimal.NewFromFloat(m.PrevClosePrice),
		AvgTradingValue20d: decimal.NewFromFloat(m.AvgTradingValue20D),
	}
}
