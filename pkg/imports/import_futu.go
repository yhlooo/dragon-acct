package imports

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// ImportFutu 导入富途交易记录
func ImportFutu(_ context.Context, r io.Reader, w io.Writer) error {
	csvR := csv.NewReader(r)
	csvR.TrimLeadingSpace = true
	csvR.LazyQuotes = true
	rows, err := csvR.ReadAll()
	if err != nil {
		return fmt.Errorf("read csv error: %w", err)
	}

	csvW := csv.NewWriter(w)
	defer csvW.Flush()

	var (
		sideI     = -1
		nameI     = -1
		currencyI = -1
		quantityI = -1
		priceI    = -1
		amountI   = -1
		dateI     = -1
		feesI     = -1
	)
	for i, row := range rows {
		if i == 0 {
			for j, cell := range row {
				switch cell {
				case "\ufeff\"Side\"":
					sideI = j
				case "Name":
					nameI = j
				case "Currency":
					currencyI = j
				case "Fill Qty":
					quantityI = j
				case "Fill Price":
					priceI = j
				case "Fill Amount":
					amountI = j
				case "Fill Time":
					dateI = j
				case "Total":
					feesI = j
				}
			}
			switch {
			case sideI == -1:
				return fmt.Errorf(`"Side" column not found in CSV`)
			case nameI == -1:
				return fmt.Errorf(`"Name" column not found in CSV`)
			case currencyI == -1:
				return fmt.Errorf(`"Currency" column not found in CSV`)
			case quantityI == -1:
				return fmt.Errorf(`"Fill Qty" column not found in CSV`)
			case priceI == -1:
				return fmt.Errorf(`"Fill Price" column not found in CSV`)
			case amountI == -1:
				return fmt.Errorf(`"Fill Amount" column not found in CSV`)
			case dateI == -1:
				return fmt.Errorf(`"Fill Time" column not found in CSV`)
			case feesI == -1:
				return fmt.Errorf(`"Total" column not found in CSV`)
			}
			continue
		}

		if row[amountI] == "" {
			// 没有成交
			continue
		}

		side := row[sideI]
		name := row[nameI]         // 产品名
		currency := row[currencyI] // 货币

		quantity, err := decimal.NewFromString(strings.ReplaceAll(row[quantityI], ",", "")) // 数量
		if err != nil {
			return fmt.Errorf("parse quantity %q error: %w", row[quantityI], err)
		}
		price, err := decimal.NewFromString(strings.ReplaceAll(row[priceI], ",", "")) // 价格
		if err != nil {
			return fmt.Errorf("parse price %q error: %w", row[priceI], err)
		}
		amount, err := decimal.NewFromString(strings.ReplaceAll(row[amountI], ",", "")) // 金额
		if err != nil {
			return fmt.Errorf("parse amount %q error: %w", row[amountI], err)
		}
		date, err := time.Parse("Jan 2, 2006 15:04:05 MST", strings.ReplaceAll(row[dateI], "ET", "EDT")) // 日期
		if err != nil {
			return fmt.Errorf("parse date %q error: %w", row[dateI], err)
		}
		fees, err := decimal.NewFromString(strings.ReplaceAll(row[feesI], ",", "")) // 手续费
		if err != nil {
			return fmt.Errorf("parse fees %q error: %w", row[feesI], err)
		}

		switch side {
		case "Sell":
			_ = csvW.Write([]string{
				date.Format(time.DateOnly),
				quantity.StringFixedBank(2), name, "",
				amount.Sub(fees).StringFixedBank(2), currency, "",
				"", fmt.Sprintf("price: %s, fees: %s", price.StringFixedBank(2), fees.StringFixedBank(2)),
			})
		case "Buy":
			_ = csvW.Write([]string{
				date.Format(time.DateOnly),
				amount.Add(fees).StringFixedBank(2), currency, "",
				quantity.StringFixedBank(2), name, "",
				"", fmt.Sprintf("price: %s, fees: %s", price.StringFixedBank(2), fees.StringFixedBank(2)),
			})
		default:
			return fmt.Errorf("invalid side %q, expected 'Sell' or 'Buy'", side)
		}
	}

	return nil
}
