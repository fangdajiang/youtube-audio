package util

import (
	"net/url"
	"regexp"
	"strings"
)

var youTubeVideoIdPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// ParseYouTubeVideoUrl 从常见的 YouTube 视频链接里取出视频 ID 和（可选的）播放列表 ID（list 参数）。
// 支持 youtube.com/watch?v=ID（含 www.、m.、music. 子域）、youtu.be/ID、youtube.com/shorts|live|embed/ID。
func ParseYouTubeVideoUrl(raw string) (videoId string, listId string, ok bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", "", false
	}
	query := u.Query()
	switch strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") {
	case "youtu.be":
		videoId = strings.Trim(u.Path, "/")
	case "youtube.com", "m.youtube.com", "music.youtube.com":
		if u.Path == "/watch" {
			videoId = query.Get("v")
		} else if parts := strings.Split(strings.Trim(u.Path, "/"), "/"); len(parts) == 2 &&
			(parts[0] == "shorts" || parts[0] == "live" || parts[0] == "embed") {
			videoId = parts[1]
		}
	}
	if !youTubeVideoIdPattern.MatchString(videoId) {
		return "", "", false
	}
	return videoId, query.Get("list"), true
}
