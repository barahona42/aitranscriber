FROM golang:1.25.3-alpine AS golang-builder
RUN apk add --no-cache build-base binutils-gold
RUN apk cache clean --purge

FROM golang-builder AS builder-downloader
WORKDIR /downloader
ENV CGO_ENABLED=1
ADD . .
RUN --mount=type=cache,target=/go/pkg/mod go mod download
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -ldflags "-X 'main.BuildVersion=$(date)'" -o /var/build/downloader ./cmd/downloader/

# TODO: set the user of the process so mounts aren't owned by root
FROM alpine AS downloader
RUN apk add --no-cache ffmpeg python3 sqlite
ADD https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp /usr/local/bin/yt-dlp
RUN chmod +x /usr/local/bin/yt-dlp && yt-dlp --version
RUN apk cache clean --purge
COPY --from=builder-downloader /var/build/downloader /usr/local/bin/downloader
RUN chmod +x /usr/local/bin/downloader
ENV SERVER_ADDRESS=0.0.0.0
ENV SERVER_PORT=8080
ENV YTDL_DIR=/var/downloader/ytdl
ENV JOBSDB_FILE=/var/downloader/jobs.db
CMD [ "/usr/local/bin/downloader" ]