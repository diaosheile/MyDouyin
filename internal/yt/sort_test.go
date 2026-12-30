package yt

import (
	"testing"
	"time"
)

func TestParseViewCount(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"50万次观看", 500_000},
		{"1.2万次观看", 12_000},
		{"3.5亿次观看", 350_000_000},
		{"1,234,567 次观看", 1_234_567},
		{"2.5 萬次觀看", 25_000},
		{"3.4万 人正在观看", 34_000},
		{"1.2M views", 1_200_000},
		{"450K views", 450_000},
		{"2.1B views", 2_100_000_000},
		{"987 views", 987},
		{"12万 回視聴", 120_000},
		{"无观看次数", 0},
		{"No views", 0},
		{"", -1},
		{"LIVE", -1},
	}
	for _, tc := range cases {
		if got := ParseViewCount(tc.in); got != tc.want {
			t.Errorf("ParseViewCount(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestParsePublishAge(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		raw    string
		isLive bool
		wantOK bool
		want   time.Duration
	}{
		{"", true, true, 0},
		{"正在直播", false, true, 0},
		{"刚刚", false, true, time.Second},
		{"30秒前", false, true, 30 * time.Second},
		{"5分钟前", false, true, 5 * time.Minute},
		{"2小时前", false, true, 2 * time.Hour},
		{"3天前", false, true, 3 * 24 * time.Hour},
		{"2周前", false, true, 14 * 24 * time.Hour},
		{"4个月前", false, true, 120 * 24 * time.Hour},
		{"1年前", false, true, 365 * 24 * time.Hour},
		{"Streamed 3 hours ago", false, true, 3 * time.Hour},
		{"12 minutes ago", false, true, 12 * time.Minute},
		{"5 days ago", false, true, 5 * 24 * time.Hour},
		{"2 weeks ago", false, true, 14 * 24 * time.Hour},
		{"6 months ago", false, true, 180 * 24 * time.Hour},
		{"2 years ago", false, true, 730 * 24 * time.Hour},
		{"2026年12月8日", false, true, 36 * time.Hour},
		{"Premiered Dec 7, 2026", false, true, 60 * time.Hour},
		{"", false, false, 0},
		{"unknown text", false, false, 0},
	}
	for _, tc := range cases {
		got, ok := ParsePublishAge(tc.raw, tc.isLive, now)
		if ok != tc.wantOK || got != tc.want {
			t.Errorf("ParsePublishAge(%q, live=%v) = (%v, %v), want (%v, %v)", tc.raw, tc.isLive, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestSortVideosHotAndTime(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	items := []Video{
		{ID: "old_viral", Title: "Old Viral", ViewText: "2.5M views", PublishText: "2年前"},
		{ID: "new_small", Title: "New Small", ViewText: "1,200 次观看", PublishText: "3小时前"},
		{ID: "mid_hot", Title: "Mid Hot", ViewText: "80万次观看", PublishText: "5天前"},
		{ID: "live_now", Title: "Live Now", ViewText: "1.5万 人正在观看", IsLive: true},
		{ID: "short_no_time", Title: "Short", ViewText: "30万次观看", IsShort: true},
	}

	hot := SortVideos(items, SearchSortHot, now)
	wantHot := []string{"old_viral", "mid_hot", "short_no_time", "live_now", "new_small"}
	for i, id := range wantHot {
		if hot[i].ID != id {
			t.Fatalf("hot[%d] = %s, want %s (full=%v)", i, hot[i].ID, id, hot)
		}
	}

	recent := SortVideos(items, SearchSortTime, now)
	wantTime := []string{"live_now", "new_small", "mid_hot", "old_viral", "short_no_time"}
	for i, id := range wantTime {
		if recent[i].ID != id {
			t.Fatalf("time[%d] = %s, want %s (full=%v)", i, recent[i].ID, id, recent)
		}
	}

	// Original slice must remain in relevance order.
	if items[0].ID != "old_viral" || items[1].ID != "new_small" {
		t.Fatalf("SortVideos mutated input slice: %+v", items)
	}
}
