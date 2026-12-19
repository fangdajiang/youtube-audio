package handler

import (
	"context"
	"encoding/json"
	"github.com/stretchr/testify/require"
	"github.com/wader/goutubedl"
	"math/rand"
	"testing"
	"time"
	"youtube-audio/pkg/util"
	"youtube-audio/pkg/util/log"
	"youtube-audio/pkg/util/myio"
	"youtube-audio/pkg/util/resource"
)

func init() {
	resource.InitResources()
	log.InitLogging()
}

func TestGetYouTubeVideosFromPlaylist(t *testing.T) {
	playlistMetaDataArray := GetYouTubeVideosFromPlaylistId("PLD_nomDtqAAc-v9CctRQEOSPXQPIy_JD2")
	var videoMetaDataArray []*PlaylistVideoMetaData
	for _, playlistMetaData := range playlistMetaDataArray {
		videoMetaDataArray = append(videoMetaDataArray, playlistMetaData.PlaylistVideoMetaDataArray...)
	}
	for _, video := range videoMetaDataArray {
		log.Debugf("id:%v, position:%v", video.VideoId, video.Position)
	}
}

func TestGetYouTubeVideosFromPlaylists(t *testing.T) {
	playlistMetaDataArray := GetYouTubeVideosFromPlaylists()
	log.Debugf("playlists count: %v", len(playlistMetaDataArray))
	var videoMetaDataArray []*PlaylistVideoMetaData
	for _, playlistMetaData := range playlistMetaDataArray {
		videoMetaDataArray = append(videoMetaDataArray, playlistMetaData.PlaylistVideoMetaDataArray...)
	}
	for _, video := range videoMetaDataArray {
		log.Debugf("id:%v, position:%v", video.VideoId, video.Position)
	}
}

func TestFlushFetchHistory(t *testing.T) {
	r := require.New(t)

	deliveries := AssembleDeliveriesFromPlaylists(GetYouTubeVideosFromPlaylists())
	r.True(len(deliveries) > 0)
	log.Debugf("count: %v, deliveries: %v", len(deliveries), deliveries)

	var tamperedDeliveries []Delivery
	for _, delivery := range deliveries {
		log.Debugf("original delivery: %v", delivery)
		rand.Seed(time.Now().UnixNano())
		delivery.Done = rand.Float32() < 0.5
		tamperedDeliveries = append(tamperedDeliveries, delivery)
	}
	for _, delivery := range tamperedDeliveries {
		log.Debugf("tampered delivery: %v", delivery)
	}

	FlushFetchHistory(deliveries)
}

func TestAssembleDeliveriesFromPlaylists(t *testing.T) {
	deliveries := AssembleDeliveriesFromPlaylists(GetYouTubeVideosFromPlaylistId("PLstzraCE5l2j_Sih-L9CoFq-r71NflIfi"))
	log.Debugf("deliveries: %v", deliveries)
}

func TestFindChannelId(t *testing.T) {
	r := require.New(t)
	svc, err := GetYouTubeService()
	r.NoError(err)

	channelAlias := "德国自干五"
	queryType := "channel"

	call := svc.Search.List(util.YouTubePart)
	call = call.Q(channelAlias).Type(queryType)
	response, err := call.Do()
	r.NoError(err)
	log.Debugf("len: %v", len(response.Items))
	for _, item := range response.Items {
		log.Debugf("channelId: %s, channelTitle: %s, description: %s, ", item.Snippet.ChannelId, item.Snippet.ChannelTitle, item.Snippet.Description)
	}

}

func TestGetVideoMetaDataArrayBy(t *testing.T) {
	r := require.New(t)

	playlistId := "PL_gom9iTTcZrCXj4niVYgAdkTbybJpQQR"

	playlistMetaData := GetPlaylistMetaDataBy(playlistId)
	maxResultsCount := util.GetYouTubePlaylistMaxResultsCount(playlistId)

	r.Len(playlistMetaData.PlaylistVideoMetaDataArray, int(maxResultsCount))

	for _, videoMetaData := range playlistMetaData.PlaylistVideoMetaDataArray {
		log.Debugf("videoMetaData position: %v", videoMetaData.Position)
	}
}

func TestRetrieveAudioFormatIDs(t *testing.T) {
	r := require.New(t)

	// 使用 goutubedl 获取视频信息
	result, err := goutubedl.New(context.Background(), "https://www.youtube.com/watch?v=Y-EX1u34E2M", goutubedl.Options{})
	r.NoError(err)

	formatIDs := retrieveAudioFormatIDs(result.Info.Formats, originalAudioFormatIDs(result.RawJSON), result.Info.Duration)
	r.True(len(formatIDs) > 0, "应至少找到一个音频格式")
	for _, id := range formatIDs {
		log.Debugf("audio formatID: %s", id)
	}
}

// 模拟有 AI 英语自动配音的中文视频（取自 PSUfeZTqenQ 某次请求的真实格式数据）：
// 英语配音 249-0 体积最小，但应选中文原声 249-1。注意编号与语言的对应每次请求都可能不同。
const multiAudioTrackJSON = `{"formats":[
{"format_id":"139-drc","vcodec":"none","acodec":"mp4a.40.5","language":"zh-Hant","language_preference":10,"filesize":22927425,"format_note":"Chinese (Traditional) original, low, DRC"},
{"format_id":"249-drc","vcodec":"none","acodec":"opus","language":"zh-Hant","language_preference":10,"filesize":22727737,"format_note":"Chinese (Traditional) original, low, DRC"},
{"format_id":"139-0","vcodec":"none","acodec":"mp4a.40.5","language":"en-US","language_preference":5,"filesize":22927834,"format_note":"English (US) (default), low"},
{"format_id":"139-1","vcodec":"none","acodec":"mp4a.40.5","language":"zh-Hant","language_preference":10,"filesize":22927425,"format_note":"Chinese (Traditional) original, low"},
{"format_id":"249-0","vcodec":"none","acodec":"opus","language":"en-US","language_preference":5,"filesize":21382435,"format_note":"English (US) (default), low"},
{"format_id":"249-1","vcodec":"none","acodec":"opus","language":"zh-Hant","language_preference":10,"filesize":22713901,"format_note":"Chinese (Traditional) original, low"},
{"format_id":"18","vcodec":"avc1","acodec":"mp4a.40.2","language":"zh-Hant","language_preference":10,"filesize":1000}
]}`

func TestRetrieveAudioFormatIDsSkipsDubbedTrack(t *testing.T) {
	r := require.New(t)

	var info struct {
		Formats []goutubedl.Format `json:"formats"`
	}
	r.NoError(json.Unmarshal([]byte(multiAudioTrackJSON), &info))

	// 不过滤时，体积最小的英语配音排第一（这就是之前拉到英语音频的原因）
	r.Equal("249-0", retrieveAudioFormatIDs(info.Formats, nil, 0)[0])

	allowed := originalAudioFormatIDs([]byte(multiAudioTrackJSON))
	r.Equal(map[string]bool{"139-drc": true, "249-drc": true, "139-1": true, "249-1": true}, allowed)
	ids := retrieveAudioFormatIDs(info.Formats, allowed, 0)
	r.Equal("249-1", ids[0], "应优先选体积最小的中文原声")
	r.ElementsMatch([]string{"249-1", "249-drc", "139-1", "139-drc"}, ids)
}

func TestOriginalAudioFormatIDsSingleTrack(t *testing.T) {
	r := require.New(t)
	single := `{"formats":[
{"format_id":"139","vcodec":"none","acodec":"mp4a.40.5","language_preference":-1},
{"format_id":"249","vcodec":"none","acodec":"opus","language_preference":-1}]}`
	r.Nil(originalAudioFormatIDs([]byte(single)))
	r.Nil(originalAudioFormatIDs(nil))
	r.Nil(originalAudioFormatIDs([]byte("not json")))
}

// 同语言的口述音轨（language_preference 为 -10）体积更小时，也应选原声
func TestOriginalAudioFormatIDsSkipsDescriptiveTrack(t *testing.T) {
	r := require.New(t)
	raw := `{"formats":[
{"format_id":"249-0","vcodec":"none","acodec":"opus","language":"zh","language_preference":-10,"filesize":100,"format_note":"Chinese descriptive, low"},
{"format_id":"249-1","vcodec":"none","acodec":"opus","language":"zh","language_preference":10,"filesize":200,"format_note":"Chinese original (default), low"}]}`
	r.Equal(map[string]bool{"249-1": true}, originalAudioFormatIDs([]byte(raw)))
}

// 缺少文件大小时按比特率 × 时长估算，不能把比特率（KBit/s）直接和字节数比较
func TestRetrieveAudioFormatIDsEstimatesMissingSize(t *testing.T) {
	r := require.New(t)
	formats := []goutubedl.Format{
		{FormatID: "unknown", VCodec: "none", ACodec: "opus"},
		{FormatID: "233", VCodec: "none", ACodec: "mp4a.40.5", ABR: 48},         // 3600 秒约 21.6MB
		{FormatID: "249", VCodec: "none", ACodec: "opus", Filesize: 20_000_000}, // 20MB
		{FormatID: "140", VCodec: "none", ACodec: "mp4a.40.2", FilesizeApprox: 60_000_000},
	}
	r.Equal([]string{"249", "233", "140", "unknown"}, retrieveAudioFormatIDs(formats, nil, 3600))
	// 时长未知时，只有比特率的格式无法估算，排到最后
	r.Equal([]string{"249", "140", "unknown", "233"}, retrieveAudioFormatIDs(formats, nil, 0))
}

func TestDownloadYouTubeAudioToPath(t *testing.T) {
	r := require.New(t)

	de := AssembleDeliveryFromSingleUrl("https://www.youtube.com/watch?v=gqVnTo7aLEE", "")
	parcel, err := DownloadYouTubeAudioToPath(&de)
	r.NoError(err)
	r.Equal("摸着石头过河，后来呢？/王剑每日观察/短视频", parcel.Caption)

	myio.Cleanup(parcel.FilePath)
}

func TestMergeHistoryFetchesInto(t *testing.T) {
	deliveries := MergeHistoryFetchesInto(AssembleDeliveriesFromPlaylists(GetYouTubeVideosFromPlaylists()))
	log.Debugf("merged deliveries: %v", deliveries)
}

func Test_convertToMp3AndFillMetadata(t *testing.T) {
	// 创建一个临时文件路径
	filePath := "/Users/fangdajiang/Desktop/test.mp4"
	caption := "摸着石头过河"
	artist := "FDJ"
	album := "千钧一发"
	parcel = GenerateParcel(filePath, caption, artist, album, "mediaUrl", 111.0, nil, 0.0)

	// 测试ffmpeg命令成功执行的情况
	parcel, _ = convertToMp3AndFillMetadata(parcel)
	log.Debugf("parcel: %v", parcel)

}
