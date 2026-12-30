package yt

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// SearchSort orders already-loaded YouTube search results locally without
// re-querying InnerTube.
type SearchSort uint8

const (
	SearchSortDefault SearchSort = iota // YouTube relevance order
	SearchSortHot                       // Popularity (view / watching count descending)
	SearchSortTime                      // Recency (publish time newest first)
)

var (
	viewNumRe     = regexp.MustCompile(`(\d[\d,]*(?:\.\d+)?)\s*([亿億万萬千만]|[bBmMkK]\b|[bBmMkK](?:\s|$))?`)
	relAgeZHRe    = regexp.MustCompile(`(\d+)\s*(秒|分钟|分鐘|小时|小時|天|日|周|週|星期|个月|個月|月|年)\s*前`)
	relAgeENRe    = regexp.MustCompile(`(?i)\b(\d+)\s*(seconds?|secs?|s|minutes?|mins?|m|hours?|hrs?|h|days?|d|weeks?|wks?|w|months?|mos?|mo|years?|yrs?|y)\s+ago\b`)
	absDateZHRe   = regexp.MustCompile(`(\d{4})\s*年\s*(\d{1,2})\s*月\s*(\d{1,2})\s*日`)
	absDateDashRe = regexp.MustCompile(`\b(\d{4})[-/](\d{1,2})[-/](\d{1,2})\b`)
)

// ParseViewCount parses YouTube view or concurrent-viewer text (Simplified /
// Traditional Chinese, English, Japanese, Korean) into an approximate integer
// count. Returns -1 when no numeric count is present.
func ParseViewCount(raw string) int64 {
	s := strings.TrimSpace(raw)
	if s == "" {
		return -1
	}
	low := strings.ToLower(s)
	if strings.Contains(low, "no view") || strings.Contains(s, "无观看") || strings.Contains(s, "尚无观看") || strings.Contains(s, "無觀看") || strings.Contains(s, "尚無觀看") {
		return 0
	}
	// Normalize full-width commas and non-breaking spaces.
	norm := strings.NewReplacer("，", ",", "\u00a0", " ", "\u202f", " ").Replace(s)
	m := viewNumRe.FindStringSubmatch(norm)
	if len(m) < 2 {
		return -1
	}
	numStr := strings.ReplaceAll(m[1], ",", "")
	val, err := strconv.ParseFloat(numStr, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val < 0 {
		return -1
	}
	unit := strings.TrimSpace(m[2])
	mult := 1.0
	switch strings.ToLower(unit) {
	case "亿", "億":
		mult = 1e8
	case "万", "萬", "만":
		mult = 1e4
	case "千":
		mult = 1e3
	case "b":
		mult = 1e9
	case "m":
		mult = 1e6
	case "k":
		mult = 1e3
	}
	return int64(math.Round(val * mult))
}

// EffectiveViewCount returns v's best known view count (>= 0), or -1 if unknown.
func EffectiveViewCount(v Video) int64 {
	if v.ViewCount > 0 {
		return v.ViewCount
	}
	if n := ParseViewCount(v.ViewText); n >= 0 {
		return n
	}
	return -1
}

// ParsePublishAge parses YouTube publish time strings (relative ZH/EN or
// absolute dates) into an approximate age duration relative to now, where
// smaller means newer. Active live streams have age 0. Returns (0, false) when
// publish time cannot be determined.
func ParsePublishAge(raw string, isLive bool, now time.Time) (time.Duration, bool) {
	if isLive {
		return 0, true
	}
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, false
	}
	low := strings.ToLower(s)
	if strings.Contains(s, "正在直播") || strings.Contains(s, "直播中") || low == "live" || strings.Contains(low, "streaming now") {
		return 0, true
	}
	if strings.Contains(s, "刚刚") || strings.Contains(s, "刚才") || strings.Contains(s, "剛剛") || strings.Contains(low, "just now") {
		return time.Second, true
	}

	if m := relAgeZHRe.FindStringSubmatch(s); len(m) == 3 {
		n, err := strconv.ParseInt(m[1], 10, 64)
		if err == nil && n >= 0 {
			return scaleAgeUnit(n, m[2])
		}
	}
	if m := relAgeENRe.FindStringSubmatch(s); len(m) == 3 {
		n, err := strconv.ParseInt(m[1], 10, 64)
		if err == nil && n >= 0 {
			return scaleAgeUnit(n, strings.ToLower(m[2]))
		}
	}

	if now.IsZero() {
		now = time.Now()
	}
	if m := absDateZHRe.FindStringSubmatch(s); len(m) == 4 {
		if t, ok := parseYMD(m[1], m[2], m[3]); ok {
			return max(time.Duration(0), now.Sub(t)), true
		}
	}
	if m := absDateDashRe.FindStringSubmatch(s); len(m) == 4 {
		if t, ok := parseYMD(m[1], m[2], m[3]); ok {
			return max(time.Duration(0), now.Sub(t)), true
		}
	}
	// Strip common English prefixes like "Premiered " / "Streamed live on " before
	// trying standard English date layouts.
	clean := s
	for _, pref := range []string{"Premiered ", "Streamed live on ", "Streamed on ", "Published on "} {
		if idx := strings.Index(clean, pref); idx >= 0 {
			clean = strings.TrimSpace(clean[idx+len(pref):])
		}
	}
	clean = strings.TrimFunc(clean, func(r rune) bool { return unicode.IsSpace(r) || r == '.' })
	for _, layout := range []string{"Jan 2, 2006", "January 2, 2006", "2 Jan 2006", "2 January 2006"} {
		if t, err := time.Parse(layout, clean); err == nil {
			return max(time.Duration(0), now.Sub(t)), true
		}
	}
	return 0, false
}

func scaleAgeUnit(n int64, unit string) (time.Duration, bool) {
	switch unit {
	case "秒", "s", "sec", "secs", "second", "seconds":
		return time.Duration(n) * time.Second, true
	case "分钟", "分鐘", "m", "min", "mins", "minute", "minutes":
		return time.Duration(n) * time.Minute, true
	case "小时", "小時", "h", "hr", "hrs", "hour", "hours":
		return time.Duration(n) * time.Hour, true
	case "天", "日", "d", "day", "days":
		return time.Duration(n) * 24 * time.Hour, true
	case "周", "週", "星期", "w", "wk", "wks", "week", "weeks":
		return time.Duration(n) * 7 * 24 * time.Hour, true
	case "个月", "個月", "月", "mo", "mos", "month", "months":
		return time.Duration(n) * 30 * 24 * time.Hour, true
	case "年", "y", "yr", "yrs", "year", "years":
		return time.Duration(n) * 365 * 24 * time.Hour, true
	default:
		return 0, false
	}
}

func parseYMD(ys, ms, ds string) (time.Time, bool) {
	y, err1 := strconv.Atoi(ys)
	mo, err2 := strconv.Atoi(ms)
	d, err3 := strconv.Atoi(ds)
	if err1 != nil || err2 != nil || err3 != nil || mo < 1 || mo > 12 || d < 1 || d > 31 {
		return time.Time{}, false
	}
	return time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC), true
}

// SortVideos returns a newly ordered copy of items according to mode without
// mutating the input slice. For SearchSortDefault it returns items as-is.
func SortVideos(items []Video, mode SearchSort, now time.Time) []Video {
	if mode == SearchSortDefault || len(items) <= 1 {
		return items
	}
	type keyed struct {
		v     Video
		views int64
		age   time.Duration
		hasAg bool
	}
	arr := make([]keyed, len(items))
	for i, v := range items {
		age, ok := ParsePublishAge(v.PublishText, v.IsLive, now)
		arr[i] = keyed{
			v:     v,
			views: EffectiveViewCount(v),
			age:   age,
			hasAg: ok,
		}
	}
	switch mode {
	case SearchSortHot:
		sort.SliceStable(arr, func(i, j int) bool {
			ai, aj := arr[i].views, arr[j].views
			if (ai >= 0) != (aj >= 0) {
				return ai >= 0
			}
			return ai > aj
		})
	case SearchSortTime:
		sort.SliceStable(arr, func(i, j int) bool {
			if arr[i].hasAg != arr[j].hasAg {
				return arr[i].hasAg
			}
			if !arr[i].hasAg {
				return false
			}
			return arr[i].age < arr[j].age
		})
	}
	out := make([]Video, len(arr))
	for i := range arr {
		out[i] = arr[i].v
	}
	return out
}
