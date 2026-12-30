package yt

import "testing"

func TestParseChaptersThumbnailsSortingAndDescFallback(t *testing.T) {
	// 1. Official initData chapters arrive unsorted and include thumbnails.
	initData := map[string]any{
		"a": map[string]any{
			"chapterRenderer": map[string]any{
				"title":                map[string]any{"simpleText": "Conclusion"},
				"timeRangeStartMillis": 300000,
				"thumbnail": map[string]any{
					"thumbnails": []any{map[string]any{"url": "https://i.ytimg.com/ch3.jpg", "width": 320}},
				},
			},
		},
		"b": map[string]any{
			"chapterRenderer": map[string]any{
				"title":                map[string]any{"simpleText": "Intro"},
				"timeRangeStartMillis": 0,
				"thumbnail": map[string]any{
					"thumbnails": []any{map[string]any{"url": "https://i.ytimg.com/ch1.jpg", "width": 320}},
				},
			},
		},
		"c": map[string]any{
			"macroMarkersListItemRenderer": map[string]any{
				"title":           map[string]any{"simpleText": "Deep Dive"},
				"timeDescription": map[string]any{"simpleText": "01:30"},
				"thumbnail": map[string]any{
					"thumbnails": []any{map[string]any{"url": "https://i.ytimg.com/ch2.jpg", "width": 320}},
				},
			},
		},
	}
	chaps := parseChapters(initData, "")
	if len(chaps) != 3 {
		t.Fatalf("parseChapters(initData) len = %d, want 3: %+v", len(chaps), chaps)
	}
	if chaps[0].Title != "Intro" || chaps[0].StartSec != 0 || chaps[0].Thumb != "https://i.ytimg.com/ch1.jpg" {
		t.Fatalf("chaps[0] = %+v", chaps[0])
	}
	if chaps[1].Title != "Deep Dive" || chaps[1].StartSec != 90 || chaps[1].Thumb != "https://i.ytimg.com/ch2.jpg" {
		t.Fatalf("chaps[1] = %+v", chaps[1])
	}
	if chaps[2].Title != "Conclusion" || chaps[2].StartSec != 300 || chaps[2].Thumb != "https://i.ytimg.com/ch3.jpg" {
		t.Fatalf("chaps[2] = %+v", chaps[2])
	}

	// 2. Description fallback handles >= 2 chapters, brackets, and full-width colons.
	desc := "Timeline:\n[00:00] 开场\n02：15 - 实战演示\n"
	fb := parseChapters(nil, desc)
	if len(fb) != 2 || fb[0].Title != "开场" || fb[0].StartSec != 0 || fb[1].Title != "实战演示" || fb[1].StartSec != 135 {
		t.Fatalf("parseChapters(desc) = %+v", fb)
	}
}
