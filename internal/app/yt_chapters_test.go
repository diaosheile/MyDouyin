package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"douyin/internal/yt"
)

func TestYTVideoChaptersMenuDrawerAndSplit(t *testing.T) {
	t.Parallel()
	svc := &stubYTService{}
	a := withRoots(&app{
		pages:        []*page{stub("推荐", 1)},
		posted:       make(chan func(), 64),
		settingsFile: filepath.Join(t.TempDir(), "settings.json"),
		volume:       1,
		newYTService: func(yt.Config) yt.Service { return svc },
	})
	tt := ui.NewTester(a.view, 1440, 900)
	a.switchMode(modeYouTube)
	y := a.ensureYT()

	fp := &fakeHGVideoPlayer{playing: true, dur: 6 * time.Minute}
	yp := &ytPlayer{
		video: yt.Video{ID: "chapVid0001", Title: "YouTube 章节演示", DurationSec: 360},
		detail: yt.VideoDetail{
			Video: yt.Video{ID: "chapVid0001", Title: "YouTube 章节演示", DurationSec: 360},
			Chapters: []yt.Chapter{
				{Title: "开场白", StartSec: 0},
				{Title: "架构剖析", StartSec: 90},
				{Title: "性能总结", StartSec: 240},
			},
		},
		drawerOpen: true,
		drawerInit: true,
		drawerTab:  ytDrawerTabChapters,
		paused:     true, // pin HUD controls visible
	}
	yp.pl.vp = fp
	y.player = yp
	y.stack = append(y.stack, &ytPage{kind: ytPagePlayer, title: yp.video.Title, video: yp.video})
	tt.Frame()
	tt.Frame()

	// 1. Sidebar drawer shows "章节 3" and clicking a chapter seeks to its timestamp.
	if !tt.HasText("章节 3") || !tt.HasText("架构剖析") || !tt.HasText("1:30 - 4:00") {
		t.Fatalf("YT chapters drawer missing entries/range: %q", tt.Texts())
	}
	if err := tt.Click("架构剖析"); err != nil {
		t.Fatalf("Click(架构剖析) in drawer: %v", err)
	}
	tt.Frame()
	fp.mu.Lock()
	seeks := append([]time.Duration(nil), fp.seeks...)
	fp.mu.Unlock()
	if len(seeks) != 1 || seeks[0] != 90*time.Second {
		t.Fatalf("drawer chapter seek = %v, want [1m30s]", seeks)
	}

	// 2. Control bar current chapter pill opens quick-jump popover and jumps on click.
	if err := tt.Click("视频章节"); err != nil {
		t.Fatalf("Click(视频章节): %v; texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if !yp.chapterOpen || !tt.HasText("章节（3）") {
		t.Fatalf("chapter popover failed to open: open=%v texts=%q", yp.chapterOpen, tt.Texts())
	}
	yp.chapterOpen = false

	// 3. Detached secondary window shows both 章节 drawer tab and 副栏章节 button.
	a.openSplitWindow(modeYouTube)
	secT := ui.NewTester(a.splitWindowView, 1024, 640)
	secT.Frame()
	if !secT.HasText("章节 3") {
		t.Fatalf("detached YT window missing 章节 3 drawer tab: %q", secT.Texts())
	}
	if _, ok := secT.Access("副栏章节"); !ok {
		t.Fatalf("detached YT split bar missing 副栏章节 button: %q", secT.Texts())
	}
}
