package app

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"

	livepkg "douyin/internal/live"
)

const (
	sideDrawerAutoMinW   float32 = 760
	sideDrawerBesideMinW float32 = 620
	sideDrawerDefaultW   float32 = 328
	sideDrawerMinW       float32 = 240
	sideDrawerMaxW       float32 = 480
)

// sideHasDrawer reports whether the current split side mode has an active
// playable session with an info/interaction drawer.
func (a *app) sideHasDrawer() bool {
	if !a.split.on {
		return false
	}
	switch a.split.side {
	case modeBili:
		if a.bili == nil {
			return false
		}
		if top := a.bili.top(); top != nil && top.kind == biliPageLive && a.bili.live != nil {
			return true
		}
		return a.bili.player != nil
	case modeLive:
		if a.ml == nil {
			return false
		}
		cell := a.ml.cells[a.ml.focusedPlaySlot()]
		return cell != nil && cell.hasRoom()
	case modeYouTube:
		return a.yt != nil && a.yt.player != nil
	case modeHongguo:
		return a.hg != nil && a.hg.player != nil
	case modeRenren:
		return a.rr != nil && a.rr.player != nil
	case modeTVBox:
		return a.tv != nil && a.tv.player != nil
	default:
		if a.split.side.isPlugin() {
			p := a.pluginOfMode(a.split.side)
			return p != nil && p.player != nil
		}
		return false
	}
}

// sideDrawerLabel returns a short contextual label for the side pane's drawer toggle.
func (a *app) sideDrawerLabel() string {
	switch a.split.side {
	case modeBili:
		if a.bili != nil {
			if top := a.bili.top(); top != nil && top.kind == biliPageLive && a.bili.live != nil {
				return "互动"
			}
		}
		return "侧栏"
	case modeLive:
		return "互动"
	case modeTVBox:
		if a.tv != nil && a.tv.player != nil && a.tv.player.live {
			return "频道"
		}
		return "侧栏"
	default:
		return "侧栏"
	}
}

// sideDrawerWidth computes the drawer width for a side pane of width sideW
// and whether it fits beside the video stage (true) or should float over it (false).
func (a *app) sideDrawerWidth(sideW float32) (float32, bool) {
	want := a.split.drawerW
	if want <= 0 {
		want = sideDrawerDefaultW
	}
	if sideW >= sideDrawerBesideMinW {
		w := max(sideDrawerMinW, min(want, sideDrawerMaxW, sideW-340))
		return w, true
	}
	w := max(sideDrawerMinW, min(want, sideDrawerMaxW, sideW-36))
	return w, false
}

// sideDrawerPanel renders the split side pane's right-side info/interaction drawer,
// matching the immersive full-height layout for both videos and live streams.
func (a *app) sideDrawerPanel(c *ui.Context, drawerW float32, floating bool) {
	prevBelow := a.commentsBelow
	a.commentsBelow = false
	defer func() { a.commentsBelow = prevBelow }()

	wrap := ui.Row(c.Key("split-side-drawer")).Width(drawerW).Shrink(0).MinHeight(0).AlignItems(ui.Stretch)
	if floating {
		wrap.Radius(12).Shadow(0, 10, 28, -4, ui.RGBA(0, 0, 0, 0.45))
	} else {
		wrap.Background(pal.bg)
	}
	wrap.Children(func() {
		if !floating {
			ui.Box(c.Key("split-side-drawer-sep")).Width(1).Shrink(0).Background(pal.hairline)
			biliVOD := a.split.side == modeBili && a.bili != nil && a.bili.player != nil &&
				(a.bili.top() == nil || a.bili.top().kind != biliPageLive)
			if !biliVOD {
				sideResizer(c, "split-side-drawer-resizer", "副栏侧栏宽度分隔条", &a.split.drawerW, &a.split.drawerDrag, drawerW, false)
			}
		}
		contentW := drawerW
		if !floating {
			contentW = max(sideDrawerMinW-1, drawerW-1)
		}
		syncClose := func(open *bool, render func()) {
			orig := *open
			*open = true
			render()
			if !*open {
				a.split.drawerOpen = false
			}
			*open = orig
		}
		switch a.split.side {
		case modeBili:
			if a.bili == nil {
				return
			}
			if top := a.bili.top(); top != nil && top.kind == biliPageLive && a.bili.live != nil {
				lp := a.bili.live
				syncClose(&lp.drawerOpen, func() {
					a.biliLiveDrawerWidth(c, a.bili, lp, true, contentW)
				})
				return
			}
			if bp := a.bili.player; bp != nil {
				prevW, prevDrag := a.biliDrawerW, a.biliDrawerDrag
				a.biliDrawerW, a.biliDrawerDrag = a.split.drawerW, a.split.drawerDrag
				syncClose(&bp.drawerOpen, func() {
					a.biliDrawer(c, a.bili, bp, contentW, true)
				})
				a.split.drawerW, a.split.drawerDrag = a.biliDrawerW, a.biliDrawerDrag
				a.biliDrawerW, a.biliDrawerDrag = prevW, prevDrag
			}
		case modeLive:
			a.liveSideChatDrawer(c, contentW)
		case modeYouTube:
			if a.yt != nil && a.yt.player != nil {
				yp := a.yt.player
				syncClose(&yp.drawerOpen, func() {
					a.ytDrawer(c, a.yt, yp, contentW)
				})
			}
		case modeHongguo:
			if a.hg != nil && a.hg.player != nil {
				hp := a.hg.player
				syncClose(&hp.drawerOpen, func() {
					a.hgEpisodeDrawerWithWidth(c, a.hg, hp, contentW)
				})
			}
		case modeRenren:
			if a.rr != nil && a.rr.player != nil {
				rp := a.rr.player
				syncClose(&rp.drawerOpen, func() {
					a.rrDrawer(c, a.rr, rp, contentW)
				})
			}
		case modeTVBox:
			if a.tv != nil && a.tv.player != nil {
				tp := a.tv.player
				syncClose(&tp.drawerOpen, func() {
					a.tvDrawer(c, a.tv, tp, contentW)
				})
			}
		default:
			if a.split.side.isPlugin() {
				if p := a.pluginOfMode(a.split.side); p != nil && p.player != nil {
					pl := p.player
					syncClose(&pl.drawerOpen, func() {
						a.pluginDrawer(c, p, pl, contentW)
					})
				}
			}
		}
	})
}

// liveSideChatDrawer renders MyLive's live room info, slot switcher, real-time
// chat/gifts/SC stream, and danmaku composer inside the split side pane.
func (a *app) liveSideChatDrawer(c *ui.Context, width float32) {
	l := a.ml
	if l == nil {
		return
	}
	slotIdx := l.focusedPlaySlot()
	cell := l.cells[slotIdx]
	if cell == nil {
		return
	}
	svc := l.service()
	canSend := cell.hasRoom() && svc != nil && svc.CanSendDanmaku(cell.platform)
	readOnly := "当前未打开直播间"
	var signIn func()
	if cell.hasRoom() {
		if cell.platform == livepkg.PlatformBili {
			readOnly = "登录 B 站账号后可直接发送弹幕"
			if !a.livePlatformLoggedIn(l, livepkg.PlatformBili) {
				signIn = func() { a.liveOpenAuthDialog(livepkg.PlatformBili) }
			}
		} else {
			readOnly = "当前平台支持实时接收弹幕"
		}
	}

	customHeader := func() {
		ui.Row(c.Key("split-mylive-head")).Padding(12, 12, 12, 14).Gap(10).AlignItems(ui.Center).Children(func() {
			if cell.hasRoom() {
				livePlatformBadge(c, cell.platform, 28)
			}
			ui.Column(c).Gap(2).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				name := firstNonEmptyStr(cell.anchor, cell.displayTitle(), "直播互动")
				ui.Text(c, tl(name)).FontSize(13.5).FontWeight(700).TextColor(pal.strong).SingleLine()
				sub := firstNonEmptyStr(cell.title, cell.category)
				status := onOff(cell.wsOnline, "弹幕已连接", "连接中…")
				if cell.wsStatusTxt != "" {
					status = cell.wsStatusTxt
				}
				meta := status
				if sub != "" && sub != name {
					meta = sub + " · " + status
				}
				ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
					dotColor := onOff(cell.wsOnline, ui.Hex("#59ca73"), pal.faint)
					ui.Box(c).Size(6, 6).Radius(3).Background(dotColor).Shrink(0)
					ui.Text(c, tl(meta)).FontSize(11).TextColor(pal.faint).SingleLine().Shrink(1).MinWidth(0)
				})
			})
			if iconButton(c.Key("split-mylive-close"), iconClose, 14, pal.muted, "收起互动栏").Clicked() {
				a.split.drawerOpen = false
			}
		})
	}

	var tabs func()
	if rooms := l.visibleRoomSlots(); len(rooms) > 1 {
		tabs = func() {
			ui.Row(c.Key("split-mylive-tabs")).Height(34).PaddingX(12).Gap(6).AlignItems(ui.Center).Children(func() {
				for _, i := range rooms {
					on := i == slotIdx
					t := ui.ButtonBase(c.Key(fmt.Sprintf("split-mylive-tab-%d", i))).Row().Height(24).PaddingX(8).Gap(5).Radius(12).
						AlignItems(ui.Center).FocusRing(false).Shrink(1).MinWidth(0).
						Background(onOff(on, pal.accent.Alpha(0.18), pal.pillBg)).Border(1, onOff(on, pal.accent.Alpha(0.55), pal.pillBorder)).
						Label(tl(fmt.Sprintf("互动切到画面 %d", i+1))).Tooltip(rawStr(l.cells[i].displayTitle()))
					t.Children(func() {
						livePlatformBadge(c, l.cells[i].platform, 14)
						ui.Text(c, strconv.Itoa(i+1)).FontSize(11.5).FontWeight(700).TextColor(onOff(on, pal.accent, pal.text)).SingleLine()
					})
					if t.Clicked() {
						l.focusedSlot = i
					}
				}
			})
		}
	}

	a.liveChatDrawer(c, liveChatDrawerSpec{
		Key:                 fmt.Sprintf("split-mylive-chat-%d", slotIdx),
		Width:               width,
		Header:              customHeader,
		SubHeader:           tabs,
		Connected:           cell.wsOnline,
		StatusText:          cell.wsStatusTxt,
		OnClose:             func() { a.split.drawerOpen = false },
		List:                &cell.chatList,
		Items:               cell.messages,
		CanSend:             func() bool { return canSend },
		OnSend:              func() { a.liveSendCellDanmaku(slotIdx) },
		Draft:               &cell.chatDraft,
		Input:               &cell.chatBox,
		Sending:             cell.chatSending,
		ReadOnlyHint:        readOnly,
		ReadOnlyAction:      signIn,
		ReadOnlyActionLabel: "去登录",
	})
}

// sideInputFocused reports whether any text input inside the split side pane
// (picker, danmaku composer, comment box, live chat box, or Fanqie reader) has focus.
func (a *app) sideInputFocused(c *ui.Context) bool {
	if !a.split.on {
		return false
	}
	if c.Focused(a.split.picker.searchBox) {
		return true
	}
	switch a.split.side {
	case modeFanqie:
		return a.fq != nil && a.fq.inputFocused(c)
	case modeBili:
		if a.bili == nil {
			return false
		}
		if a.bili.player != nil && (c.Focused(a.bili.player.dmInputBox) || c.Focused(a.bili.player.cmInputBox)) {
			return true
		}
		if a.bili.live != nil && c.Focused(a.bili.live.chatBox) {
			return true
		}
	case modeLive:
		if a.ml != nil {
			for i := range a.ml.cells {
				if a.ml.cells[i] != nil && c.Focused(a.ml.cells[i].chatBox) {
					return true
				}
			}
		}
	}
	return false
}

// sideModalOpen reports whether a modal dialog owned by the split side mode
// itself is open (used in detached splitWin so main-window dialogs never hide it).
func (a *app) sideModalOpen() bool {
	if !a.split.on {
		return false
	}
	switch a.split.side {
	case modeHongguo:
		return a.hgModalOpen()
	case modeBili:
		return a.biliModalOpen()
	case modeYouTube:
		return a.ytModalOpen() || (a.yt != nil && a.yt.verify != nil)
	case modeRenren:
		return a.rrModalOpen()
	case modeTVBox:
		return a.tvModalOpen()
	case modeFanqie:
		return a.fqModalOpen()
	case modeLive:
		return a.liveModalOpen() || a.liveAuthShowsWebView()
	default:
		if a.split.side.isPlugin() {
			return a.pluginModalOpen()
		}
		return false
	}
}

// sideDialogs renders interactive modal dialogs belonging to the split side mode
// (e.g., Bilibili favorite/login or MyLive auth triggered from the side drawer).
func (a *app) sideDialogs(c *ui.Context) {
	if !a.split.on {
		return
	}
	switch a.split.side {
	case modeHongguo:
		a.hgLoginDialog(c)
		a.hgAccountDialog(c)
	case modeBili:
		a.biliLoginDialog(c)
		a.biliAccountDialog(c)
		a.biliFavDialog(c)
		a.biliDownloadPickerDialog(c)
	case modeYouTube:
		a.ytLoginDialog(c)
		a.ytAccountDialog(c)
		a.ytVerifyDialog(c)
		a.ytDownloadDialogs(c)
	case modeRenren:
		a.rrLoginDialog(c)
		a.rrAccountDialog(c)
	case modeTVBox:
		if a.tv != nil {
			a.tvSiteMenu(c, a.tv)
		}
		a.tvSubDialog(c)
	case modeFanqie:
		a.fqDialogs(c)
	case modeLive:
		a.liveDialogs(c)
	}
}
