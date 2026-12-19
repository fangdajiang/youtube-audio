package util

import (
	mapset "github.com/deckarep/golang-set"
	"github.com/flytam/filenamify"
	"strings"
	"time"
	"youtube-audio/pkg/util/log"
	"youtube-audio/pkg/util/resource"
)

const (
	DateTimeFormat                        string = "2006-01-02 15:04:05"
	YouTubeDateTimeFormat                 string = "2006-01-02T15:04:05Z"
	EnvTokenName                          string = "BOT_TOKEN"
	EnvChatIdName                         string = "CHAT_ID"
	EnvBotChatIdName                      string = "BOT_CHAT_ID"
	EnvYouTubeKeyName                     string = "YOUTUBE_KEY"
	IllegalCharacterReplacementInFilename string = "_"
	FilenameMaxLength                     int    = 120
	FilenameMaxBytesLength                int    = 200
	UploadAudioMaxLength                  int64  = 52428800
	YouTubeDefaultMaxResults              int64  = 3
	FetchYouTubeMaxResultsLimit           int64  = 15
	FetchBlockMaxUrlsLimit                int    = 10
	FailedToSendAudioWarningTemplate      string = "FAILED TO SEND AUDIO %s TO THE CHANNEL"
	FailedToFetchAudioWarningTemplate     string = "FAILED TO FETCH AUDIO %v"
	FileNotExistWarningTemplate           string = "FILE NOT EXIST: *%s*"
	EmptyFilePathWarningTemplate          string = "EMPTY FILE PATH: *%s*"
	InvalidFileSizeWarningTemplate        string = "INVALID FILE SIZE: *%s*"
	AudioTooLargeWarningTemplate          string = "AUDIO TOO LARGE: *%s*"
	GaveUpAudioWarningTemplate            string = "GAVE UP AUDIO %s, WILL NOT RETRY: %v"
)

var YouTubePart = []string{"snippet"}

//func UploadLog2Oss() {
//	oss.Upload2Oss(log.LoggingFilePath)
//}

func StringSliceContains(sl []string, s string) bool {
	sl2 := StringSlice2Interface(sl)
	set := mapset.NewSetFromSlice(sl2)
	return set.Contains(s)
}

func StringSlice2Interface(sl []string) []interface{} {
	sl2 := make([]interface{}, 0)
	for _, str := range sl {
		sl2 = append(sl2, str)
	}
	return sl2
}

func DeleteSliceElms(sl []resource.HistoryProps, elms ...resource.HistoryProps) []resource.HistoryProps {
	if len(sl) == 0 || len(elms) == 0 {
		return sl
	}
	// 先将元素转为 set
	m := make(map[string]resource.HistoryProps)
	for _, v := range elms {
		m[v.Id] = resource.HistoryProps{}
	}
	// 过滤掉指定元素
	res := make([]resource.HistoryProps, 0, len(sl))
	for _, v := range sl {
		if _, ok := m[v.Id]; !ok {
			res = append(res, v)
		}
	}
	return res
}

func GetYouTubeFetchBase() resource.BaseProps {
	youtube := resource.BaseProps{}
	for _, cp := range resource.MediaBase {
		if cp.Owner == "YouTube" {
			youtube = cp
			break
		}
		continue
	}
	if youtube.Owner == "" {
		log.Fatalf("getting youtube playlists from json error, util.MediaBase:%v", resource.MediaBase)
	}
	return youtube
}

func GetYouTubePlaylistMaxResultsCount(playlistId string) int64 {
	youtube := GetYouTubeFetchBase()
	for _, scope := range youtube.Params {
		if scope.Id == playlistId {
			maxResults := scope.MaxResultsCount
			if maxResults <= 0 || maxResults > FetchYouTubeMaxResultsLimit {
				log.Errorf("illegal maxResults error:%v", maxResults)
				maxResults = YouTubeDefaultMaxResults
			}
			return maxResults
		}
	}
	if youtube.Owner == "" {
		log.Errorf("getting youtube playlist max results count from json error, scopes:%v", youtube.Params)
	}
	return YouTubeDefaultMaxResults
}

// UnknownArtist 是查不到艺术家/专辑时的兜底值
const UnknownArtist = "UNKNOWN ARTIST"

// LookupYouTubePlaylistParams 在 fetch_base.json 的 params 里查找播放列表的 artist/album，找不到时 ok 为 false
func LookupYouTubePlaylistParams(playlistId string) (artist string, album string, ok bool) {
	if playlistId == "" {
		return "", "", false
	}
	for _, scope := range GetYouTubeFetchBase().Params {
		if scope.Id == playlistId {
			return scope.Artist, scope.Album, true
		}
	}
	return "", "", false
}

func GetYouTubePlaylistArtist(playlistId string) string {
	return GetYouTubePlaylistField(playlistId, "Artist")
}
func GetYouTubePlaylistAlbum(playlistId string) string {
	return GetYouTubePlaylistField(playlistId, "Album")
}
func GetYouTubePlaylistField(playlistId string, field string) string {
	youtube := GetYouTubeFetchBase()
	log.Printf("playlistId: %s, field: %s, youtube.Params: %v", playlistId, field, youtube.Params)
	for _, scope := range youtube.Params {
		if scope.Id == playlistId {
			if field == "Artist" {
				return scope.Artist
			} else if field == "Album" {
				return scope.Album
			}
		}
	}
	if youtube.Owner == "" {
		log.Errorf("getting youtube playlist field from json error, scopes:%v", youtube.Params)
	}
	return UnknownArtist
}

func GetLocalDateTime(formattedDateTime string) string {
	youtubeTime, err := time.Parse(YouTubeDateTimeFormat, formattedDateTime)
	if err != nil {
		log.Errorf("parse youtube datetime error:%s, formattedDateTime: %s with format: %s", err, formattedDateTime, YouTubeDateTimeFormat)
		return formattedDateTime
	}
	loc, _ := time.LoadLocation("Asia/Shanghai")
	return youtubeTime.In(loc).Format(DateTimeFormat)
}

func MakeYouTubeRawUrl(videoId string) string {
	return GetYouTubeFetchBase().PrefixUrl + videoId
}

func FilenamifyMediaTitle(title string) string {
	log.Debugf("rawMediaTitle %s, length: %v", title, len(title))
	validMediaFileName, err := filenamify.Filenamify(title, filenamify.Options{
		Replacement: IllegalCharacterReplacementInFilename,
		MaxLength:   FilenameMaxLength,
	})
	if err != nil {
		log.Errorf("convert raw media title {%s} to a valid file name error:%s", title, err)
		return "CONVERT_ERROR"
	}
	validMediaFileName = strings.ReplaceAll(validMediaFileName, "#", IllegalCharacterReplacementInFilename)
	validMediaFileName = strings.ReplaceAll(validMediaFileName, " ", "")

	// 按字节数截断，确保不超过文件系统限制（255 字节）
	// 预留 55 字节给路径前缀和扩展名（如 .mp4、.mp3）
	validMediaFileName = truncateToByteLength(validMediaFileName, FilenameMaxBytesLength)

	return validMediaFileName
}

// truncateToByteLength 在 UTF-8 字符边界处截断字符串，确保不超过 maxBytes 字节
func truncateToByteLength(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	// 按完整 rune 逐个累加，避免截断到 UTF-8 多字节序列中间
	byteCount := 0
	for i, r := range s {
		runeLen := len(string(r))
		if byteCount+runeLen > maxBytes {
			return s[:i]
		}
		byteCount += runeLen
	}
	return s
}
