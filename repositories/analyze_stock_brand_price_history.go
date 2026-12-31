//go:generate mockgen -source=$GOFILE -package=mock_$GOPACKAGE -destination=../mock/$GOPACKAGE/$GOFILE
package repositories

import "context"

// AnalyzeStockBrandPriceHistoryRepository は過去の分析履歴テーブルを扱う。
// 分析機能は廃止済みで、上場廃止銘柄の後片付けだけに使う。
type AnalyzeStockBrandPriceHistoryRepository interface {
	// DeleteByStockBrandIDs 銘柄IDで一致したものを削除する
	DeleteByStockBrandIDs(ctx context.Context, ids []string) error
}
