//go:generate mockgen -source=$GOFILE -package=mock_$GOPACKAGE -destination=../mock/$GOPACKAGE/$GOFILE
package usecase

import (
	"context"
	"log"
	"time"

	"github.com/pkg/errors"

	"github.com/Code0716/stock-price-repository/domain_service"
	"github.com/Code0716/stock-price-repository/models"
	"github.com/Code0716/stock-price-repository/repositories"
	"github.com/Code0716/stock-price-repository/util"
)

const (
	// technicalSignalChunkSize 一度に日足を読む銘柄数。Raspberry Pi(メモリ1GB)向けに分割する。
	technicalSignalChunkSize = 100
	// technicalSignalLookbackDays 日足を読む暦日数（約270営業日。MACD/RSI の開始点の影響が無視できる長さ）。
	technicalSignalLookbackDays = 400
	// technicalSignalMinEvaluatedRatio 判定できた銘柄がこの割合(%)未満なら、日足が未投入とみなす。
	technicalSignalMinEvaluatedRatio = 90
)

type createTechnicalSignalsInteractorImpl struct {
	tx                        repositories.Transaction
	adjustedDailyPriceRepo    repositories.AdjustedDailyPriceRepository
	stockBrandRepository      repositories.StockBrandRepository
	technicalSignalRepository repositories.TechnicalSignalRepository
	marketCalendarRepository  repositories.MarketCalendarRepository
}

type CreateTechnicalSignalsInteractor interface {
	// CreateTechnicalSignals 直近営業日の終値で成立したシグナルを主要市場の全銘柄について判定し保存する。
	// 同じ基準日の再実行は洗い替えになる。日足が取引カレンダーの直近2営業日とそろわなければエラー。
	CreateTechnicalSignals(ctx context.Context, now time.Time) error
}

func NewCreateTechnicalSignalsInteractor(
	tx repositories.Transaction,
	adjustedDailyPriceRepo repositories.AdjustedDailyPriceRepository,
	stockBrandRepository repositories.StockBrandRepository,
	technicalSignalRepository repositories.TechnicalSignalRepository,
	marketCalendarRepository repositories.MarketCalendarRepository,
) CreateTechnicalSignalsInteractor {
	return &createTechnicalSignalsInteractorImpl{
		tx:                        tx,
		adjustedDailyPriceRepo:    adjustedDailyPriceRepo,
		stockBrandRepository:      stockBrandRepository,
		technicalSignalRepository: technicalSignalRepository,
		marketCalendarRepository:  marketCalendarRepository,
	}
}

func (ci *createTechnicalSignalsInteractorImpl) CreateTechnicalSignals(ctx context.Context, now time.Time) error {
	asOf, prev, err := ci.tradingDates(ctx, now)
	if err != nil {
		return errors.Wrap(err, "tradingDates error")
	}

	brands, err := ci.stockBrandRepository.FindAllMainMarkets(ctx)
	if err != nil {
		return errors.Wrap(err, "FindAllMainMarkets error")
	}

	var signals []*models.TechnicalSignal
	evaluated := 0
	for start := 0; start < len(brands); start += technicalSignalChunkSize {
		chunk := brands[start:min(start+technicalSignalChunkSize, len(brands))]
		found, count, err := ci.detectChunk(ctx, chunk, asOf, prev)
		if err != nil {
			return errors.Wrap(err, "detectChunk error")
		}
		signals = append(signals, found...)
		evaluated += count
	}
	// 日足が一部の銘柄しか無い状態で保存すると不完全な一覧になる。既存の行は消さない。
	if evaluated == 0 || evaluated*100 < len(brands)*technicalSignalMinEvaluatedRatio {
		return errors.Errorf("判定できた銘柄が少なすぎます（%d / %d）", evaluated, len(brands))
	}

	// 最後にまとめて洗い替える。途中で失敗しても一部の銘柄だけの一覧は残らない。
	if err := ci.tx.DoInTx(ctx, func(ctx context.Context) error {
		if err := ci.technicalSignalRepository.ReplaceByDate(ctx, asOf, signals); err != nil {
			return errors.Wrap(err, "ReplaceByDate error")
		}
		return nil
	}); err != nil {
		return errors.Wrap(err, "DoInTx error")
	}

	log.Printf("technical signals: asOf=%s evaluated=%d signals=%d", asOf.Format(util.DateLayout), evaluated, len(signals))
	return nil
}

// tradingDates 判定する当日と前営業日を返す。日足の直近2日が取引カレンダーと一致しなければエラー。
// 当日分の未取得で前日分を作り直したり、欠けた日をまたいで比較したりしないため。
func (ci *createTechnicalSignalsInteractorImpl) tradingDates(ctx context.Context, now time.Time) (time.Time, time.Time, error) {
	var zero time.Time
	expected, err := recentTradingDays(ctx, ci.marketCalendarRepository, now, 2)
	if err != nil {
		return zero, zero, errors.Wrap(err, "recentTradingDays error")
	}
	dates, err := ci.adjustedDailyPriceRepo.ListRecentTradingDates(ctx, now, 2)
	if err != nil {
		return zero, zero, errors.Wrap(err, "ListRecentTradingDates error")
	}
	if len(dates) < 2 {
		return zero, zero, errors.New("日足が2営業日分ありません")
	}
	for i, want := range expected {
		if dates[i].Format(util.DateLayout) != want.Format(util.DateLayout) {
			return zero, zero, errors.Errorf("%s の日足がありません（日足の直近は %s）",
				want.Format(util.DateLayout), dates[0].Format(util.DateLayout))
		}
	}
	return dates[0], dates[1], nil
}

// detectChunk 銘柄の塊ごとに日足を読んで判定し、成立したシグナルと判定できた銘柄数を返す。
func (ci *createTechnicalSignalsInteractorImpl) detectChunk(
	ctx context.Context, brands []*models.StockBrand, asOf, prev time.Time,
) ([]*models.TechnicalSignal, int, error) {
	symbols := make([]string, 0, len(brands))
	for _, b := range brands {
		symbols = append(symbols, b.TickerSymbol)
	}
	from := asOf.AddDate(0, 0, -technicalSignalLookbackDays)
	prices, err := ci.adjustedDailyPriceRepo.ListRangePricesBySymbols(ctx, models.ListRangePricesBySymbolsFilter{
		Symbols:  symbols,
		DateFrom: &from,
		DateTo:   &asOf,
	})
	if err != nil {
		return nil, 0, errors.Wrap(err, "ListRangePricesBySymbols error")
	}

	bySymbol := make(map[string][]*models.StockBrandDailyPrice, len(brands))
	for _, p := range prices {
		bySymbol[p.TickerSymbol] = append(bySymbol[p.TickerSymbol], p)
	}

	var signals []*models.TechnicalSignal
	evaluated := 0
	for _, b := range brands {
		d := domain_service.DetectTechnicalSignals(bySymbol[b.TickerSymbol], asOf, prev)
		if d == nil {
			continue
		}
		evaluated++
		for _, hit := range d.Hits {
			signals = append(signals, &models.TechnicalSignal{
				AsOfDate:           asOf,
				StockBrandID:       b.ID,
				TickerSymbol:       b.TickerSymbol,
				SignalType:         hit.Type,
				Side:               hit.Side,
				ClosePrice:         d.Close,
				PrevClosePrice:     d.PrevClose,
				AvgTradingValue20d: d.AvgTradingValue20d,
			})
		}
	}
	return signals, evaluated, nil
}
