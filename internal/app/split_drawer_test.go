package app

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"douyin/internal/bili"
	livepkg "douyin/internal/live"
)

func TestSplitSideImmersiveDrawerForBiliVideoAndLive(t *testing.T) {
	t.Parallel()
	svc := &stubBiliService{}
	a, mainT := newBiliPlayingApp(t, svc)
	svc.detailFn = func(_ context.Context, bvid string) (bili.VideoDetail, error) {
		v := bili.Video{
			AID: 700, BVID: bvid, CID: 7001,
			Title:    "分屏沉浸演示视频",
			Desc:     "这是分屏右侧详情简介内容",
			Duration: 5 * time.Minute,
			Owner:    bili.Author{MID: 42, Name: "南安评测"},
			Stat:     bili.Stat{View: 12000, Danmaku: 23, Like: 722, Coin: 699, Favorite: 1157},
		}
		return bili.VideoDetail{
			Video: v,
			Pages: []bili.Page{{CID: 7001, Index: 1, Duration: 5 * time.Minute}},
			Tags:  []string{"开源", "工具"},
		}, nil
	}
	a.biliLoadDetail(a.bili.player)
	waitUntil(t, a, mainT, "detail loaded", func() bool {
		return a.bili.player != nil && a.bili.player.video.Owner.Name == "南安评测"
	})

	// 1. In-window split at 1100px (sideW = 550 < 760): drawer starts collapsed,
	// and clicking 展开副栏侧栏 opens it as an overlay without breaking playback.
	a.splitOpen()
	mainT.Frame()
	if !a.split.on || a.split.side != modeBili {
		t.Fatalf("splitOpen: on=%v side=%v", a.split.on, a.split.side)
	}
	if a.split.drawerOpen {
		t.Fatal("expected side drawer collapsed by default at narrow 550px split width")
	}
	if err := mainT.Click("展开副栏侧栏"); err != nil {
		t.Fatalf("Click(展开副栏侧栏): %v; texts=%q", err, mainT.Texts())
	}
	mainT.Frame()
	if !a.split.drawerOpen {
		t.Fatal("clicking 展开副栏侧栏 did not open side drawer")
	}
	if !mainT.HasText("详情") || !mainT.HasText("弹幕") {
		t.Fatalf("bili side drawer missing immersive tabs: %q", mainT.Texts())
	}
	// Clicking × inside biliDrawer syncs back to a.split.drawerOpen = false.
	if err := mainT.Click("收起侧栏"); err != nil {
		t.Fatalf("Click(收起侧栏): %v", err)
	}
	mainT.Frame()
	if a.split.drawerOpen {
		t.Fatal("clicking drawer close button did not close a.split.drawerOpen")
	}

	// 2. Detach into secondary window (1024x640 >= 760): immersive drawer auto-opens
	// beside the video alongside the glued danmaku send bar.
	a.detachSplitWindow()
	secT := ui.NewTester(a.splitWindowView, 1024, 640)
	mainT.Frame()
	secT.Frame()
	if !a.split.drawerOpen {
		t.Fatal("expected side drawer auto-opened in 1024px detached secondary window")
	}
	if !secT.HasText("详情") {
		t.Fatalf("detached Bili video missing 详情 tab: %q", secT.Texts())
	}
	if _, ok := secT.Access("弹幕输入框"); !ok {
		t.Fatalf("detached Bili video missing glued danmaku input bar: %q", secT.Texts())
	}
	if err := secT.Click("详情"); err != nil {
		t.Fatalf("Click(详情) in detached drawer: %v", err)
	}
	secT.Frame()
	if !secT.HasText("南安评测") || !secT.HasText("开源") {
		t.Fatalf("detached Bili 详情 tab missing author/tags: %q", secT.Texts())
	}

	// C shortcut toggles the side drawer in secondary window.
	secT.Key(0, ui.KeyC)
	secT.Frame()
	if a.split.drawerOpen {
		t.Fatal("KeyC did not close side drawer in secondary window")
	}
	secT.Key(0, ui.KeyC)
	secT.Frame()
	if !a.split.drawerOpen {
		t.Fatal("second KeyC did not reopen side drawer in secondary window")
	}

	// Fullscreen secondary window hides the top split header for edge-to-edge playback
	// while keeping the immersive right drawer and exit-fullscreen button reachable.
	secT.Key(0, ui.KeyF)
	secT.Frame()
	if !a.splitWinFullScreen() {
		t.Fatal("KeyF did not enter secondary window fullscreen")
	}
	if _, ok := secT.Access("收回分屏"); ok {
		t.Fatal("detached fullscreen should hide top split header bar")
	}
	if _, ok := secT.Access("退出全屏"); !ok {
		t.Fatal("detached fullscreen should expose exit-fullscreen button in bottom controls")
	}
	if !secT.HasText("详情") {
		t.Fatal("detached fullscreen should keep immersive right drawer visible")
	}
	secT.Key(0, ui.KeyEscape)
	secT.Frame()

	// 3. Switch Bili side session to a live room: live interaction drawer auto-renders
	// with anchor card, live chat messages, and live danmaku composer.
	a.bili.stack = append(a.bili.stack, &biliPage{
		kind: biliPageLive,
		live: bili.LiveRoom{RoomID: 888, UID: 99, UName: "测试主播", Title: "深夜写代码直播", Online: 5200},
	})
	a.bili.live = &biliLivePlayer{
		room:      bili.LiveRoom{RoomID: 888, UID: 99, UName: "测试主播", Title: "深夜写代码直播", Online: 5200},
		startedAt: time.Now(),
		wsOnline:  true,
		messages: []liveChatItem{
			{Key: 1, User: "观众A", Text: "主播666"},
		},
	}
	a.bili.live.pl.vp = &fakeLiveVideoPlayer{playing: true}
	secT.Frame()
	if !secT.HasText("测试主播") || !secT.HasText("观众A：主播666") {
		t.Fatalf("detached Bili live drawer missing anchor or chat message: %q", secT.Texts())
	}
	if _, ok := secT.Access("直播弹幕输入框"); !ok {
		t.Fatalf("detached Bili live drawer missing live danmaku composer: %q", secT.Texts())
	}
	if err := secT.Click("收起互动栏"); err != nil {
		t.Fatalf("Click(收起互动栏) in detached Bili live drawer: %v", err)
	}
	secT.Frame()
	if a.split.drawerOpen {
		t.Fatal("closing Bili live drawer did not update a.split.drawerOpen")
	}
}

func TestSplitSideImmersiveDrawerForMyLive(t *testing.T) {
	t.Parallel()
	a := withRoots(&app{
		pages:  []*page{stub("推荐", 1)},
		posted: make(chan func(), 64),
		volume: 0.8,
	})
	liveSvc := &splitWinTestLiveService{}
	a.switchMode(modeLive)
	l := a.ensureLive()
	l.svc = liveSvc
	l.cells[0] = &liveCell{
		idx:      0,
		platform: livepkg.PlatformHuya,
		roomID:   "660000",
		anchor:   "姿态",
		title:    "虎牙二路解说",
		wsOnline: true,
		messages: []liveChatItem{
			{Key: 1, User: "弹幕君", Text: "这波操作太秀了"},
		},
	}
	l.cells[0].pl.vp = &fakeLiveVideoPlayer{playing: true}

	a.openSplitWindow(modeLive)
	secT := ui.NewTester(a.splitWindowView, 1024, 640)
	secT.Frame()

	if !a.split.drawerOpen {
		t.Fatal("expected MyLive secondary window to auto-open live chat drawer")
	}
	if !secT.HasText("姿态") || !secT.HasText("弹幕君：这波操作太秀了") {
		t.Fatalf("MyLive side drawer missing anchor or chat message: %q", secT.Texts())
	}
	if err := secT.Click("收起互动栏"); err != nil {
		t.Fatalf("Click(收起互动栏) in MyLive side drawer: %v", err)
	}
	secT.Frame()
	if a.split.drawerOpen {
		t.Fatal("closing MyLive side drawer did not set a.split.drawerOpen = false")
	}
}

func TestBiliLiveImmersiveWatchLayout(t *testing.T) {
	t.Parallel()
	a, tt := newBiliPlayingApp(t, &stubBiliService{})
	a.biliWatchLayout = "immersive"
	a.bili.stack = append(a.bili.stack, &biliPage{
		kind: biliPageLive,
		live: bili.LiveRoom{RoomID: 999, UID: 88, UName: "沉浸主播", Title: "全高直播间", Online: 1800},
	})
	a.bili.live = &biliLivePlayer{
		room:       bili.LiveRoom{RoomID: 999, UID: 88, UName: "沉浸主播", Title: "全高直播间", Online: 1800},
		startedAt:  time.Now(),
		wsOnline:   true,
		drawerOpen: true,
		drawerInit: true,
		messages:   []liveChatItem{{Key: 1, User: "路人甲", Text: "沉浸直播很舒服"}},
	}
	a.bili.live.pl.vp = &fakeLiveVideoPlayer{playing: true}
	tt.SetSize(1440, 900)
	tt.Frame()
	tt.Frame()

	if _, ok := tt.Access("首页"); ok {
		t.Fatal("expected left dock hidden in Bili live immersive watch mode")
	}
	if !tt.HasText("沉浸主播") || !tt.HasText("路人甲：沉浸直播很舒服") {
		t.Fatalf("immersive Bili live missing anchor card or chat: %q", tt.Texts())
	}
	if err := tt.Click("收起互动栏"); err != nil {
		t.Fatalf("Click(收起互动栏): %v", err)
	}
	tt.Frame()
	if a.bili.live.drawerOpen {
		t.Fatal("clicking 收起互动栏 did not close Bili live drawer")
	}
}
