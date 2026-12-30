package app

var ytSearchSortEnText = map[string]string{
	"综合":                  "Relevance",
	"热度":                  "Popular",
	"时间":                  "Recent",
	"综合排序":                "Sort by Relevance",
	"按热度排序":               "Sort by Popularity",
	"按时间排序":               "Sort by Upload Time",
	"按默认相关性排序":            "Sort by default relevance",
	"按热度（播放量）排序，切换无需重新搜索": "Sort by views/popularity without re-searching",
	"按发布时间排序，切换无需重新搜索":    "Sort by publish time without re-searching",
}

func init() {
	for k, v := range ytSearchSortEnText {
		if _, exists := enText[k]; !exists {
			enText[k] = v
		}
	}
}
