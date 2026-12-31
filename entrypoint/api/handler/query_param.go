package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/Code0716/stock-price-repository/driver"
)

// parseBoundedInt はクエリパラメータを正の整数として読み取る。
// max に 0 を渡すと上限チェックを省略する。値が空文字列の場合は defaultVal を返す。
func parseBoundedInt(server driver.HTTPServer, r *http.Request, key string, defaultVal, max int) (int, error) {
	str := server.GetQueryParam(r, key)
	if str == "" {
		return defaultVal, nil
	}
	v, err := strconv.Atoi(str)
	if err != nil {
		return 0, &validationError{message: fmt.Sprintf("%sは数値である必要があります", key)}
	}
	if v <= 0 {
		return 0, &validationError{message: fmt.Sprintf("%sは正の整数である必要があります", key)}
	}
	if max > 0 && v > max {
		return 0, &validationError{message: fmt.Sprintf("%sは%d以下である必要があります", key, max)}
	}
	return v, nil
}

// OffsetPaginationInfo はページ番号方式の一覧レスポンスのページ情報。
type OffsetPaginationInfo struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}
