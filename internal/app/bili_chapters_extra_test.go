package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"douyin/internal/bili"
)

func TestBiliVideoChaptersDrawerControlsFallbackAndSplit(t *testing.T) {
	t.Parallel()
	svc := &stubBiliService{}
	a, tt := newBiliPlayingApp(t, svc)
	bp := a.bili.player
	fp := &fakeHGVideoPlayer{playing: true, dur: 5 * time.Minute}
	bp.pl.vp = fp
	bp.chapters = []bili.Chapter{
		{From: 0, To: 30 * time.Second, Title: "片头开场"},
		{From: 30 * time.Second, To: 2 * time.Minute, Title: "核心演示"},
		{From: 2 * time.Minute, To: 5 * time.Minute, Title: "总结点评"},
	}
	bp.video.Duration = 5 * time.Minute
	bp.detail.Video.Duration = 5 * time.Minute
	bp.drawerOpen = true
	bp.drawerInit = true
	tt.SetSize(1440, 900)
	tt.Frame()
	tt.Frame()

	// 1. Sidebar drawer exposes "章节 3" tab and clicking a chapter seeks directly.
	if err := tt.Click("章节 3"); err != nil {
		t.Fatalf("Click(章节 3): %v; texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("片头开场") || !tt.HasText("核心演示") || !tt.HasText("总结点评") {
		t.Fatalf("chapters drawer missing entries: %q", tt.Texts())
	}
	if err := tt.Click("核心演示"); err != nil {
		t.Fatalf("Click(核心演示) in drawer: %v", err)
	}
	tt.Frame()
	fp.mu.Lock()
	seeks := append([]time.Duration(nil), fp.seeks...)
	fp.mu.Unlock()
	if len(seeks) != 1 || seeks[0] != 30*time.Second {
		t.Fatalf("expected seek to 30s, got seeks=%v", seeks)
	}

	// 2. Player control bar shows current chapter pill and opens quick-jump menu.
	bp.paused = true // pin player HUD controls visible
	tt.Frame()
	if err := tt.Click("章节要点"); err != nil {
		t.Fatalf("Click(章节要点): %v; texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if !bp.chaptersOpen {
		t.Fatal("clicking 章节要点 did not open chapter menu")
	}
	bp.chaptersOpen = false

	// 3. Description fallback works when official view_points chapters are empty.
	bp.chapters = nil
	bp.detail.Video.Desc = "00:00 第一节简介\n01:00 第二节深入\n03:00 第三节尾声"
	bp.descChaptersFor = ""
	tt.Frame()
	if got := bp.effectiveChapters(); len(got) != 3 || got[1].Title != "第二节深入" {
		t.Fatalf("effectiveChapters fallback = %+v", got)
	}
	if !tt.HasText("第二节深入") {
		t.Fatalf("fallback chapter missing in drawer: %q", tt.Texts())
	}
	if _, ok := tt.Find("章节要点"); !ok {
		t.Fatalf("fallback chapters should also enable 章节要点 pill: %q", tt.Texts())
	}

	// 4. Detached secondary window shows both drawer 章节 tab and split bar 章节 menu.
	a.openSplitWindow(modeBili)
	secT := ui.NewTester(a.splitWindowView, 1024, 640)
	secT.Frame()
	if !secT.HasText("章节") {
		t.Fatalf("detached secondary window missing 章节 UI: %q", secT.Texts())
	}
	if _, ok := secT.Access("副栏章节"); !ok {
		t.Fatalf("detached split bar missing 副栏章节 button: %q", secT.Texts())
	}
}
