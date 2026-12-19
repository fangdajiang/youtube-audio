package handler

import (
	"errors"
	"fmt"
	"strings"
	"youtube-audio/pkg/util"
)

// Telegram Bot API 上传文件上限是 50MB（util.UploadAudioMaxLength）。超长音频按原质量转成 mp3 会超限，
// 以前发送失败后不会标记完成，每次运行都会重新下载、转码、发送，无限重试。
// 这里按时长选择 mp3 码率，让文件尽量落在上限内；实在放不下时返回 ErrAudioTooLarge，由调用方放弃该视频。

const (
	// uploadSafetyMarginBytes 预留给 multipart 头、caption 等的空间
	uploadSafetyMarginBytes int64 = 1 << 20
	// vbrEstimatedKbps 是 -qscale:a 6 转语音类音频时的平均码率估计，估算放得下才用 VBR
	vbrEstimatedKbps = 96
	// monoMaxKbps 及以下的码率改用单声道，语音在低码率下单声道更清晰
	monoMaxKbps = 64
	// maxEncodeAttempts 转码后仍超限时，最多按实际大小降码率重试的总次数
	maxEncodeAttempts = 3
)

// cbrLadderKbps 是从高到低尝试的 mp3 标准码率。32k 及以上为 MPEG-1，更低码率需要降采样到 22.05kHz（MPEG-2）
var cbrLadderKbps = []int{128, 112, 96, 80, 64, 56, 48, 40, 32, 24, 16}

// ErrAudioTooLarge 表示音频即使降到最低码率也无法放进 Telegram 的上传上限，重试没有意义
var ErrAudioTooLarge = errors.New("audio too large for telegram upload limit")

// maxMp3FileBytes 返回 mp3 文件允许的最大字节数：缩略图会随同一个请求上传，要一起扣掉
func maxMp3FileBytes(thumbnailBytes int) int64 {
	return util.UploadAudioMaxLength - uploadSafetyMarginBytes - int64(thumbnailBytes)
}

// mp3AudioArgs 根据时长和音频可用字节数选择 ffmpeg 的 mp3 编码参数，返回参数和所选码率（VBR 时为 0）。
// capKbps > 0 时只选比它低的码率（上一次转码结果偏大时使用）。
func mp3AudioArgs(durationSecs float64, budgetBytes int64, capKbps int) ([]string, int, error) {
	vbr := []string{"-codec:a", "libmp3lame", "-qscale:a", QualityScaleFrom0To9}
	if durationSecs <= 0 {
		// 时长未知时无法估算，先按原质量转码，再看实际大小
		return vbr, 0, nil
	}
	// 留 3% 余量给 ID3 标签、帧头等
	maxKbps := float64(budgetBytes) * 8 / 1000 / durationSecs * 0.97
	if capKbps == 0 && maxKbps >= vbrEstimatedKbps {
		return vbr, 0, nil
	}
	for _, kbps := range cbrLadderKbps {
		if float64(kbps) > maxKbps || (capKbps > 0 && kbps >= capKbps) {
			continue
		}
		args := []string{"-codec:a", "libmp3lame", "-b:a", fmt.Sprintf("%dk", kbps)}
		if kbps <= monoMaxKbps {
			args = append(args, "-ac", "1")
		}
		if kbps < 32 {
			args = append(args, "-ar", "22050")
		}
		return args, kbps, nil
	}
	return nil, 0, fmt.Errorf("%w: %.0fs needs below %.1fkbps", ErrAudioTooLarge, durationSecs, maxKbps)
}

// isEntityTooLargeError 判断是否是 Telegram 因请求体过大而拒绝（HTTP 413），这种错误重试也不会成功
func isEntityTooLargeError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Request Entity Too Large")
}
