package handler

import (
	"testing"
	"youtube-audio/pkg/util"
	"youtube-audio/pkg/util/resource"

	"github.com/stretchr/testify/require"
	"github.com/wader/goutubedl"
)

func TestResolveArtistAlbum(t *testing.T) {
	r := require.New(t)
	saved := resource.MediaBase
	defer func() { resource.MediaBase = saved }()
	resource.MediaBase = []resource.BaseProps{{Owner: "YouTube", PrefixUrl: "https://www.youtube.com/watch?v=",
		Params: []resource.ParamItems{
			{Id: "PL_gom9iTTcZrCXj4niVYgAdkTbybJpQQR", Artist: "王剑", Album: "王剑每日观察"},
			{Id: "PLemptyArtist", Artist: " ", Album: "只配了专辑"},
			{Id: "PLemptyAlbum", Artist: "只配了艺术家", Album: ""},
		}}}
	info := goutubedl.Info{Channel: "王剑每日观察Kim's Observation", Uploader: "uploader"}

	// 配置过的播放列表：用配置（播放列表模式、带 list 参数或 --playlist 的单视频）
	artist, album := resolveArtistAlbum("PL_gom9iTTcZrCXj4niVYgAdkTbybJpQQR", info)
	r.Equal([]string{"王剑", "王剑每日观察"}, []string{artist, album})

	// 没有播放列表或未配置：用频道名，不再是 UNKNOWN ARTIST
	for _, pl := range []string{"", "PLnotConfigured"} {
		artist, album = resolveArtistAlbum(pl, info)
		r.Equal([]string{"王剑每日观察Kim's Observation", "王剑每日观察Kim's Observation"}, []string{artist, album})
	}

	// 配置里某一项为空：那一项用频道名，另一项仍用配置
	artist, album = resolveArtistAlbum("PLemptyArtist", info)
	r.Equal([]string{"王剑每日观察Kim's Observation", "只配了专辑"}, []string{artist, album})
	artist, album = resolveArtistAlbum("PLemptyAlbum", info)
	r.Equal([]string{"只配了艺术家", "王剑每日观察Kim's Observation"}, []string{artist, album})
	artist, album = resolveArtistAlbum("PLemptyAlbum", goutubedl.Info{})
	r.Equal([]string{"只配了艺术家", util.UnknownArtist}, []string{artist, album})

	// 没有频道名时依次用 uploader、creator
	artist, _ = resolveArtistAlbum("", goutubedl.Info{Uploader: " 上传者 "})
	r.Equal("上传者", artist)
	artist, _ = resolveArtistAlbum("", goutubedl.Info{Creator: "创作者"})
	r.Equal("创作者", artist)

	// 什么都没有才用 UNKNOWN ARTIST
	artist, album = resolveArtistAlbum("", goutubedl.Info{})
	r.Equal([]string{util.UnknownArtist, util.UnknownArtist}, []string{artist, album})
}
