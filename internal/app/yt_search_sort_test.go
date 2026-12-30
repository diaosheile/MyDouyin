package app

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"

	"douyin/internal/yt"
)

func TestYouTubeSearchSortSwitchWithoutReSearching(t *testing.T) {
	t.Parallel()
	var searchCalls atomic.Int32
	svc := &stubYTService{
		searchFn: func(_ context.Context, query, cont string) (yt.FeedPage, error) {
			searchCalls.Add(1)
			return yt.FeedPage{
				Items: []yt.Video{
					{ID: "vidA", Title: "默认第一-最老最火", Author: "作者A", ViewText: "320万次观看", PublishText: "2年前"},
					{ID: "vidB", Title: "默认第二-最新小众", Author: "作者B", ViewText: "800次观看", PublishText: "2小时前"},
					{ID: "vidC", Title: "默认第三-次火次新", Author: "作者C", ViewText: "50万次观看", PublishText: "3天前"},
				},
			}, nil
		},
	}
	a := withRoots(&app{
		pages:        []*page{stub("推荐", 1)},
		posted:       make(chan func(), 64),
		settingsFile: filepath.Join(t.TempDir(), "settings.json"),
		volume:       1,
		newYTService: func(yt.Config) yt.Service { return svc },
	})
	tt := ui.NewTester(a.view, 1280, 820)
	a.switchMode(modeYouTube)
	tt.Frame()
	a.ytSearch("golang")
	waitUntil(t, a, tt, "search results loaded", func() bool {
		return tt.HasText("默认第一-最老最火") && tt.HasText("默认第二-最新小众") && tt.HasText("默认第三-次火次新")
	})
	if got := searchCalls.Load(); got != 1 {
		t.Fatalf("initial search calls = %d, want 1", got)
	}

	cardX := func(title string) float32 {
		t.Helper()
		r, ok := tt.Find(title)
		if !ok {
			t.Fatalf("card %q not found; texts=%q", title, tt.Texts())
		}
		return r.X
	}

	// Default order: vidA < vidB < vidC horizontally on row 0.
	if !(cardX("默认第一-最老最火") < cardX("默认第二-最新小众") && cardX("默认第二-最新小众") < cardX("默认第三-次火次新")) {
		t.Fatalf("default order wrong: A=%v B=%v C=%v", cardX("默认第一-最老最火"), cardX("默认第二-最新小众"), cardX("默认第三-次火次新"))
	}

	// Switch to 热度 (popularity descending): vidA (320万) -> vidC (50万) -> vidB (800).
	if err := tt.Click("按热度排序"); err != nil {
		t.Fatalf("Click(按热度排序): %v", err)
	}
	tt.Frame()
	if !(cardX("默认第一-最老最火") < cardX("默认第三-次火次新") && cardX("默认第三-次火次新") < cardX("默认第二-最新小众")) {
		t.Fatalf("hot order wrong: A=%v C=%v B=%v", cardX("默认第一-最老最火"), cardX("默认第三-次火次新"), cardX("默认第二-最新小众"))
	}

	// Switch to 时间 (newest first): vidB (2小时前) -> vidC (3天前) -> vidA (2年前).
	if err := tt.Click("按时间排序"); err != nil {
		t.Fatalf("Click(按时间排序): %v", err)
	}
	tt.Frame()
	if !(cardX("默认第二-最新小众") < cardX("默认第三-次火次新") && cardX("默认第三-次火次新") < cardX("默认第一-最老最火")) {
		t.Fatalf("time order wrong: B=%v C=%v A=%v", cardX("默认第二-最新小众"), cardX("默认第三-次火次新"), cardX("默认第一-最老最火"))
	}

	// Freely switch back to 热度 and then 综合 — still ZERO extra search requests!
	if err := tt.Click("按热度排序"); err != nil {
		t.Fatalf("second Click(按热度排序): %v", err)
	}
	tt.Frame()
	if !(cardX("默认第一-最老最火") < cardX("默认第三-次火次新") && cardX("默认第三-次火次新") < cardX("默认第二-最新小众")) {
		t.Fatalf("re-hot order wrong: A=%v C=%v B=%v", cardX("默认第一-最老最火"), cardX("默认第三-次火次新"), cardX("默认第二-最新小众"))
	}

	if err := tt.Click("综合排序"); err != nil {
		t.Fatalf("Click(综合排序): %v", err)
	}
	tt.Frame()
	if !(cardX("默认第一-最老最火") < cardX("默认第二-最新小众") && cardX("默认第二-最新小众") < cardX("默认第三-次火次新")) {
		t.Fatalf("restored default order wrong: A=%v B=%v C=%v", cardX("默认第一-最老最火"), cardX("默认第二-最新小众"), cardX("默认第三-次火次新"))
	}

	if got := searchCalls.Load(); got != 1 {
		t.Fatalf("switching sort modes triggered re-search: searchCalls = %d, want 1", got)
	}
}
