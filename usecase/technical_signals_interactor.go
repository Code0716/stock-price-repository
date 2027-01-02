//go:generate mockgen -source=$GOFILE -package=mock_$GOPACKAGE -destination=../mock/$GOPACKAGE/$GOFILE
package usecase

import (
	"context"
	"sort"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"

	"github.com/Code0716/stock-price-repository/domain_service"
	"github.com/Code0716/stock-price-repository/models"
	"github.com/Code0716/stock-price-repository/repositories"
	"github.com/Code0716/stock-price-repository/util"
)

const (
	// dailyPriceReadyHour / Minute この時刻以降は当日分の一覧があるべきとみなす。
	dailyPriceReadyHour   = 15
	dailyPriceReadyMinute = 30
	// tradingDayLookbackDays 直近営業日を探す暦日数（年末年始・連休より十分長い）。
	tradingDayLookbackDays = 30
)

type technicalSignalsInteractorImpl struct {
	technicalSignalRepository repositories.TechnicalSignalRepository
	marketCalendarRepository  repositories.MarketCalendarRepository
	stockBrandRepository      repositories.StockBrandRepository
}

type TechnicalSignalsInteractor interface {
	// GetTechnicalSignals 最新営業日のシグナル一覧を返す。その日の行が無ければ Updated=false で空を返す。
	GetTechnicalSignals(ctx context.Context, now time.Time) (*models.TechnicalSignalList, error)
}

func NewTechnicalSignalsInteractor(
	technicalSignalRepository repositories.TechnicalSignalRepository,
	marketCalendarRepository repositories.MarketCalendarRepository,
	stockBrandRepository repositories.StockBrandRepository,
) TechnicalSignalsInteractor {
	return &technicalSignalsInteractorImpl{
		technicalSignalRepository: technicalSignalRepository,
		marketCalendarRepository:  marketCalendarRepository,
		stockBrandRepository:      stockBrandRepository,
	}
}

func (ti *technicalSignalsInteractorImpl) GetTechnicalSignals(ctx context.Context, now time.Time) (*models.TechnicalSignalList, error) {
	asOf, err := ti.latestTradingDay(ctx, now)
	if err != nil {
		return nil, errors.Wrap(err, "latestTradingDay error")
	}

	signals, err := ti.technicalSignalRepository.ListByDate(ctx, asOf)
	if err != nil {
		return nil, errors.Wrap(err, "ListByDate error")
	}

	result := &models.TechnicalSignalList{
		AsOfDate: asOf.Format(util.DateLayout),
		Updated:  len(signals) > 0,
		Stocks:   []*models.TechnicalSignalStock{},
	}
	if len(signals) == 0 {
		return result, nil
	}

	stocks, err := ti.buildStocks(ctx, signals)
	if err != nil {
		return nil, errors.Wrap(err, "buildStocks error")
	}
	result.Stocks = stocks
	return result, nil
}

// latestTradingDay 取引カレンダーから、一覧があるべき最新営業日を返す。
func (ti *technicalSignalsInteractorImpl) latestTradingDay(ctx context.Context, now time.Time) (time.Time, error) {
	days, err := recentTradingDays(ctx, ti.marketCalendarRepository, now, 1)
	if err != nil {
		return time.Time{}, errors.Wrap(err, "recentTradingDays error")
	}
	return days[0], nil
}

// recentTradingDays now 時点で日足があるべき直近の営業日を新しい順に n 件返す。
// 当日は 15:30 以降に含める。
func recentTradingDays(
	ctx context.Context, repo repositories.MarketCalendarRepository, now time.Time, n int,
) ([]time.Time, error) {
	to := now
	if now.Hour()*60+now.Minute() < dailyPriceReadyHour*60+dailyPriceReadyMinute {
		to = now.AddDate(0, 0, -1)
	}
	days, err := repo.ListDays(ctx, to.AddDate(0, 0, -tradingDayLookbackDays), to)
	if err != nil {
		return nil, errors.Wrap(err, "ListDays error")
	}
	out := make([]time.Time, 0, n)
	for i := len(days) - 1; i >= 0 && len(out) < n; i-- {
		if days[i].IsTradingDay() {
			out = append(out, days[i].Date)
		}
	}
	if len(out) < n {
		return nil, errors.New("取引カレンダーに営業日がありません（sync_market_calendar を確認）")
	}
	return out, nil
}

// buildStocks 行を銘柄ごとにまとめ、売買代金の降順に並べる。
func (ti *technicalSignalsInteractorImpl) buildStocks(
	ctx context.Context, signals []*models.TechnicalSignal,
) ([]*models.TechnicalSignalStock, error) {
	byBrand := make(map[string][]*models.TechnicalSignal)
	for _, s := range signals {
		byBrand[s.StockBrandID] = append(byBrand[s.StockBrandID], s)
	}
	ids := make([]string, 0, len(byBrand))
	for id := range byBrand {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	brands, err := ti.stockBrandRepository.FindByIDs(ctx, ids)
	if err != nil {
		return nil, errors.Wrap(err, "FindByIDs error")
	}

	stocks := make([]*models.TechnicalSignalStock, 0, len(brands))
	for _, b := range brands {
		rows := byBrand[b.ID]
		if len(rows) == 0 {
			continue
		}
		sort.Slice(rows, func(i, j int) bool {
			return domain_service.TechnicalSignalTypeOrder(rows[i].SignalType) < domain_service.TechnicalSignalTypeOrder(rows[j].SignalType)
		})
		hits := make([]models.TechnicalSignalHit, 0, len(rows))
		for _, r := range rows {
			hits = append(hits, models.TechnicalSignalHit{Type: r.SignalType, Side: r.Side})
		}

		first := rows[0]
		changeRate := decimal.Zero
		if !first.PrevClosePrice.IsZero() {
			changeRate = first.ClosePrice.Sub(first.PrevClosePrice).Div(first.PrevClosePrice).Round(6)
		}
		stocks = append(stocks, &models.TechnicalSignalStock{
			TickerSymbol:       b.TickerSymbol,
			Name:               b.Name,
			MarketCode:         b.MarketCode,
			MarketName:         b.MarketName,
			Close:              first.ClosePrice,
			PrevClose:          first.PrevClosePrice,
			ChangeRate:         changeRate,
			AvgTradingValue20d: first.AvgTradingValue20d,
			Signals:            hits,
		})
	}
	sort.Slice(stocks, func(i, j int) bool {
		if !stocks[i].AvgTradingValue20d.Equal(stocks[j].AvgTradingValue20d) {
			return stocks[i].AvgTradingValue20d.GreaterThan(stocks[j].AvgTradingValue20d)
		}
		return stocks[i].TickerSymbol < stocks[j].TickerSymbol
	})
	return stocks, nil
}
