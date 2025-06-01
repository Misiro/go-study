package tool

import "github.com/shopspring/decimal"

var OneHundredDecimal = decimal.NewFromInt(100)

func Fen2Yuan(fen int64) float64 {
	y, _ := decimal.NewFromInt(fen).Div(OneHundredDecimal).Truncate(2).Float64()
	return y
}
