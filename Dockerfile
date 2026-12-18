FROM golang:1.25 as builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

RUN go build -o /out/ya main.go

# yt-dlp 解析 YouTube 需要 JS 运行时（默认只启用 deno），见 https://github.com/yt-dlp/yt-dlp/wiki/EJS
FROM denoland/deno:bin-2.9.9 AS deno

FROM debian:bookworm-slim

LABEL maintainer="fangdajiang@gmail.com"
LABEL description="YouTube 视频转音频"

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*

ENV BOT_TOKEN ${BOT_TOKEN}
ENV BOT_CHAT_ID ${BOT_CHAT_ID}
ENV CHAT_ID ${CHAT_ID}
ENV YOUTUBE_KEY ${YOUTUBE_KEY}
ENV ALICLOUD_ACCESS_KEY ${ALICLOUD_ACCESS_KEY}
ENV ALICLOUD_SECRET_KEY ${ALICLOUD_SECRET_KEY}
ENV ALICLOUD_REGION ${ALICLOUD_REGION}
ENV DOCKER_ID ${DOCKER_ID}

ENV LANG   C.UTF-8
ENV LC_ALL C.UTF-8
ENV TZ     Asia/Shanghai
RUN ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo 'Asia/Shanghai' >/etc/timezone

COPY --from=deno /deno /usr/local/bin/deno
COPY bin/dependency/yt-dlp /usr/local/sbin/
COPY bin/dependency/ffmpeg /usr/local/sbin/
COPY bin/dependency/ffprobe /usr/local/sbin/
COPY --from=builder /out/ya /app/ya

ENTRYPOINT ["/app/ya", "run", "-m", "latest"]
