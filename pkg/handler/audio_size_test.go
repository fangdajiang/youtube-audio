package handler

import (
	"errors"
	"fmt"
	"testing"
	"youtube-audio/pkg/util"

	"github.com/stretchr/testify/require"
)

func TestMaxMp3FileBytes(t *testing.T) {
	r := require.New(t)
	r.Equal(util.UploadAudioMaxLength-uploadSafetyMarginBytes, maxMp3FileBytes(0))
	r.Equal(util.UploadAudioMaxLength-uploadSafetyMarginBytes-300_000, maxMp3FileBytes(300_000))
}

func TestMp3AudioArgs(t *testing.T) {
	budget := maxMp3FileBytes(0) // 约 49MiB
	cases := []struct {
		name     string
		duration float64
		capKbps  int
		wantArgs []string
		wantKbps int
	}{
		{"时长未知，按原质量", 0, 0, []string{"-codec:a", "libmp3lame", "-qscale:a", "6"}, 0},
		{"1 小时放得下 VBR", 3600, 0, []string{"-codec:a", "libmp3lame", "-qscale:a", "6"}, 0},
		{"1.5 小时改用 CBR 64k 单声道", 5400, 0, []string{"-codec:a", "libmp3lame", "-b:a", "64k", "-ac", "1"}, 64},
		// 梁文道/周奇墨那期约 6500 秒：以前转出来超过 50MB，永远发不出去
		{"约 1.8 小时用 56k 单声道", 6500, 0, []string{"-codec:a", "libmp3lame", "-b:a", "56k", "-ac", "1"}, 56},
		{"3 小时用 32k 单声道", 10800, 0, []string{"-codec:a", "libmp3lame", "-b:a", "32k", "-ac", "1"}, 32},
		{"5 小时降采样到 22.05kHz", 18000, 0, []string{"-codec:a", "libmp3lame", "-b:a", "16k", "-ac", "1", "-ar", "22050"}, 16},
		{"上次 CBR 偏大，码率再降一档", 5400, 64, []string{"-codec:a", "libmp3lame", "-b:a", "56k", "-ac", "1"}, 56},
		{"上次 VBR 偏大，即使预算够也改用 CBR", 3600, 140, []string{"-codec:a", "libmp3lame", "-b:a", "96k"}, 96},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			args, kbps, err := mp3AudioArgs(c.duration, budget, c.capKbps)
			require.NoError(t, err)
			require.Equal(t, c.wantArgs, args)
			require.Equal(t, c.wantKbps, kbps)
			if kbps > 0 {
				require.LessOrEqual(t, float64(kbps)*1000/8*c.duration, float64(budget), "估算大小应在预算内")
			}
		})
	}
}

func TestMp3AudioArgsTooLong(t *testing.T) {
	r := require.New(t)
	// 8 小时即使 16kbps 也放不进 49MiB
	_, _, err := mp3AudioArgs(8*3600, maxMp3FileBytes(0), 0)
	r.ErrorIs(err, ErrAudioTooLarge)
	_, _, err = mp3AudioArgs(3600, 0, 0)
	r.ErrorIs(err, ErrAudioTooLarge)
	// 已经是最低码率还偏大时，不能再降
	_, _, err = mp3AudioArgs(3600, maxMp3FileBytes(0), 16)
	r.ErrorIs(err, ErrAudioTooLarge)
}

func TestIsEntityTooLargeError(t *testing.T) {
	r := require.New(t)
	r.True(isEntityTooLargeError(errors.New("sending audio error: Request Entity Too Large")))
	r.True(isEntityTooLargeError(fmt.Errorf("wrapped: %w", errors.New("Request Entity Too Large"))))
	r.False(isEntityTooLargeError(errors.New("sending audio error: Bad Request: chat not found")))
	r.False(isEntityTooLargeError(nil))
}
