package app

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"douyin/internal/bili"
)

func TestBiliSearchSortSwitchWithoutReSearching(t *testing.T) {
	t.Parallel()
	var searchCalls atomic.Int32
	now := time.Now()
	svc := &stubBiliService{
		searchFn: func(_ context.Context, keyword string, page int) ([]bili.Video, bool, error) {
			searchCalls.Add(1)
			return []bili.Video{
				{
					AID: 1, BVID: "BV1a00000001", Title: "B站默认一-最老最火",
					Owner:   bili.Author{MID: 1, Name: "UP甲"},
					Stat:    bili.Stat{View: 2_500_000, Like: 80_000},
					PubDate: now.Add(-400 * 24 * time.Hour),
				},
				{
					AID: 2, BVID: "BV1b00000002", Title: "B站默认二-最新小众",
					Owner:   bili.Author{MID: 2, Name: "UP乙"},
					Stat:    bili.Stat{View: 1_500, Like: 90},
					PubDate: now.Add(-2 * time.Hour),
				},
				{
					AID: 3, BVID: "BV1c00000003", Title: "B站默认三-次火次新",
					Owner:   bili.Author{MID: 3, Name: "UP丙"},
					Stat:    bili.Stat{View: 480_000, Like: 12_000},
					PubDate: now.Add(-48 * time.Hour),
				},
			}, false, nil
		},
	}

	a, tt, _ := newBiliTestApp(t, svc)
	tt.SetSize(1440, 900)
	a.switchMode(modeBili)
	tt.Frame()
	a.biliSearch("Go语言")
	waitUntil(t, a, tt, "bili search results loaded", func() bool {
		return tt.HasText("B站默认一-最老最火") && tt.HasText("B站默认二-最新小众") && tt.HasText("B站默认三-次火次新")
	})
	if got := searchCalls.Load(); got != 1 {
		t.Fatalf("initial bili search calls = %d, want 1", got)
	}

	cardX := func(title string) float32 {
		t.Helper()
		r, ok := tt.Find(title)
		if !ok {
			t.Fatalf("card %q not found; texts=%q", title, tt.Texts())
		}
		return r.X
	}

	// Default order: A < B < C.
	if !(cardX("B站默认一-最老最火") < cardX("B站默认二-最新小众") && cardX("B站默认二-最新小众") < cardX("B站默认三-次火次新")) {
		t.Fatalf("default order wrong: A=%v B=%v C=%v", cardX("B站默认一-最老最火"), cardX("B站默认二-最新小众"), cardX("B站默认三-次火次新"))
	}

	// Switch to 热度: A (250万) -> C (48万) -> B (1500).
	if err := tt.Click("按热度排序"); err != nil {
		t.Fatalf("Click(按热度排序): %v", err)
	}
	tt.Frame()
	if !(cardX("B站默认一-最老最火") < cardX("B站默认三-次火次新") && cardX("B站默认三-次火次新") < cardX("B站默认二-最新小众")) {
		t.Fatalf("hot order wrong: A=%v C=%v B=%v", cardX("B站默认一-最老最火"), cardX("B站默认三-次火次新"), cardX("B站默认二-最新小众"))
	}

	// Switch to 时间: B (2小时前) -> C (2天前) -> A (400天前).
	if err := tt.Click("按时间排序"); err != nil {
		t.Fatalf("Click(按时间排序): %v", err)
	}
	tt.Frame()
	if !(cardX("B站默认二-最新小众") < cardX("B站默认三-次火次新") && cardX("B站默认三-次火次新") < cardX("B站默认一-最老最火")) {
		t.Fatalf("time order wrong: B=%v C=%v A=%v", cardX("B站默认二-最新小众"), cardX("B站默认三-次火次新"), cardX("B站默认一-最老最火"))
	}

	// Switch back to 热度 and then 综合 — still ZERO extra search calls.
	if err := tt.Click("按热度排序"); err != nil {
		t.Fatalf("second Click(按热度排序): %v", err)
	}
	tt.Frame()
	if !(cardX("B站默认一-最老最火") < cardX("B站默认三-次火次新") && cardX("B站默认三-次火次新") < cardX("B站默认二-最新小众")) {
		t.Fatalf("re-hot order wrong: A=%v C=%v B=%v", cardX("B站默认一-最老最火"), cardX("B站默认三-次火次新"), cardX("B站默认二-最新小众"))
	}

	if err := tt.Click("综合排序"); err != nil {
		t.Fatalf("Click(综合排序): %v", err)
	}
	tt.Frame()
	if !(cardX("B站默认一-最老最火") < cardX("B站默认二-最新小众") && cardX("B站默认二-最新小众") < cardX("B站默认三-次火次新")) {
		t.Fatalf("restored default order wrong: A=%v B=%v C=%v", cardX("B站默认一-最老最火"), cardX("B站默认二-最新小众"), cardX("B站默认三-次火次新"))
	}

	if got := searchCalls.Load(); got != 1 {
		t.Fatalf("switching bili sort modes triggered re-search: searchCalls = %d, want 1", got)
	}
}
