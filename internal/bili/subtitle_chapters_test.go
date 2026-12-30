package bili

import (
	"testing"
	"time"
)

func TestExtractDescChaptersAndActiveIndex(t *testing.T) {
	desc := `本期视频带大家完整拆解项目架构：
00:00 开场介绍
01:30 - 核心原理
05:45：实测对比
1:02:10 总结与展望
欢迎一键三连！`

	chaps := ExtractDescChapters(desc, 70*time.Minute)
	if len(chaps) != 4 {
		t.Fatalf("ExtractDescChapters len = %d, want 4: %+v", len(chaps), chaps)
	}
	want := []struct {
		from  time.Duration
		to    time.Duration
		title string
	}{
		{0, 90 * time.Second, "开场介绍"},
		{90 * time.Second, 345 * time.Second, "核心原理"},
		{345 * time.Second, 3730 * time.Second, "实测对比"},
		{3730 * time.Second, 70 * time.Minute, "总结与展望"},
	}
	for i, w := range want {
		got := chaps[i]
		if got.From != w.from || got.To != w.to || got.Title != w.title {
			t.Fatalf("chap[%d] = %+v, want %+v", i, got, w)
		}
	}

	if idx := ActiveChapterIndex(chaps, 0); idx != 0 {
		t.Fatalf("ActiveChapterIndex(0) = %d, want 0", idx)
	}
	if idx := ActiveChapterIndex(chaps, 100*time.Second); idx != 1 {
		t.Fatalf("ActiveChapterIndex(100s) = %d, want 1", idx)
	}
	if idx := ActiveChapterIndex(chaps, 3735*time.Second); idx != 3 {
		t.Fatalf("ActiveChapterIndex(3735s) = %d, want 3", idx)
	}

	// Single timestamp in description is ignored.
	if single := ExtractDescChapters("01:20 只有一个时间点", 5*time.Minute); len(single) != 0 {
		t.Fatalf("single timestamp returned %+v, want empty", single)
	}
}
