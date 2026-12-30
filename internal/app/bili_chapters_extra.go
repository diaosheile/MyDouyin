package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"douyin/internal/bili"
)

// effectiveChapters returns official Bilibili /x/player/wbi/v2 view_points
// chapters when present, falling back to timestamped chapters parsed from the
// video description.
func (bp *biliPlayer) effectiveChapters() []bili.Chapter {
	if bp == nil {
		return nil
	}
	if len(bp.chapters) > 0 {
		return bp.chapters
	}
	desc := bp.detail.Video.Desc
	if desc == "" {
		desc = bp.video.Desc
	}
	dur := bp.duration()
	if desc == "" {
		return nil
	}
	if bp.descChaptersFor == desc && bp.descChaptersDur == dur {
		return bp.descChapters
	}
	bp.descChapters = bili.ExtractDescChapters(desc, dur)
	bp.descChaptersFor = desc
	bp.descChaptersDur = dur
	return bp.descChapters
}

// biliChaptersDrawerBody renders the Bilibili video chapters list inside the
// right sidebar drawer (classic, immersive, theater, and split side pane).
func (a *app) biliChaptersDrawerBody(c *ui.Context, b *biliApp, bp *biliPlayer, sideW float32) {
	chaps := bp.effectiveChapters()
	if len(chaps) == 0 {
		ui.Column(c.Key("bili-chap-empty")).Grow(1).Center().Padding(20).Children(func() {
			ui.Text(c, tl("暂无视频章节")).FontSize(12.5).TextColor(pal.faint)
		})
		return
	}
	at := bp.at()
	activeIdx := bili.ActiveChapterIndex(chaps, at)
	bp.chapList.KeepOffset = true
	bp.chapList.Key = func(row int) any { return row }
	ui.List(c.Key("bili-chap-list"), &bp.chapList, len(chaps), func(i int) {
		ch := chaps[i]
		active := i == activeIdx
		var thumb *ui.Bitmap
		hasCover := ch.Image != ""
		if hasCover && b != nil && b.img != nil {
			thumb = b.img.getSized(ch.Image, thumbEdge)
		}
		timeRange := biliClock(ch.From)
		if ch.To > ch.From {
			timeRange += " - " + biliClock(ch.To)
		}
		badge := ""
		if hasCover {
			badge = biliClock(ch.From)
		}
		if a.sideRow(c, fmt.Sprintf("bchap:%d", i), ch.Title, hasCover, thumb, badge, 0, sideW, active, func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tl(timeRange)).FontSize(11.5).FontFeatures("tnum").
					TextColor(onOff(active, pal.accent, pal.faint)).SingleLine()
			})
		}).Clicked() {
			a.biliSeek(bp, ch.From)
		}
	}).Grow(1).Padding(4, 8, 12, 8)
}

// sideChaptersMenu renders the quick chapter-jump menu on the split side bar.
func (a *app) sideChaptersMenu(c *ui.Context, sp sidePlay, w float32) {
	open := a.split.menu == sideMenuChapters
	b := sideChip(c, "split-side-chapters", "章节", "副栏章节", false, open)
	if b.Clicked() {
		a.toggleSideMenu(sideMenuChapters)
	}
	a.sideBarMenu(c, sideMenuChapters, b, min(260, w-16), false, func() {
		opts := sp.chapters()
		ui.Text(c, tl(fmt.Sprintf("章节（%d）", len(opts)))).FontSize(11.5).FontWeight(600).TextColor(vid.muted).Margin(4, 10, 4, 10)
		ui.Scroll(c.Key("split-side-chapter-list")).MaxHeight(300).Shrink(0).Gap(1).Children(func() {
			for i, o := range opts {
				item := sideEpisodeItem(c, 10000+i, o)
				if item.Clicked() {
					a.split.menu = sideMenuNone
					o.pick()
				}
			}
		})
	})
}

func (a *app) biliSideChapters(bp *biliPlayer) func() []sideOption {
	chaps := bp.effectiveChapters()
	if len(chaps) == 0 {
		return nil
	}
	return func() []sideOption {
		cur := bili.ActiveChapterIndex(chaps, bp.at())
		out := make([]sideOption, len(chaps))
		for i, ch := range chaps {
			target := ch.From
			out[i] = sideOption{
				label: biliClock(ch.From) + " " + ch.Title,
				on:    i == cur,
				pick:  func() { a.biliSeek(bp, target) },
			}
		}
		return out
	}
}

func (a *app) ytSideChapters(yp *ytPlayer) func() []sideOption {
	chaps := yp.detail.Chapters
	if len(chaps) == 0 {
		return nil
	}
	return func() []sideOption {
		curSec := int(yp.at().Seconds())
		out := make([]sideOption, len(chaps))
		for i, ch := range chaps {
			nextStart := int(1<<31 - 1)
			if i+1 < len(chaps) {
				nextStart = chaps[i+1].StartSec
			}
			start := time.Duration(ch.StartSec) * time.Second
			out[i] = sideOption{
				label: formatClock(start) + " " + ch.Title,
				on:    curSec >= ch.StartSec && curSec < nextStart,
				pick: func() {
					yp.jump(start)
					a.ytCheckpoint()
				},
			}
		}
		return out
	}
}
