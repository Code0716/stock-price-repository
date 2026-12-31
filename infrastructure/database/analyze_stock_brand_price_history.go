//go:generate mockgen -source=$GOFILE -package=mock_$GOPACKAGE -destination=../../mock/$GOPACKAGE/$GOFILE
package database

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	genQuery "github.com/Code0716/stock-price-repository/infrastructure/database/gen_query"
	"github.com/Code0716/stock-price-repository/repositories"
)

type AnalyzeStockBrandPriceHistoryRepositoryImpl struct {
	query *genQuery.Query
}

func NewAnalyzeStockBrandPriceHistoryRepositoryImpl(db *gorm.DB) repositories.AnalyzeStockBrandPriceHistoryRepository {
	return &AnalyzeStockBrandPriceHistoryRepositoryImpl{
		query: genQuery.Use(db),
	}
}

// DeleteByStockBrandIDs 銘柄IDと一致したものを削除する
func (ai *AnalyzeStockBrandPriceHistoryRepositoryImpl) DeleteByStockBrandIDs(ctx context.Context, ids []string) error {
	tx := TxOrDefault(ctx, ai.query)

	if _, err := tx.AnalyzeStockBrandPriceHistory.WithContext(ctx).
		Where(tx.AnalyzeStockBrandPriceHistory.StockBrandID.In(ids...)).
		Delete(); err != nil {
		return errors.Wrap(err, "AnalyzeStockBrandPriceHistoryRepositoryImpl.DeleteByStockBrandIDs error")
	}

	return nil
}
