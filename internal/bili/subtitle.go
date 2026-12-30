package bili

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// PlayerInfo fetches AI/CC subtitle tracks, video chapters (view_points), and
// cloud resume timestamp from /x/player/wbi/v2.
// Note: never falls back to legacy /x/player/v2 when code==0 returns empty
// subtitles (legacy endpoint suffers from CDN cross-talk bugs).
func (c *Client) PlayerInfo(ctx context.Context, bvid string, cid int64) (PlayerInfo, error) {
	bvid = strings.TrimSpace(bvid)
	if bvid == "" || cid <= 0 {
		return PlayerInfo{}, nil
	}
	ref := "https://www.bilibili.com/video/" + bvid + "/"
	params := map[string]string{
		"bvid": bvid,
		"cid":  strconv.FormatInt(cid, 10),
	}
	data, _, err := c.getAPI(ctx, "/x/player/wbi/v2", params, true, ref)
	if err != nil {
		return PlayerInfo{}, err
	}
	var payload struct {
		LastPlayTime int64 `json:"last_play_time"`
		Subtitle     struct {
			NeedLoginSubtitle bool `json:"need_login_subtitle"`
			Subtitles         []struct {
				ID          int64  `json:"id"`
				Lan         string `json:"lan"`
				LanDoc      string `json:"lan_doc"`
				SubtitleURL string `json:"subtitle_url"`
			} `json:"subtitles"`
		} `json:"subtitle"`
		ViewPoints []struct {
			Type    int    `json:"type"`
			From    int64  `json:"from"`
			To      int64  `json:"to"`
			Content string `json:"content"`
			ImgURL  string `json:"imgUrl"`
		} `json:"view_points"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return PlayerInfo{}, err
	}

	info := PlayerInfo{
		NeedLoginSubtitle: payload.Subtitle.NeedLoginSubtitle,
	}
	if payload.LastPlayTime > 0 {
		info.LastPlayTime = time.Duration(payload.LastPlayTime) * time.Millisecond
	}
	for _, s := range payload.Subtitle.Subtitles {
		su := normalizeSubtitleURL(s.SubtitleURL)
		if su == "" {
			continue
		}
		label := strings.TrimSpace(s.LanDoc)
		if label == "" {
			label = strings.TrimSpace(s.Lan)
		}
		info.Subtitles = append(info.Subtitles, SubtitleTrack{
			ID:    s.ID,
			Lang:  strings.TrimSpace(s.Lan),
			Label: label,
			URL:   su,
		})
	}
	for _, vp := range payload.ViewPoints {
		title := strings.TrimSpace(vp.Content)
		if title == "" || (vp.To > 0 && vp.To < vp.From) {
			continue
		}
		info.Chapters = append(info.Chapters, Chapter{
			From:  time.Duration(vp.From) * time.Second,
			To:    time.Duration(vp.To) * time.Second,
			Title: title,
			Image: NormalizeImageURL(vp.ImgURL),
		})
	}
	sort.SliceStable(info.Chapters, func(i, j int) bool {
		return info.Chapters[i].From < info.Chapters[j].From
	})
	return info, nil
}

func normalizeSubtitleURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "//") {
		return "https:" + s
	}
	if strings.HasPrefix(s, "http://") {
		if u, err := url.Parse(s); err == nil {
			h := u.Hostname()
			if h == "127.0.0.1" || h == "localhost" || h == "::1" {
				return s
			}
		}
		return "https://" + strings.TrimPrefix(s, "http://")
	}
	return s
}

// FetchSubtitle downloads and parses a Bilibili JSON subtitle file, falling
// back from subtitle.bilibili.com to aisubtitle.hdslb.com when DNS or CDN
// edges fail on the legacy host.
func (c *Client) FetchSubtitle(ctx context.Context, rawURL string) ([]SubtitleCue, error) {
	primary := normalizeSubtitleURL(rawURL)
	if primary == "" {
		return nil, errors.New("bili: empty subtitle url")
	}
	candidates := []string{primary}
	if u, err := url.Parse(primary); err == nil && strings.EqualFold(u.Host, "subtitle.bilibili.com") {
		alt := *u
		alt.Host = "aisubtitle.hdslb.com"
		candidates = append(candidates, alt.String())
	}

	var lastErr error
	for _, target := range candidates {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", DefaultUA)
		req.Header.Set("Referer", defaultReferer)
		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, rerr := io.ReadAll(io.LimitReader(resp.Body, maxJSONBodyBytes))
		resp.Body.Close()
		if rerr != nil {
			lastErr = rerr
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			lastErr = fmt.Errorf("bili subtitle HTTP %d", resp.StatusCode)
			continue
		}
		var doc struct {
			Body []struct {
				From    float64 `json:"from"`
				To      float64 `json:"to"`
				Content string  `json:"content"`
			} `json:"body"`
		}
		if err := json.Unmarshal(body, &doc); err != nil {
			lastErr = err
			continue
		}
		cues := make([]SubtitleCue, 0, len(doc.Body))
		for _, item := range doc.Body {
			text := strings.TrimSpace(item.Content)
			if text == "" {
				continue
			}
			cues = append(cues, SubtitleCue{
				From: time.Duration(item.From * float64(time.Second)),
				To:   time.Duration(item.To * float64(time.Second)),
				Text: text,
			})
		}
		sort.SliceStable(cues, func(i, j int) bool {
			return cues[i].From < cues[j].From
		})
		return cues, nil
	}
	return nil, lastErr
}

// ActiveSubtitle returns the active subtitle cue text at playback position at
// using binary search over cues sorted by From.
func ActiveSubtitle(cues []SubtitleCue, at time.Duration) string {
	if len(cues) == 0 || at < 0 {
		return ""
	}
	idx := sort.Search(len(cues), func(i int) bool {
		return cues[i].From > at
	})
	for i := idx - 1; i >= 0 && i >= idx-4; i-- {
		if at >= cues[i].From && at <= cues[i].To {
			return cues[i].Text
		}
	}
	return ""
}

// ActiveChapterIndex returns the 0-based index of the chapter covering
// playback position at, or -1 if none matches.
func ActiveChapterIndex(chapters []Chapter, at time.Duration) int {
	if len(chapters) == 0 || at < 0 {
		return -1
	}
	idx := sort.Search(len(chapters), func(i int) bool {
		return chapters[i].From > at
	})
	if idx > 0 {
		ch := chapters[idx-1]
		if at >= ch.From && (ch.To == 0 || at <= ch.To) {
			return idx - 1
		}
	}
	return -1
}

// ActiveChapter returns the chapter covering playback position at, if any.
func ActiveChapter(chapters []Chapter, at time.Duration) (Chapter, bool) {
	i := ActiveChapterIndex(chapters, at)
	if i < 0 {
		return Chapter{}, false
	}
	return chapters[i], true
}

var descChapterLineRe = regexp.MustCompile(`^\s*(?:[-•·*]\s*)?(?:\d+[.、)]\s*)?[\[\(【（]?(\d{1,2})[:：](\d{2})(?:[:：](\d{2}))?[\]\)】）]?\s*[-–—|·:：]?\s*(.+?)\s*$`)

// ExtractDescChapters extracts timestamped chapters from a video description
// when Bilibili's /x/player/wbi/v2 view_points list is empty. Requires at least
// two strictly ascending timestamps so stray time mentions are ignored.
func ExtractDescChapters(desc string, dur time.Duration) []Chapter {
	if strings.TrimSpace(desc) == "" {
		return nil
	}
	var out []Chapter
	for _, rawLine := range strings.Split(desc, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		m := descChapterLineRe.FindStringSubmatch(line)
		if len(m) != 5 {
			continue
		}
		var sec int64
		if m[3] != "" {
			h, err1 := strconv.ParseInt(m[1], 10, 64)
			mi, err2 := strconv.ParseInt(m[2], 10, 64)
			s, err3 := strconv.ParseInt(m[3], 10, 64)
			if err1 != nil || err2 != nil || err3 != nil || mi >= 60 || s >= 60 {
				continue
			}
			sec = h*3600 + mi*60 + s
		} else {
			mi, err1 := strconv.ParseInt(m[1], 10, 64)
			s, err2 := strconv.ParseInt(m[2], 10, 64)
			if err1 != nil || err2 != nil || s >= 60 {
				continue
			}
			sec = mi*60 + s
		}
		from := time.Duration(sec) * time.Second
		if dur > 0 && from >= dur {
			continue
		}
		title := strings.TrimSpace(strings.TrimLeft(m[4], "-–—|·:： "))
		if title == "" {
			continue
		}
		if len(out) > 0 && from <= out[len(out)-1].From {
			continue
		}
		out = append(out, Chapter{From: from, Title: title})
	}
	if len(out) < 2 {
		return nil
	}
	for i := range out {
		if i+1 < len(out) {
			out[i].To = out[i+1].From
		} else if dur > out[i].From {
			out[i].To = dur
		}
	}
	return out
}
