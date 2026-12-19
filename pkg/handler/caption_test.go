package handler

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildAudioCaption(t *testing.T) {
	r := require.New(t)
	url := "https://www.youtube.com/watch?v=jHzECZY_UDE"

	// 普通标题不变
	r.Equal(`<a href="https://www.youtube.com/watch?v=jHzECZY_UDE">新闻茶座：2027年的台海风云/王剑每日观察</a>`,
		buildAudioCaption(url, "新闻茶座：2027年的台海风云/王剑每日观察"))

	// <、>、&、引号都要转义，否则 Telegram 按 HTML 解析时会拒收整条消息
	r.Equal(`<a href="https://www.youtube.com/watch?v=jHzECZY_UDE">Q&amp;A：&lt;独家&gt; &#34;访谈&#34; It&#39;s</a>`,
		buildAudioCaption(url, `Q&A：<独家> "访谈" It's`))

	// 链接里的 & 和引号也要转义，不能破坏 href 属性
	r.Equal(`<a href="https://www.youtube.com/watch?v=x&amp;t=&#34;1&#34;">t</a>`,
		buildAudioCaption(`https://www.youtube.com/watch?v=x&t="1"`, "t"))
}
