package main

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// unpricedLabel is what the web panel shows for data without a configured
// price: the same words, so both interfaces agree.
const unpricedLabel = "费率未配置（免费/未定价）"

// fmtCompact renders a count the way the web panel does: 1.2M, 34.5k, and
// grouped digits below ten thousand.
func fmtCompact(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	abs := math.Abs(v)
	switch {
	case abs >= 1e9:
		return trimDecimal(v/1e9) + "B"
	case abs >= 1e6:
		return trimDecimal(v/1e6) + "M"
	case abs >= 1e4:
		return trimDecimal(v/1e3) + "k"
	}
	return groupThousands(strconv.FormatFloat(math.Round(v), 'f', 0, 64))
}

func trimDecimal(v float64) string {
	s := strconv.FormatFloat(v, 'f', 1, 64)
	return strings.TrimSuffix(s, ".0")
}

func groupThousands(s string) string {
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// fmtCostExact renders a cost with at most six decimals and no padding
// zeros, as the web panel's toLocaleString does.
func fmtCostExact(v float64) string {
	s := strconv.FormatFloat(v, 'f', 6, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "" || s == "-" {
		return "0"
	}
	return s
}

// costText is the cost cell of a row, with the three states of the ledger:
// priced, partially priced when an unpriced source is included, and
// unpriced.
func costText(cost float64, status string) (text string, partial bool) {
	switch {
	case status == "unpriced" && cost > 0:
		return "$" + fmtCostExact(cost) + "（含 unpriced 源）", true
	case status == "unpriced" || cost == 0:
		return unpricedLabel, false
	default:
		return "$" + fmtCostExact(cost), false
	}
}

// costCellText is the table form of a cost: the short word for unpriced
// data, with the full label as its tooltip.
func costCellText(cost float64, status string) (text, tip string) {
	full, partial := costText(cost, status)
	switch {
	case partial:
		return "$" + fmtCostExact(cost) + "（部分）", full
	case status == "unpriced" || cost == 0:
		return "未定价", unpricedLabel
	default:
		return full, full
	}
}

func fmtRate(rate float64) string {
	return strconv.FormatFloat(rate*100, 'f', 2, 64) + "%"
}

// fmtTimestamp renders a ledger timestamp (RFC 3339, UTC) in local time,
// as the web panel does.
func fmtTimestamp(iso string) string {
	if strings.TrimSpace(iso) == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339Nano, iso)
	if err != nil {
		t, err = time.Parse(time.RFC3339, iso)
	}
	if err != nil {
		return iso
	}
	return t.Local().Format("2006-01-02 15:04:05")
}

func fmtClock(t time.Time) string {
	return t.Local().Format("15:04:05")
}

func dateStr(t time.Time) string {
	return t.Local().Format("2006-01-02")
}

func fmtCount(v int) string {
	return groupThousands(strconv.Itoa(v))
}

func fmtFloat(v float64) string {
	return groupThousands(strconv.FormatFloat(math.Round(v), 'f', 0, 64))
}

func shortPath(p string) string {
	if p == "" {
		return "—"
	}
	parts := strings.Split(strings.TrimRight(p, "/"), "/")
	if len(parts) > 2 {
		return "…/" + parts[len(parts)-1]
	}
	return p
}
