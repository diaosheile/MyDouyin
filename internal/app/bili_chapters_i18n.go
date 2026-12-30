package app

var biliChaptersEnText = map[string]string{
	"章节":           "Chapters",
	"章节 %d":        "Chapters %d",
	"章节（%d）":       "Chapters (%d)",
	"视频章节":         "Video Chapters",
	"视频章节（点击切换）":   "Video Chapters (click to jump)",
	"副栏章节":         "Side Panel Chapters",
	"暂无视频章节":       "No video chapters",
}

func init() {
	for k, v := range biliChaptersEnText {
		if _, exists := enText[k]; !exists {
			enText[k] = v
		}
	}
}
