//go:generate mockgen -source=$GOFILE -package=mock_$GOPACKAGE -destination=../mock/$GOPACKAGE/$GOFILE

package repositories

import (
	"context"
	"time"

	"github.com/Code0716/stock-price-repository/models"
)

type TechnicalSignalRepository interface {
	// ReplaceByDate asOfDate の行を削除してから signals を登録する。同一トランザクションで呼ぶこと。
	ReplaceByDate(ctx context.Context, asOfDate time.Time, signals []*models.TechnicalSignal) error
	// ListByDate asOfDate の行を取得する。
	ListByDate(ctx context.Context, asOfDate time.Time) ([]*models.TechnicalSignal, error)
}
