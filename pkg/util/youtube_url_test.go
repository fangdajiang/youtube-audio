package util

import (
	"testing"
	"youtube-audio/pkg/util/resource"

	"github.com/stretchr/testify/require"
)

func TestParseYouTubeVideoUrl(t *testing.T) {
	cases := []struct {
		raw, videoId, listId string
		ok                   bool
	}{
		{"https://www.youtube.com/watch?v=PSUfeZTqenQ", "PSUfeZTqenQ", "", true},
		{"https://www.youtube.com/watch?v=PSUfeZTqenQ&list=PL_gom9iTTcZrCXj4niVYgAdkTbybJpQQR&index=3&t=120s", "PSUfeZTqenQ", "PL_gom9iTTcZrCXj4niVYgAdkTbybJpQQR", true},
		{"  https://m.youtube.com/watch?v=PSUfeZTqenQ  ", "PSUfeZTqenQ", "", true},
		{"https://music.youtube.com/watch?v=PSUfeZTqenQ&list=OLAK5uy_x", "PSUfeZTqenQ", "OLAK5uy_x", true},
		{"https://youtu.be/PSUfeZTqenQ?si=abc&t=30", "PSUfeZTqenQ", "", true},
		{"https://www.youtube.com/shorts/PSUfeZTqenQ", "PSUfeZTqenQ", "", true},
		{"https://www.youtube.com/live/PSUfeZTqenQ?feature=share", "PSUfeZTqenQ", "", true},
		{"http://youtube.com/embed/PSUfeZTqenQ", "PSUfeZTqenQ", "", true},
		{"https://www.youtube.com/playlist?list=PL_gom9iTTcZrCXj4niVYgAdkTbybJpQQR", "", "", false},
		{"https://www.youtube.com/watch?v=short", "", "", false},
		{"https://example.com/watch?v=PSUfeZTqenQ", "", "", false},
		{"PSUfeZTqenQ", "", "", false},
		{"", "", "", false},
	}
	for _, c := range cases {
		videoId, listId, ok := ParseYouTubeVideoUrl(c.raw)
		require.Equal(t, c.ok, ok, c.raw)
		require.Equal(t, c.videoId, videoId, c.raw)
		require.Equal(t, c.listId, listId, c.raw)
	}
}

func TestLookupYouTubePlaylistParams(t *testing.T) {
	r := require.New(t)
	saved := resource.MediaBase
	defer func() { resource.MediaBase = saved }()
	resource.MediaBase = []resource.BaseProps{{Owner: "YouTube", PrefixUrl: "https://www.youtube.com/watch?v=",
		Params: []resource.ParamItems{{Id: "PL_gom9iTTcZrCXj4niVYgAdkTbybJpQQR", Artist: "王剑", Album: "王剑每日观察"}}}}

	artist, album, ok := LookupYouTubePlaylistParams("PL_gom9iTTcZrCXj4niVYgAdkTbybJpQQR")
	r.True(ok)
	r.Equal("王剑", artist)
	r.Equal("王剑每日观察", album)

	_, _, ok = LookupYouTubePlaylistParams("PLnotConfigured")
	r.False(ok)
	_, _, ok = LookupYouTubePlaylistParams("")
	r.False(ok)
	// 旧接口行为不变：查不到仍返回 UNKNOWN ARTIST
	r.Equal(UnknownArtist, GetYouTubePlaylistArtist("PLnotConfigured"))
}
