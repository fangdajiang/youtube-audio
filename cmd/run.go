package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"strings"
	"sync"
	"time"
	"youtube-audio/pkg/handler"
	"youtube-audio/pkg/reporter"
	"youtube-audio/pkg/util"
	"youtube-audio/pkg/util/log"
	"youtube-audio/pkg/util/resource"
)

const (
	YOUTUBE_PLAYLIST_PREFIX_URL string = "https://www.youtube.com/playlist?list="
)

var (
	mode           string
	playlistIdFlag string
)

var RunCmd = &cobra.Command{
	Use:   "run",
	Short: "Process YouTube Playlists according to fetch_base.json.",
	Example: `
# Start to process YouTube Playlists.
ya run -m single YOUTUBE_URL
ya run -m single YOUTUBE_URL --playlist PLAYLIST_ID
ya run -m latest
ya run -m playlist YOUTUBE_PLAYLIST_URL
`,
	Run: func(cmd *cobra.Command, args []string) {
		if mode == "" || (mode != "" && mode != "latest" && mode != "single" && mode != "playlist") {
			_, err := fmt.Fprintf(os.Stdout, "An invalid mode was specified.\n")
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
			os.Exit(1)
		}
		if playlistIdFlag != "" && mode != "single" {
			fmt.Printf("--playlist only works with -m single\n")
			os.Exit(1)
		}
		initSetting()
		switch mode {
		case "latest":
			log.Infof("Start fetching, converting, sending... from %s\n", time.Now().Format(util.DateTimeFormat))

			incomingDeliveries := handler.AssembleDeliveriesFromPlaylists(handler.GetYouTubeVideosFromPlaylists())
			mergedDeliveries := handler.MergeHistoryFetchesInto(incomingDeliveries)
			for _, delivery := range mergedDeliveries {
				log.Debugf("merged delivery: %v", delivery)
			}
			process(mergedDeliveries)
		case "playlist":
			if len(args) == 0 {
				fmt.Printf("YouTube Playlist Url Not Specified\n")
				os.Exit(1)
			}
			url := args[0]
			if strings.HasPrefix(url, YOUTUBE_PLAYLIST_PREFIX_URL) {
				log.Infof("processing one PLAYLIST url: %v", url)
				playlistId := strings.TrimPrefix(url, YOUTUBE_PLAYLIST_PREFIX_URL)
				if len(playlistId) < 20 {
					fmt.Printf("Invalid Playlist Id's length of YouTube Playlist Url\n")
					os.Exit(1)
				}
				playlistMetaData := handler.GetYouTubeVideosFromPlaylistId(playlistId)
				incomingDeliveries := handler.AssembleDeliveriesFromPlaylists(playlistMetaData)
				process(incomingDeliveries)
			} else {
				fmt.Printf("Invalid YouTube Playlist Url Format\n")
				os.Exit(1)
			}
		case "single":
			if len(args) == 0 {
				fmt.Printf("YouTube Url Not Specified\n")
				os.Exit(1)
			}
			videoId, listId, ok := util.ParseYouTubeVideoUrl(args[0])
			if !ok {
				fmt.Printf("Invalid YouTube Url Format\n")
				os.Exit(1)
			}
			// artist/album 优先取 --playlist 指定的播放列表配置，其次取链接里的 list 参数，都没有配置时用频道名
			playlistId := playlistIdFlag
			if playlistId == "" {
				playlistId = listId
			}
			// 规范成 watch?v=ID，去掉 list、t 等参数，标题链接更干净
			de := handler.AssembleDeliveryFromSingleUrl(util.MakeYouTubeRawUrl(videoId), playlistId)
			log.Infof("processing one SINGLE url: %v", de)
			handler.ProcessOneVideo(&de)
		default:
			os.Exit(1)
		}
	},
}

func process(deliveries []handler.Delivery) {
	updatedDeliveries := processDeliveries(deliveries, handler.ProcessOneVideo)
	reporter.EndGeneralStats()
	handler.SendSummary()
	for _, delivery := range updatedDeliveries {
		log.Debugf("processed delivery: %v", delivery)
	}
	handler.FlushFetchHistory(updatedDeliveries)
	//util.UploadLog2Oss()
}

// processDeliveries 为每个 delivery 起一个 goroutine 并发处理，全部结束后按输入顺序返回处理结果。
// 每个 goroutine 只改自己下标的元素，不用加锁；原先多个 goroutine 同时 append 到同一个切片，
// 偶尔会丢掉一条结果，推送过的视频没写进历史，下一轮就会重复推送
func processDeliveries(deliveries []handler.Delivery, processOne func(*handler.Delivery)) []handler.Delivery {
	updated := make([]handler.Delivery, len(deliveries))
	copy(updated, deliveries)
	var wg sync.WaitGroup
	for i := range updated {
		wg.Add(1)
		go func(i int, de *handler.Delivery) {
			defer wg.Done()
			log.Debugf("processing video %d: %v", i, *de)
			processOne(de)
		}(i, &updated[i])
	}
	wg.Wait()
	return updated
}

func initSetting() {
	log.InitLogging()
	resource.InitResources()
	log.Infof("base[0]: %v", resource.MediaBase[0])
	log.Infof("history[0]: %v", resource.MediaHistory[0])
	reporter.InitGeneralStats()
}

func init() {
	RunCmd.Flags().StringVarP(&mode, "mode", "m", "", "Mode for running: latest or single or playlist.")
	RunCmd.Flags().StringVarP(&playlistIdFlag, "playlist", "p", "", "Single mode only: use artist/album of this playlist from fetch_base.json (defaults to the url's list parameter; falls back to the YouTube channel name).")
	RunCmd.Flags().BoolP("help", "h", false, "Print this help message.")
	_ = RunCmd.MarkFlagRequired("mode")
	RootCmd.AddCommand(RunCmd)
}
