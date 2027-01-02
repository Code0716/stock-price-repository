package domain_service

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/Code0716/stock-price-repository/models"
	"github.com/Code0716/stock-price-repository/util"
)

// 本ファイルは「前営業日は不成立、当日の終値で成立した」テクニカルシグナルを判定する。
// 表示専用で、スコアや順位は付けない。

// minTechnicalSignalBars 判定に必要な日足の本数（20日平均売買代金とボリンジャーの前日分）。
const minTechnicalSignalBars = 21

// technicalSignalAvgDays 売買代金の平均を取る日数。
const technicalSignalAvgDays = 20

const (
	macdSignalShort     = 12
	macdSignalLong      = 26
	macdSignalSignal    = 9
	ichimokuConvPeriod  = 9
	ichimokuBasePeriod  = 26
	ichimokuSpanBPeriod = 52

	// indicatorCompareScale 指標値を比べる小数桁数。
	indicatorCompareScale = 8

	rsiSignalPeriod = 14
	bbSignalPeriod  = 20
	stochSignalK    = 14
	stochSignalD    = 3
	// ichimokuSignalShift 先行スパン・遅行スパンをずらす本数（チャート表示と同じ）。
	ichimokuSignalShift = 26
)

// signalCheck 当日 i と前日 i-1 を比べて買い・売りの成立を返す。履歴が足りなければ両方 false。
type signalCheck struct {
	signalType string
	check      func(prices []*models.StockBrandDailyPrice, closes []decimal.Decimal, i int) (buy, sell bool)
}

// technicalSignalChecks 判定順（一覧の表示順でもある）。
var technicalSignalChecks = []signalCheck{
	{models.SignalTypeSMA5x25, smaCrossCheck(5, 25)},
	{models.SignalTypeSMA25x75, smaCrossCheck(25, 75)},
	{models.SignalTypeMACD, macdCrossCheck},
	{models.SignalTypeRSI, rsiCheck},
	{models.SignalTypeBollinger, bollingerCheck},
	{models.SignalTypeStochastics, stochasticsCheck},
	{models.SignalTypeIchimokuSanyaku, sanyakuCheck},
}

// TechnicalSignalTypeOrder シグナル種類の表示順（0 始まり）。
func TechnicalSignalTypeOrder(signalType string) int {
	for i, c := range technicalSignalChecks {
		if c.signalType == signalType {
			return i
		}
	}
	return len(technicalSignalChecks)
}

// DetectTechnicalSignals 日付昇順の日足から asOf の終値で新たに成立したシグナルを判定する。
// asOf より後の日足は使わない。当日か前営業日 prevTradingDate の日足が無い、
// または本数が足りない銘柄は nil（判定対象外）を返す。
func DetectTechnicalSignals(prices []*models.StockBrandDailyPrice, asOf, prevTradingDate time.Time) *models.TechnicalSignalDetection {
	i := indexOfDate(prices, asOf)
	if i < minTechnicalSignalBars-1 || !sameDate(prices[i-1].Date, prevTradingDate) {
		return nil
	}
	prices = prices[:i+1]
	closes := ExtractClosePrices(prices)

	result := &models.TechnicalSignalDetection{
		Close:              closes[i],
		PrevClose:          closes[i-1],
		AvgTradingValue20d: avgTradingValue(prices, technicalSignalAvgDays),
		Hits:               []models.TechnicalSignalHit{},
	}
	for _, c := range technicalSignalChecks {
		buy, sell := c.check(prices, closes, i)
		if buy {
			result.Hits = append(result.Hits, models.TechnicalSignalHit{Type: c.signalType, Side: models.SignalSideBuy})
		}
		if sell {
			result.Hits = append(result.Hits, models.TechnicalSignalHit{Type: c.signalType, Side: models.SignalSideSell})
		}
	}
	return result
}

func sameDate(a, b time.Time) bool {
	return a.Format(util.DateLayout) == b.Format(util.DateLayout)
}

func indexOfDate(prices []*models.StockBrandDailyPrice, date time.Time) int {
	for i := len(prices) - 1; i >= 0; i-- {
		if sameDate(prices[i].Date, date) {
			return i
		}
	}
	return -1
}

// avgTradingValue 末尾 days 本の 出来高×終値 の平均。
func avgTradingValue(prices []*models.StockBrandDailyPrice, days int) decimal.Decimal {
	sum := decimal.Zero
	for _, p := range prices[len(prices)-days:] {
		sum = sum.Add(p.Close.Mul(decimal.NewFromInt(p.Volume)))
	}
	return sum.Div(decimal.NewFromInt(int64(days)))
}

func crossedAbove(prevA, prevB, a, b decimal.Decimal) bool {
	return prevA.LessThanOrEqual(prevB) && a.GreaterThan(b)
}

func crossedBelow(prevA, prevB, a, b decimal.Decimal) bool {
	return prevA.GreaterThanOrEqual(prevB) && a.LessThan(b)
}

func smaCrossCheck(short, long int) func([]*models.StockBrandDailyPrice, []decimal.Decimal, int) (bool, bool) {
	return func(_ []*models.StockBrandDailyPrice, closes []decimal.Decimal, i int) (bool, bool) {
		// 前日の長期線が確定していないと、0 からの見かけのクロスになる。
		if i < long {
			return false, false
		}
		window := closes[i-long:]
		s, l := smaSeries(window, short), smaSeries(window, long)
		j := len(window) - 1
		return crossedAbove(s[j-1], l[j-1], s[j], l[j]), crossedBelow(s[j-1], l[j-1], s[j], l[j])
	}
}

func macdCrossCheck(_ []*models.StockBrandDailyPrice, closes []decimal.Decimal, i int) (bool, bool) {
	// Signal 線が確定するのは index 33 から。
	if i < macdSignalLong+macdSignalSignal-1 {
		return false, false
	}
	m := CalculateMACD(closes, macdSignalShort, macdSignalLong, macdSignalSignal)
	if m == nil {
		return false, false
	}
	pm, ps := roundIndicator(m[i-1].MACD), roundIndicator(m[i-1].Signal)
	cm, cs := roundIndicator(m[i].MACD), roundIndicator(m[i].Signal)
	return crossedAbove(pm, ps, cm, cs), crossedBelow(pm, ps, cm, cs)
}

func rsiCheck(_ []*models.StockBrandDailyPrice, closes []decimal.Decimal, i int) (bool, bool) {
	// 前日まで値動きが無いと RSI は代用値の 100 になるので判定しない。
	if i <= rsiSignalPeriod || allEqual(closes[:i]) {
		return false, false
	}
	r := CalculateRSI(closes, rsiSignalPeriod)
	prev, cur := roundIndicator(r[i-1]), roundIndicator(r[i])
	lower, upper := decimal.NewFromInt(30), decimal.NewFromInt(70)
	return crossedAbove(prev, lower, cur, lower), crossedBelow(prev, upper, cur, upper)
}

func bollingerCheck(_ []*models.StockBrandDailyPrice, closes []decimal.Decimal, i int) (bool, bool) {
	if i < bbSignalPeriod {
		return false, false
	}
	// 当日と前日の2本だけあればよい。
	window := closes[i-bbSignalPeriod:]
	bb := CalculateBollingerBands(window, bbSignalPeriod, decimal.NewFromInt(2))
	j := len(window) - 1
	return crossedAbove(window[j-1], roundIndicator(bb[j-1].Upper), window[j], roundIndicator(bb[j].Upper)),
		crossedBelow(window[j-1], roundIndicator(bb[j-1].Lower), window[j], roundIndicator(bb[j].Lower))
}

func stochasticsCheck(prices []*models.StockBrandDailyPrice, _ []decimal.Decimal, i int) (bool, bool) {
	if i < stochSignalK+stochSignalD-1 {
		return false, false
	}
	// 値幅ゼロの %K は 0 で代用されるだけなので、使う日に含まれる場合は判定しない。
	for end := i - stochSignalD; end <= i; end++ {
		if flatRange(prices[end-stochSignalK+1 : end+1]) {
			return false, false
		}
	}
	s := CalculateStochastics(prices, stochSignalK, stochSignalD)
	pk, pd := roundIndicator(s[i-1].K), roundIndicator(s[i-1].D)
	k, d := roundIndicator(s[i].K), roundIndicator(s[i].D)
	lower, upper := decimal.NewFromInt(20), decimal.NewFromInt(80)
	buy := crossedAbove(pk, pd, k, d) && k.LessThanOrEqual(lower) && d.LessThanOrEqual(lower)
	sell := crossedBelow(pk, pd, k, d) && k.GreaterThanOrEqual(upper) && d.GreaterThanOrEqual(upper)
	return buy, sell
}

func allEqual(values []decimal.Decimal) bool {
	for _, v := range values {
		if !v.Equal(values[0]) {
			return false
		}
	}
	return true
}

// flatRange 期間内の高値と安値がすべて同じ値か。
func flatRange(prices []*models.StockBrandDailyPrice) bool {
	for _, p := range prices {
		if !p.High.Equal(prices[0].Low) || !p.Low.Equal(prices[0].Low) {
			return false
		}
	}
	return true
}

func sanyakuCheck(prices []*models.StockBrandDailyPrice, closes []decimal.Decimal, i int) (bool, bool) {
	// 前日の雲（さらに26本前の先行スパンB=52本）が確定している必要がある。
	if i-1 < ichimokuSpanBPeriod-1+ichimokuSignalShift {
		return false, false
	}
	ich := CalculateIchimoku(prices, ichimokuConvPeriod, ichimokuBasePeriod, ichimokuSpanBPeriod)

	state := func(j int) (bullish, bearish bool) {
		cloud := ich[j-ichimokuSignalShift]
		top := decimalMax(cloud.SenkouA, cloud.SenkouB)
		bottom := cloud.SenkouA
		if cloud.SenkouB.LessThan(bottom) {
			bottom = cloud.SenkouB
		}
		lagged := closes[j-ichimokuSignalShift]
		bullish = ich[j].Tenkan.GreaterThan(ich[j].Kijun) && closes[j].GreaterThan(top) && closes[j].GreaterThan(lagged)
		bearish = ich[j].Tenkan.LessThan(ich[j].Kijun) && closes[j].LessThan(bottom) && closes[j].LessThan(lagged)
		return bullish, bearish
	}

	prevBull, prevBear := state(i - 1)
	bull, bear := state(i)
	return bull && !prevBull, bear && !prevBear
}

// roundIndicator 割り切れない除算の丸め誤差を落とし、同値・閾値ちょうどの比較を正しくする。
func roundIndicator(v decimal.Decimal) decimal.Decimal { return v.Round(indicatorCompareScale) }
