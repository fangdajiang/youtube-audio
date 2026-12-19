package reporter

import (
	"sync"
	"time"
	"youtube-audio/pkg/util"
	"youtube-audio/pkg/util/log"
)

type GeneralStats struct {
	StartDatetime   string
	StartTimestamp  int64
	DurationSecs    int64
	SuccessfulFetch int64
	FailedFetch     int64
}

var BriefSummary = GeneralStats{}

// statsMu 保护计数器：多个视频在不同的 goroutine 里并发处理，会同时累加
var statsMu sync.Mutex

// AddSuccessfulFetch 记一次成功推送，可在多个 goroutine 里并发调用
func AddSuccessfulFetch() {
	statsMu.Lock()
	defer statsMu.Unlock()
	BriefSummary.SuccessfulFetch++
}

// AddFailedFetch 记一次失败，可在多个 goroutine 里并发调用
func AddFailedFetch() {
	statsMu.Lock()
	defer statsMu.Unlock()
	BriefSummary.FailedFetch++
}

const (
	SummaryReportTemplate string = "Brief Summary: \n start at: %v\n duration seconds: %v\n successful fetch: %v\n failed fetch: %v"
)

func InitGeneralStats() {
	now := time.Now()
	BriefSummary.StartDatetime = now.Format(util.DateTimeFormat)
	BriefSummary.StartTimestamp = now.Unix()
}

func EndGeneralStats() {
	now := time.Now()
	BriefSummary.DurationSecs = now.Unix() - BriefSummary.StartTimestamp
	log.Infof("BriefSummary: %v", BriefSummary)
}
