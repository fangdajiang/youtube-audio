package cmd

import (
	"fmt"
	"math/rand"
	"testing"
	"time"
	"youtube-audio/pkg/handler"

	"github.com/stretchr/testify/require"
)

// 用 go test -race 运行可以发现并发写入问题；这里同时检查结果不丢、不乱序
func TestProcessDeliveriesKeepsEveryResult(t *testing.T) {
	r := require.New(t)
	var deliveries []handler.Delivery
	for i := 0; i < 50; i++ {
		deliveries = append(deliveries, handler.Delivery{Parcel: handler.Parcel{Url: fmt.Sprintf("https://www.youtube.com/watch?v=%011d", i)}})
	}
	deliveries[3].Done = true // 已处理过的也要原样保留

	updated := processDeliveries(deliveries, func(de *handler.Delivery) {
		time.Sleep(time.Duration(rand.Intn(3)) * time.Millisecond)
		de.Done = true
		de.Timestamp = 1
	})

	r.Len(updated, len(deliveries))
	for i, de := range updated {
		r.Equal(deliveries[i].Parcel.Url, de.Parcel.Url)
		r.True(de.Done)
		r.EqualValues(1, de.Timestamp)
	}
	r.False(deliveries[0].Done, "输入切片不应被修改")
	r.Empty(processDeliveries(nil, func(*handler.Delivery) {}))
}
