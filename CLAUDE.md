# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

YouTube Audio is a Go CLI application that automatically downloads YouTube videos as audio files and sends them to Telegram channels. It integrates with YouTube Data API for playlist management and Telegram Bot API for content delivery. The application supports scheduled fetching from playlists and on-demand single video processing.

## Architecture Overview

### Core Components

**CLI Layer (`cmd/`)**
- `ya.go`: Root Cobra command with config initialization and JSON logging support
- `run.go`: Main execution logic with three modes: `latest`, `single`, `playlist`
- `version.go`: Version information with JSON output option

**Handler Layer (`pkg/handler/`)**
- `fetcher.go`: YouTube API integration, video downloading via yt-dlp/goutubedl, audio conversion with ffmpeg
- `deliveryman.go`: Telegram Bot API integration, audio file delivery, delivery state management

**Resource Management (`pkg/util/resource/`)**
- Manages external JSON configurations from Alicloud OSS
- `fetch_base.json`: Playlist configurations, download paths, metadata
- `fetch_history.json`: Tracks processed videos to prevent duplicates

**Utility Modules (`pkg/util/`)**
- `env/`: Environment variable handling for credentials
- `oss/`: Alicloud OSS integration for config storage
- `db/`: Database connectivity (optional feature)
- `log/`: Structured logging with JSON format support
- `myio/`: File operations and cleanup utilities

**Reporter (`pkg/reporter/`)**
- Tracks processing statistics (successful/failed fetches)
- Generates summary reports sent to Telegram

### Data Flow

1. **Initialization**: Load configurations from OSS, parse fetch_base.json for playlists
2. **Fetching**: Query YouTube API for latest videos, compare against fetch_history.json
3. **Processing**: Download audio via yt-dlp, convert to MP3 with metadata using ffmpeg
4. **Delivery**: Send audio files to Telegram channel with thumbnail and metadata
5. **Tracking**: Update fetch_history.json with processed videos, send summary report

### External Dependencies

- **yt-dlp**: Video/audio downloading (binary in `bin/dependency/`, kept up to date on the VPS by `/root/update-yt-dlp.sh`)
- **deno**: JavaScript runtime yt-dlp needs to solve YouTube's JS challenges; copied into the image from `denoland/deno:bin-<version>` (pinned in the Dockerfile, bump it by hand)
- **ffmpeg/ffprobe**: Audio conversion and metadata handling (binaries in `bin/dependency/`)
- **YouTube Data API**: Playlist and video metadata retrieval
- **Telegram Bot API**: Audio file delivery to channels
- **Alicloud OSS**: Configuration storage and logging

## Development Commands

### Build
```bash
# Standard build
go build -o bin/ya main.go

# Cross-compile for Linux (required for ARM-based development machines)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/ya main.go
```

### Testing
```bash
# Run all tests
go test ./...

# Run tests for specific package
go test ./pkg/handler/
go test ./pkg/util/
```

### Running
```bash
# Set required environment variables first:
# BOT_TOKEN, BOT_CHAT_ID, CHAT_ID, YOUTUBE_KEY, ALICLOUD_ACCESS_KEY, ALICLOUD_SECRET_KEY

# Process latest videos from configured playlists
go run main.go run -m latest

# Process single YouTube video (watch?v=, youtu.be/, /shorts/, /live/ links are accepted)
go run main.go run -m single https://www.youtube.com/watch?v=xxx
# Artist/album come from fetch_base.json for --playlist (or the link's list= parameter),
# otherwise from the YouTube channel name
go run main.go run -m single https://www.youtube.com/watch?v=xxx --playlist PLxxx

# Process entire playlist
go run main.go run -m playlist https://www.youtube.com/playlist?list=xxx

# Enable JSON logging
go run main.go run -m latest --log-as-json
```

### Docker
```bash
# Build Docker image
docker build -t youtube-audio:latest -f ./Dockerfile .

# Run with environment variables (an env file with BOT_TOKEN, BOT_CHAT_ID, CHAT_ID,
# YOUTUBE_KEY, ALICLOUD_ACCESS_KEY, ALICLOUD_SECRET_KEY, one KEY=value per line)
docker run --rm --network host \
  -v /root/yt-dlp.conf:/etc/yt-dlp.conf:ro \
  --env-file /root/youtube-audio.env \
  youtube-audio:latest

# Process one video (can be repeated: single mode neither reads nor writes fetch history;
# add --playlist PLxxx to use that playlist's artist/album from fetch_base.json)
docker run --rm --network host \
  -v /root/yt-dlp.conf:/etc/yt-dlp.conf:ro \
  --env-file /root/youtube-audio.env \
  --entrypoint /app/ya youtube-audio:latest run -m single https://www.youtube.com/watch?v=xxx
```

### Production deployment (VPS)

- Cron runs `/root/youtube-audio.sh` every 3 hours; `/root/update-yt-dlp.sh` (daily) rebuilds the image with the latest yt-dlp and bumps the image tag in `youtube-audio.sh`.
- YouTube blocks the VPS's own IPs ("Sign in to confirm you're not a bot" / HTTP 403), so yt-dlp goes through Cloudflare WARP in proxy mode (`warp-cli --accept-tos mode proxy`, SOCKS5 on `127.0.0.1:40000`).
- `/root/yt-dlp.conf` (mounted as `/etc/yt-dlp.conf`, read because goutubedl does not pass `--ignore-config`) holds `--proxy socks5://127.0.0.1:40000`; `--network host` is required so the container can reach the proxy on the host's loopback. Only yt-dlp uses the proxy.
- `youtube-audio.sh` checks the WARP proxy before each run and reconnects it if needed.
- If WARP's IPs get blocked too, add `--cookies` to `/root/yt-dlp.conf` (no code change needed).

## Configuration Management

The application relies on two external JSON files stored in Alicloud OSS:

- `fetch_base.json`: Defines YouTube playlists to monitor, download paths, and metadata
- `fetch_history.json`: Tracks processing history to prevent duplicate downloads

These files are loaded at runtime via OSS API. Local development requires valid Alicloud credentials and access to the configured OSS bucket.

## Environment Variables

Required for all operations:
- `BOT_TOKEN`: Telegram bot token
- `BOT_CHAT_ID`: Telegram bot chat ID for alerts
- `CHAT_ID`: Telegram channel ID for audio delivery
- `YOUTUBE_KEY`: YouTube Data API key
- `ALICLOUD_ACCESS_KEY`: OSS access credentials
- `ALICLOUD_SECRET_KEY`: OSS secret credentials

## Key Implementation Notes

- The application uses goroutines for concurrent video processing
- ffmpeg conversion includes metadata tagging (artist, title, album)
- Telegram Bot API's 50MB upload limit is enforced during processing: the mp3 bitrate is chosen from the video duration (`mp3AudioArgs` in `pkg/handler/audio_size.go`: VBR q6 when it fits, otherwise CBR down to 16k, mono at 64k and below), the result is size-checked and re-encoded lower if needed; audio that still cannot fit is given up (one warning, marked done in history) instead of being retried every run
- Audio quality is configurable via QualityScaleFrom0To9 constant (currently set to "6")
- History tracking prevents reprocessing videos within 48-hour windows
- Failed operations trigger warning messages to the Telegram bot chat
- Some videos carry YouTube's AI auto-dubbed audio tracks (e.g. English on a Chinese video); format IDs like `249-0`/`249-1` are not stable across requests, so the original track is chosen by yt-dlp's `language_preference` (original = 10), see `originalAudioFormatIDs` in `pkg/handler/fetcher.go`
- Tests in `pkg/handler` load resources from OSS in `init()`, so even the pure-logic tests need valid Alicloud credentials to run cleanly