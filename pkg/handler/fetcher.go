package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/wader/goutubedl"
	"google.golang.org/api/option"
	youtubeapi "google.golang.org/api/youtube/v3"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"youtube-audio/pkg/reporter"
	"youtube-audio/pkg/util"
	"youtube-audio/pkg/util/env"
	"youtube-audio/pkg/util/log"
	io2 "youtube-audio/pkg/util/myio"
	"youtube-audio/pkg/util/resource"
)

const (
	QualityScaleFrom0To9 string = "6"
)

type YouTubeCredentials struct {
	Key string
}

// AudioFormatInfo 保存音频格式筛选所需的信息
type AudioFormatInfo struct {
	FormatID       string
	ABR            float64 // 平均音频比特率 (KBit/s)
	Filesize       float64 // 文件大小（字节）
	FilesizeApprox float64 // 估计文件大小（字节）
	ACodec         string
}

type PlaylistVideoMetaData struct {
	Artist   string
	Album    string
	VideoId  string
	RawUrl   string
	Position int64
}
type PlaylistMetaData struct {
	PlaylistId                 string
	PlaylistVideoMetaDataArray []*PlaylistVideoMetaData
}

func (s PlaylistMetaData) Len() int {
	return len(s.PlaylistVideoMetaDataArray)
}
func (s PlaylistMetaData) Less(i, j int) bool {
	return s.PlaylistVideoMetaDataArray[i].Position > s.PlaylistVideoMetaDataArray[j].Position
}
func (s PlaylistMetaData) Swap(i, j int) {
	s.PlaylistVideoMetaDataArray[i], s.PlaylistVideoMetaDataArray[j] = s.PlaylistVideoMetaDataArray[j], s.PlaylistVideoMetaDataArray[i]
}

func FlushFetchHistory(deliveries []Delivery) {
	var fetchHistory = resource.FetchHistory{Playlists: GenerateFetchHistory(deliveries)}
	log.Debugf("fetchHistory: %v", fetchHistory)

	resource.MarshalPlaylistJson(fetchHistory)
}

func ProcessOneVideo(delivery *Delivery) {
	if !delivery.Done {
		audioFile, err := fetchAudio(delivery)
		if err != nil {
			if errors.Is(err, ErrAudioTooLarge) {
				giveUp(delivery, err)
				return
			}
			log.Warnf("Failed to download audio url %s from YouTube, error: %v", delivery.Parcel.Url, err)
			SendWarningMessage(util.FailedToFetchAudioWarningTemplate, err.Error())
			return
		}
		if v, template := IsAudioValid(audioFile); v == false {
			log.Warnf("Downloaded file from YouTube %s is NOT valid: %s", delivery.Parcel.Url, template)
			if template == util.AudioTooLargeWarningTemplate {
				giveUp(delivery, fmt.Errorf("%w: %s", ErrAudioTooLarge, audioFile.FilePath))
			} else {
				SendWarningMessage(template, audioFile.FilePath)
			}
			io2.Cleanup(audioFile.FilePath)
			return
		} else {
			delivery.Parcel = audioFile
			err = SendAudio(delivery)

			if isEntityTooLargeError(err) {
				giveUp(delivery, err)
			} else if err != nil {
				log.Warnf("Failed to send file %s to telegram channel, error: %v", audioFile.FilePath, err)
				audioFile.Caption = audioFile.Caption + fmt.Sprintf("%s", err)
				SendWarningMessage(util.FailedToSendAudioWarningTemplate, audioFile.Caption)
			} else {
				reporter.AddSuccessfulFetch()
			}
		}
		if audioFile.FilePath != "" {
			log.Debugf("ready to clean up, audioFile: %v", audioFile)
			io2.Cleanup(audioFile.FilePath)
		}
	} else {
		log.Infof("the state of this delivery %v is DONE, no more process", delivery)
	}
	fmt.Println()
}

// giveUp 处理重试也不可能成功的视频（如超过 Telegram 上传上限）：告警一次，并标记为已处理，
// 写入历史的 last_fetch，之后的运行不再重复下载
func giveUp(delivery *Delivery, reason error) {
	log.Warnf("give up %s, will not retry: %v", delivery.Parcel.Url, reason)
	SendWarningMessage(util.GaveUpAudioWarningTemplate, delivery.Parcel.Url, reason)
	markDelivered(delivery)
}

func fetchAudio(delivery *Delivery) (Parcel, error) {
	// download a video
	return DownloadYouTubeAudioToPath(delivery)
}

func GetYouTubeService() (*youtubeapi.Service, error) {
	youTubeCredentials, err := GenerateYouTubeCredentials()
	if err != nil {
		log.Errorf("generate youtube credentials error:%v", err)
		return nil, err
	}

	ctx := context.Background()
	svc, err := youtubeapi.NewService(ctx, option.WithScopes(youtubeapi.YoutubeReadonlyScope), option.WithAPIKey(youTubeCredentials.Key))
	if err != nil {
		log.Errorf("new service error:%v", err)
		return nil, err
	}

	return svc, nil
}

func GetPlaylistMetaDataBy(playlistId string) PlaylistMetaData {
	var playlistMetaData PlaylistMetaData
	svc, err := GetYouTubeService()
	if err != nil {
		log.Errorf("get youtube service error:%v", err)
		return playlistMetaData
	}

	playlistResponse := playlistItemsList(svc, util.YouTubePart, playlistId)

	playlistMetaData.PlaylistId = playlistId
	for _, playlistItem := range playlistResponse.Items {
		publishedAt := playlistItem.Snippet.PublishedAt
		title := playlistItem.Snippet.Title
		localPublishedAt := util.GetLocalDateTime(publishedAt)
		channelTitle := playlistItem.Snippet.ChannelTitle
		channelId := playlistItem.Snippet.ChannelId

		videoId := playlistItem.Snippet.ResourceId.VideoId
		position := playlistItem.Snippet.Position
		log.Debugf("%s(%s) from %s(%s) on position %v artist(%s/%s) was published at %s",
			title, videoId, channelTitle, channelId, position,
			util.GetYouTubePlaylistArtist(playlistId),
			util.GetYouTubePlaylistAlbum(playlistId),
			localPublishedAt)

		videoMetaData := PlaylistVideoMetaData{
			util.GetYouTubePlaylistArtist(playlistId),
			util.GetYouTubePlaylistAlbum(playlistId),
			videoId,
			util.MakeYouTubeRawUrl(videoId),
			position}
		playlistMetaData.PlaylistVideoMetaDataArray = append(playlistMetaData.PlaylistVideoMetaDataArray, &videoMetaData)
	}

	return playlistMetaData
}

func playlistItemsList(service *youtubeapi.Service, part []string, playlistId string) *youtubeapi.PlaylistItemListResponse {
	call := service.PlaylistItems.List(part)
	call = call.PlaylistId(playlistId)
	call = call.MaxResults(util.GetYouTubePlaylistMaxResultsCount(playlistId))
	response, err := call.Do()
	if err != nil {
		log.Errorf("get playlist items error:%v, playlistId:%s", err, playlistId)
	}
	return response
}

// originalAudioFormatIDs 解析 yt-dlp 输出的原始 JSON，找出“原声”音轨的格式 ID。
//
// YouTube 会给部分视频加上 AI 自动配音（如英语），这时同一个视频会有多条音轨，
// 格式 ID 形如 249-0、249-1、249-2……，但编号和语言的对应关系每次请求都可能不同，不能按编号判断。
// yt-dlp 用 language_preference 标记音轨：原声为 10，默认音轨为 5，口述音轨为 -10，其他为 -1。
// 这里只要各音轨的 language_preference 不全相同，就只保留最高的那些格式（即原声）；
// 全部相同（单音轨）或无法解析时返回 nil，表示不需要过滤。
func originalAudioFormatIDs(rawJSON []byte) map[string]bool {
	if len(rawJSON) == 0 {
		return nil
	}
	var info struct {
		Formats []struct {
			FormatID           string   `json:"format_id"`
			VCodec             string   `json:"vcodec"`
			ACodec             string   `json:"acodec"`
			Language           string   `json:"language"`
			LanguagePreference *float64 `json:"language_preference"`
		} `json:"formats"`
	}
	if err := json.Unmarshal(rawJSON, &info); err != nil {
		log.Warnf("parse yt-dlp raw json error: %v", err)
		return nil
	}

	languages := make(map[string]bool)
	preferences := make(map[float64]bool)
	best := math.Inf(-1)
	for _, f := range info.Formats {
		if !isAudioOnly(f.VCodec, f.ACodec) || f.LanguagePreference == nil {
			continue
		}
		languages[f.Language] = true
		preferences[*f.LanguagePreference] = true
		best = math.Max(best, *f.LanguagePreference)
	}
	if len(preferences) <= 1 {
		return nil
	}

	ids := make(map[string]bool)
	for _, f := range info.Formats {
		if isAudioOnly(f.VCodec, f.ACodec) && f.LanguagePreference != nil && *f.LanguagePreference == best {
			ids[f.FormatID] = true
		}
	}
	log.Infof("multiple audio tracks found (languages %v), keep original track formats: %v", languages, ids)
	return ids
}

// isAudioOnly 判断是否为纯音频格式：无视频编解码器，且有音频编解码器
func isAudioOnly(vcodec, acodec string) bool {
	return (vcodec == "none" || vcodec == "") && acodec != "none" && acodec != ""
}

// estimatedSize 返回用于排序的文件大小（字节）：优先用 filesize、filesize_approx，
// 都没有时用平均比特率 × 时长估算；仍无法估算时返回 +Inf，排到最后。
func (af AudioFormatInfo) estimatedSize(durationSecs float64) float64 {
	switch {
	case af.Filesize > 0:
		return af.Filesize
	case af.FilesizeApprox > 0:
		return af.FilesizeApprox
	case af.ABR > 0 && durationSecs > 0:
		return af.ABR * 1000 / 8 * durationSecs // ABR 单位是 KBit/s
	default:
		return math.Inf(1)
	}
}

// retrieveAudioFormatIDs 从 goutubedl 返回的格式列表中筛选纯音频格式，
// 按文件大小升序排列，返回格式 ID 列表（最小尺寸优先）。
// allowed 不为空时，只保留其中的格式（用于排除 AI 自动配音音轨，见 originalAudioFormatIDs）。
// durationSecs 是视频时长，用于在缺少文件大小时按比特率估算。
func retrieveAudioFormatIDs(formats []goutubedl.Format, allowed map[string]bool, durationSecs float64) []string {
	var audioFormats []AudioFormatInfo
	for _, f := range formats {
		log.Debugf("FormatID:%s, Ext:%s, ACodec:%s, VCodec:%s, ABR:%.0f, FPS:%.0f, Filesize:%.0f, FilesizeApprox:%.0f, Note:%s",
			f.FormatID, f.Ext, f.ACodec, f.VCodec, f.ABR, f.FPS, f.Filesize, f.FilesizeApprox, f.FormatNote)
		if len(allowed) > 0 && !allowed[f.FormatID] {
			continue
		}
		if isAudioOnly(f.VCodec, f.ACodec) {
			audioFormats = append(audioFormats, AudioFormatInfo{
				FormatID:       f.FormatID,
				ABR:            f.ABR,
				Filesize:       f.Filesize,
				FilesizeApprox: f.FilesizeApprox,
				ACodec:         f.ACodec,
			})
		}
	}
	if len(audioFormats) == 0 {
		log.Warnf("no audio-only formats found among %d total formats", len(formats))
		return nil
	}

	// 按文件大小升序排列（最小文件优先）；大小相同时保持 yt-dlp 原有顺序
	sort.SliceStable(audioFormats, func(i, j int) bool {
		return audioFormats[i].estimatedSize(durationSecs) < audioFormats[j].estimatedSize(durationSecs)
	})

	// 提取格式 ID 列表
	var formatIDs []string
	for _, af := range audioFormats {
		log.Debugf("audio format: ID=%s, ACodec=%s, ABR=%.0f, Filesize=%.0f, FilesizeApprox=%.0f",
			af.FormatID, af.ACodec, af.ABR, af.Filesize, af.FilesizeApprox)
		formatIDs = append(formatIDs, af.FormatID)
	}

	return formatIDs
}

func DownloadYouTubeAudioToPath(delivery *Delivery) (Parcel, error) {
	var parcel Parcel
	log.Debugf("Ready to download media %s(playlistId: %s) at %s", delivery.Parcel.Url, delivery.PlaylistId, time.Now().Format(util.DateTimeFormat))
	result, err := goutubedl.New(context.Background(), delivery.Parcel.Url, goutubedl.Options{DownloadThumbnail: true})
	if err != nil {
		log.Errorf("goutubedl error:%s", err)
		return parcel, fmt.Errorf("goutubedl new error: %v, url: %s", err, delivery.Parcel.Url)
	}

	fileExtension := getFileExtension(result.Info.ACodec)
	validMediaFileName := util.FilenamifyMediaTitle(result.Info.Title + fileExtension)
	parcelFilePath := fmt.Sprintf("%s%s", util.GetYouTubeFetchBase().DownloadedFilesPath, validMediaFileName)
	thumbnailBytes, thumbErr := normalizeThumbnail(result.Info.ThumbnailBytes)
	if thumbErr != nil {
		log.Warnf("normalize thumbnail error: %v", thumbErr)
		thumbnailBytes = nil
	}
	log.Debugf("ext: %s, parcelFilePath: %s, thumbnailBytes: %v, result.Info.ACodec: %s",
		fileExtension, parcelFilePath, len(thumbnailBytes), result.Info.ACodec)
	artist, album := resolveArtistAlbum(delivery.PlaylistId, result.Info)
	parcel = GenerateParcel(
		parcelFilePath,
		result.Info.Title,
		artist,
		album,
		delivery.Parcel.Url,
		result.Info.Duration,
		thumbnailBytes,
		result.Info.FilesizeApprox)
	log.Debugf("ext: %s, title: %s, artist: %s, album: %s, url: %s, duration: %v, thumbnailBytes: %v, filesizeApprox: %v",
		fileExtension, parcel.Caption, parcel.Artist, parcel.Album, parcel.Url,
		parcel.Duration, len(parcel.ThumbnailBytes), parcel.FilesizeApprox)

	log.Debugf("ready to CREATE media file %s at %s", parcel.FilePath, time.Now().Format(util.DateTimeFormat))
	parcelFile, err := os.Create(parcel.FilePath)
	log.Debugf("media file %s CREATED at %s", parcel.FilePath, time.Now().Format(util.DateTimeFormat))
	if err != nil {
		log.Errorf("creating file error: %v", err)
		return parcel, fmt.Errorf("creating file error: %v", err)
	}

	// 从 goutubedl 获取的格式列表中筛选音频格式
	formatIDs := retrieveAudioFormatIDs(result.Info.Formats, originalAudioFormatIDs(result.RawJSON), result.Info.Duration)
	log.Infof("found %d audio format(s) for url: %s", len(formatIDs), delivery.Parcel.Url)

	var downloadedResult *goutubedl.DownloadResult
	// 按文件大小从小到大尝试下载
	for _, formatID := range formatIDs {
		downloadedResult, err = result.Download(context.Background(), formatID)
		if err == nil {
			log.Debugf("successfully selected formatID=%s at %s", formatID, time.Now().Format(util.DateTimeFormat))
			break
		}
		log.Errorf("download error with formatID %s: %s", formatID, err)
	}

	// Fallback：如果所有格式都失败，让 yt-dlp 选择最小体积的音频
	if err != nil {
		log.Warnf("all format IDs failed, falling back to yt-dlp worstaudio mode for url: %s", delivery.Parcel.Url)
		// 有多音轨时优先原声（format_note 含 original），否则退回任意最小音频
		downloadedResult, err = result.Download(context.Background(), "worstaudio[format_note*=original]/worstaudio")
	}

	if err != nil {
		log.Errorf("final download error:%s", err)
		return parcel, fmt.Errorf("goutubedl download error: %v, url: %s", err, delivery.Parcel.Url)
	}
	defer func(downloadedResult *goutubedl.DownloadResult) {
		_ = downloadedResult.Close()
	}(downloadedResult)
	log.Debugf("downloading media %s at %s", result.Info.Title, time.Now().Format(util.DateTimeFormat))

	log.Debugf("ready to COPY media file %s at %s", parcel.FilePath, time.Now().Format(util.DateTimeFormat))
	written, err := io.Copy(parcelFile, downloadedResult)
	log.Infof("media file %s DOWNLOADED & COPIED at %s", parcel.FilePath, time.Now().Format(util.DateTimeFormat))
	if err != nil {
		_ = parcelFile.Close()
		_ = os.Remove(parcel.FilePath)
		return parcel, fmt.Errorf("copy error: %s, parcel: %v, written: %v", err, parcel, written)
	}
	if err := parcelFile.Close(); err != nil {
		log.Warnf("closing downloaded file error: %v", err)
	}

	log.Printf("Title: %s, Artist: %s, Album: %s, Url: %s", parcel.Caption, parcel.Artist, parcel.Album, parcel.Url)
	parcel, err = convertToMp3AndFillMetadata(parcel)
	if err != nil {
		_ = os.Remove(parcel.FilePath)
		return Parcel{}, fmt.Errorf("convert to mp3 error: %w", err)
	}

	return parcel, nil
}

// runFfmpeg 执行 ffmpeg，失败时把 stderr 记入日志
func runFfmpeg(args []string) error {
	cmd := exec.Command("ffmpeg", args...)
	fullCommand := strings.Join(cmd.Args, " ")
	log.Printf("Executing command: %s", fullCommand)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		log.Errorf("ffmpeg error: %s, stderr: %s", err, stderr.String())
		return fmt.Errorf("ffmpeg error: %s, command: %s", err, fullCommand)
	}
	return nil
}

func convertToMp3AndFillMetadata(parcel Parcel) (Parcel, error) {
	// 生成新的文件路径，使用.mp3作为扩展名
	originalFilePath := parcel.FilePath
	newFilePath := strings.TrimSuffix(parcel.FilePath, filepath.Ext(parcel.FilePath)) + ".mp3"
	var coverTempPath string
	if len(parcel.ThumbnailBytes) > 0 {
		tempFile, err := os.CreateTemp("", "ya-cover-*.png")
		if err != nil {
			log.Warnf("create temp cover file error: %v", err)
		} else {
			writeOK := true
			if _, err := tempFile.Write(parcel.ThumbnailBytes); err != nil {
				log.Warnf("write temp cover file error: %v", err)
				writeOK = false
			}
			if err := tempFile.Close(); err != nil {
				log.Warnf("close temp cover file error: %v", err)
				writeOK = false
			}
			if writeOK {
				coverTempPath = tempFile.Name()
				defer func(name string) {
					_ = os.Remove(name)
				}(coverTempPath)
			} else {
				_ = os.Remove(tempFile.Name())
			}
		}
	}

	// 构建ffmpeg命令；音频编码参数由 mp3AudioArgs 按时长选择，保证结果能通过 Telegram 的上传上限
	buildArgs := func(audioArgs []string) []string {
		args := []string{"-y", "-i", parcel.FilePath}
		if coverTempPath != "" {
			args = append(args, "-i", coverTempPath, "-map", "0:a", "-map", "1:v")
		}
		args = append(args, audioArgs...)
		if coverTempPath != "" {
			args = append(args,
				"-codec:v", "png",
				"-disposition:v:0", "attached_pic",
				"-metadata:s:v", "title=Album cover",
				"-metadata:s:v", "comment=Cover (front)",
			)
		}
		return append(args,
			"-metadata", "artist="+parcel.Artist,
			"-metadata", "title="+util.FilenamifyMediaTitle(parcel.Caption),
			"-metadata", "album="+parcel.Album,
			"-id3v2_version", "3",
			newFilePath,
		)
	}

	allowedFileBytes := maxMp3FileBytes(len(parcel.ThumbnailBytes))
	// 封面也会嵌进 mp3，先按缩略图大小从音频预算里扣掉；实际偏差由转码后的大小检查兜底
	budget := allowedFileBytes - int64(len(parcel.ThumbnailBytes))
	capKbps := 0
	for attempt := 1; ; attempt++ {
		audioArgs, kbps, err := mp3AudioArgs(parcel.Duration, budget, capKbps)
		if err != nil {
			_ = os.Remove(newFilePath)
			return parcel, fmt.Errorf("%w, url: %s", err, parcel.Url)
		}
		if err := runFfmpeg(buildArgs(audioArgs)); err != nil {
			_ = os.Remove(newFilePath)
			return parcel, err
		}
		fileInfo, err := os.Stat(newFilePath)
		if err != nil {
			_ = os.Remove(newFilePath)
			return parcel, fmt.Errorf("stat converted file error: %w", err)
		}
		size := fileInfo.Size()
		log.Infof("mp3 converted, attempt %d, audio args %v, duration %.0fs, size %d bytes, allowed %d bytes",
			attempt, audioArgs, parcel.Duration, size, allowedFileBytes)
		if size <= allowedFileBytes {
			parcel.FilesizeApprox = float64(size)
			break
		}
		if attempt >= maxEncodeAttempts || parcel.Duration <= 0 {
			_ = os.Remove(newFilePath)
			return parcel, fmt.Errorf("%w: %d bytes after %d attempt(s), allowed %d bytes, url: %s",
				ErrAudioTooLarge, size, attempt, allowedFileBytes, parcel.Url)
		}
		if kbps > 0 {
			// CBR 的码率是确定的，仍然偏大说明封面等开销估少了：按比例缩小预算，并且码率要再降一档
			budget = int64(float64(budget) * float64(allowedFileBytes) / float64(size))
			capKbps = kbps
		} else {
			// VBR 的实际码率比估计的高：改用 CBR，码率由预算决定，且低于这次的实际码率
			capKbps = int(float64(size) * 8 / 1000 / parcel.Duration)
		}
	}

	ffprobeCmd := exec.Command("ffprobe", "-show_format", newFilePath)
	output, err := ffprobeCmd.CombinedOutput()
	if err != nil {
		log.Errorf("ffprobe error: %s", err)
		_ = os.Remove(newFilePath)
		return parcel, fmt.Errorf("ffprobe error: %s", err)
	}
	log.Printf("ffprobe output: %s", string(output))

	parcel.FilePath = newFilePath
	if err := os.Remove(originalFilePath); err != nil && !os.IsNotExist(err) {
		log.Warnf("remove original media error: %v", err)
	}
	log.Printf("ffmpeg command executed successfully, new file: %s", parcel.FilePath)

	return parcel, nil
}
func getFileExtension(mimeType string) string {
	// 简单的MimeType到文件扩展名的映射
	switch {
	case strings.Contains(mimeType, "audio/mp4"):
		return ".m4a"
	case strings.Contains(mimeType, "audio/webm"):
		return ".webm"
	case strings.Contains(mimeType, "audio/ogg"):
		return ".ogg"
	default:
		return ".mp4" // 默认情况下使用.mp4，适用于不确定的情况
	}
}

func normalizeThumbnail(thumbnail []byte) ([]byte, error) {
	if len(thumbnail) == 0 {
		return nil, nil
	}

	contentType := http.DetectContentType(thumbnail)
	if contentType == "image/jpeg" || contentType == "image/png" {
		return thumbnail, nil
	}

	srcFile, err := os.CreateTemp("", "ya-thumb-src-*")
	if err != nil {
		return nil, fmt.Errorf("create temp thumbnail source error: %w", err)
	}
	defer func(name string) {
		_ = os.Remove(name)
	}(srcFile.Name())

	if _, err = srcFile.Write(thumbnail); err != nil {
		_ = srcFile.Close()
		return nil, fmt.Errorf("write temp thumbnail source error: %w", err)
	}
	if err = srcFile.Close(); err != nil {
		return nil, fmt.Errorf("close temp thumbnail source error: %w", err)
	}

	dstFile, err := os.CreateTemp("", "ya-thumb-out-*.png")
	if err != nil {
		return nil, fmt.Errorf("create temp thumbnail output error: %w", err)
	}
	dstPath := dstFile.Name()
	_ = dstFile.Close()
	defer func(name string) {
		_ = os.Remove(name)
	}(dstPath)

	cmd := exec.Command("ffmpeg", "-y", "-i", srcFile.Name(), dstPath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err = cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg thumbnail conversion error: %w, stderr: %s", err, stderr.String())
	}

	converted, err := os.ReadFile(dstPath)
	if err != nil {
		return nil, fmt.Errorf("read converted thumbnail error: %w", err)
	}
	if len(converted) == 0 {
		return nil, fmt.Errorf("converted thumbnail is empty")
	}

	return converted, nil
}

func GenerateFetchHistory(deliveries []Delivery) []resource.HistoryProps {
	channelChatId, _ := env.GetEnvVariable(util.EnvChatIdName)
	subscriberId, _ := strconv.ParseInt(channelChatId, 10, 64)

	var playlistMap map[string][]resource.SubscriberItems
	playlistMap = make(map[string][]resource.SubscriberItems)
	for _, delivery := range deliveries {
		log.Debugf("delivery to be generated: %v", delivery)
		subscribers, ok := playlistMap[delivery.PlaylistId]
		if ok {
			log.Infof("playlist id %s FOUND from playlistMap, length: %v", delivery.PlaylistId, len(playlistMap))
			var newSubscribers []resource.SubscriberItems
			if delivery.Done {
				for _, sub := range subscribers {
					if sub.Id == subscriberId {
						sub.LastFetch = resource.FetchItems{Datetime: sub.LastFetch.Datetime, Timestamp: sub.LastFetch.Timestamp, Urls: append(sub.LastFetch.Urls, delivery.Parcel.Url)}
						newSubscribers = append(newSubscribers, sub)
					}
				}
			} else {
				log.Debugf("delivery.done FALSE: %v", delivery)
				now := time.Now()
				for _, sub := range subscribers {
					log.Debugf("sub: %v", sub)
					nextFetchTimestamp := delivery.Timestamp
					nextFetchDatetime := delivery.Datetime
					if nextFetchTimestamp == 0 {
						nextFetchTimestamp = now.Unix()
						nextFetchDatetime = now.Format(util.DateTimeFormat)
					}
					if sub.Id == subscriberId {
						sub.NextFetch = resource.FetchItems{Datetime: nextFetchDatetime, Timestamp: nextFetchTimestamp, Urls: append(sub.NextFetch.Urls, delivery.Parcel.Url)}
						newSubscribers = append(newSubscribers, sub)
					}
				}
			}
			log.Debugf("newSubscribers: %v", newSubscribers)
			playlistMap[delivery.PlaylistId] = newSubscribers
		} else {
			log.Infof("playlist id %s NOT FOUND from playlistMap: %v", delivery.PlaylistId, playlistMap)
			var urls []string
			urls = append(urls, delivery.Parcel.Url)
			var lastFetch, nextFetch resource.FetchItems
			thisFetch := resource.FetchItems{Datetime: delivery.Datetime, Timestamp: delivery.Timestamp, Urls: urls}
			if delivery.Done {
				lastFetch = thisFetch
				log.Debugf("lastFetch: %v", lastFetch)
			} else {
				nextFetch = thisFetch
				log.Debugf("nextFetch: %v", nextFetch)
			}
			subscriberItem := resource.SubscriberItems{Id: subscriberId, LastFetch: lastFetch, NextFetch: nextFetch}
			subscriberItems := []resource.SubscriberItems{subscriberItem}
			playlistMap[delivery.PlaylistId] = subscriberItems
		}
	}
	log.Debugf("playlistMap: %v", playlistMap)
	var historyPropsArray []resource.HistoryProps
	for playlistId := range playlistMap {
		historyProps := resource.HistoryProps{Id: playlistId, Subscribers: playlistMap[playlistId]}
		historyPropsArray = append(historyPropsArray, historyProps)
	}
	return historyPropsArray
}

func MergeHistoryFetchesInto(newDeliveries []Delivery) []Delivery {
	historyProps := resource.MediaHistory
	log.Debugf("newDeliveries count: %v, historyProps count: %v", len(newDeliveries), len(historyProps))
	var mergedDeliveries []Delivery
	for _, newDelivery := range newDeliveries {
		log.Debugf("newDelivery: %v", newDelivery)
		isNewPlayListId := true
		for _, historyProp := range historyProps {
			if newDelivery.PlaylistId == historyProp.Id {
				isNewPlayListId = false
				for _, sub := range historyProp.Subscribers {
					AppendDeliveries(&mergedDeliveries, sub.LastFetch, historyProp.Id, true)
					nextFetchUrls := sub.NextFetch.Urls
					if len(nextFetchUrls) > 0 {
						if util.StringSliceContains(nextFetchUrls, newDelivery.Parcel.Url) {
							log.Infof("newDelivery url %s was FOUND from history NEXT fetch urls: %v", newDelivery.Parcel.Url, nextFetchUrls)
							AppendDeliveries(&mergedDeliveries, sub.NextFetch, historyProp.Id, false)
						} else {
							log.Infof("newDelivery url %s NOT FOUND from history NEXT fetch urls: %v, add it", newDelivery.Parcel.Url, nextFetchUrls)
							mergedDeliveries = append(mergedDeliveries, newDelivery)
						}
					} else {
						log.Infof("next fetch urls EMPTY, subscribers id: %v, playlist id: %v, add it", sub.Id, historyProp.Id)
						mergedDeliveries = append(mergedDeliveries, newDelivery)
					}
				}
				break
			}
		}
		if isNewPlayListId {
			now := time.Now()
			newDelivery.Timestamp = now.Unix()
			newDelivery.Datetime = now.Format(util.DateTimeFormat)
			mergedDeliveries = append(mergedDeliveries, newDelivery)
		}
	}
	mergedDeliveriesWithoutDuplicated := RemoveDuplicatedUrlsByLoop(mergedDeliveries)
	log.Infof("merged deliveries count: %v which removed duplicated items", len(mergedDeliveriesWithoutDuplicated))
	return mergedDeliveriesWithoutDuplicated
}

func GetYouTubeVideosFromPlaylistId(playlistId string) []PlaylistMetaData {
	return []PlaylistMetaData{GetPlaylistMetaDataBy(playlistId)}
}

func GetYouTubeVideosFromPlaylists() []PlaylistMetaData {
	var playlistMetaDataArray []PlaylistMetaData
	for _, param := range util.GetYouTubeFetchBase().Params {
		playlistMetaData := GetPlaylistMetaDataBy(param.Id)
		if param.SortByPosition {
			log.Debugf("SORT the playlist:%s", param.Id)
			sort.Sort(playlistMetaData)
		}
		playlistMetaDataArray = append(playlistMetaDataArray, playlistMetaData)
	}
	return playlistMetaDataArray
}

// AssembleDeliveryFromSingleUrl 组装单视频模式的 delivery。playlistId 可为空，
// 只用来在 fetch_base.json 里查 artist/album（单视频模式不读写历史，不影响去重）
func AssembleDeliveryFromSingleUrl(url string, playlistId string) Delivery {
	parcel := Parcel{Url: url}
	return Delivery{Parcel: parcel, PlaylistId: playlistId}
}

// resolveArtistAlbum 决定音频的艺术家和专辑：优先用 fetch_base.json 里该播放列表的配置；
// 没有配置（单视频模式、未配置的播放列表）或配置里某一项为空时，那一项用 YouTube 频道名；
// 频道名也取不到才用 util.UnknownArtist
func resolveArtistAlbum(playlistId string, info goutubedl.Info) (string, string) {
	artist, album, _ := util.LookupYouTubePlaylistParams(playlistId)
	artist, album = strings.TrimSpace(artist), strings.TrimSpace(album)
	if artist != "" && album != "" {
		return artist, album
	}
	fallback := channelName(info)
	if fallback == "" {
		log.Warnf("no artist/album for playlist %q and no channel name found, use %s", playlistId, util.UnknownArtist)
		fallback = util.UnknownArtist
	} else {
		log.Infof("no artist/album for playlist %q, use channel name %q", playlistId, fallback)
	}
	if artist == "" {
		artist = fallback
	}
	if album == "" {
		album = fallback
	}
	return artist, album
}

// channelName 依次取频道名、上传者、创作者里第一个非空的
func channelName(info goutubedl.Info) string {
	for _, name := range []string{info.Channel, info.Uploader, info.Creator} {
		if name = strings.TrimSpace(name); name != "" {
			return name
		}
	}
	return ""
}

func AssembleDeliveriesFromPlaylists(playlistMetaDataArray []PlaylistMetaData) []Delivery {
	var deliveries []Delivery
	for _, playlistMetaData := range playlistMetaDataArray {
		delivery := Delivery{}
		delivery.PlaylistId = playlistMetaData.PlaylistId
		for _, playlistVideoMetaData := range playlistMetaData.PlaylistVideoMetaDataArray {
			delivery.Parcel = GenerateParcel("", "", playlistVideoMetaData.Artist,
				playlistVideoMetaData.Album, playlistVideoMetaData.RawUrl, 0.0, nil, 0.0)
			deliveries = append(deliveries, delivery)
		}
	}
	log.Infof("total incoming playlists: %v, total incoming deliveries: %v", len(playlistMetaDataArray), len(deliveries))
	return deliveries
}

func GenerateYouTubeCredentials() (YouTubeCredentials, error) {
	var err error
	var youTubeCredentials YouTubeCredentials

	youtubeKey, err := env.GetEnvVariable(util.EnvYouTubeKeyName)
	if err != nil {
		log.Errorf("%s", err)
		return youTubeCredentials, fmt.Errorf("reading env %s vars error", util.EnvYouTubeKeyName)
	}
	youTubeCredentials.Key = youtubeKey

	return youTubeCredentials, nil
}
