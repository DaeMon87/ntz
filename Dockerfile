FROM golang:1.23.4-alpine3.21 AS build-stage

ARG GITHUB_TOKEN=""
ENV GITHUB_TOKEN=$GITHUB_TOKEN

# Setup GIT
RUN apk update
RUN apk add git

RUN git config \
    --global \
    url."https://${GITHUB_TOKEN}:x-oauth-basic@github.com/".insteadOf "https://github.com/"

RUN mkdir /go/ntz
WORKDIR /go/ntz

# Copy src code
ADD . ./

# install all dependencies
#RUN go mod download
RUN go get github.com/DaeMon87/ntz

# Build Application
RUN go build -o Ntz.exe ./

# Create final application image
FROM alpine:latest AS runtime-stage

# install youtube downloader
RUN apk -U add yt-dlp

# install ffmpeg executables
COPY --from=mwader/static-ffmpeg:7.1 /ffmpeg /usr/local/bin/
COPY --from=mwader/static-ffmpeg:7.1 /ffprobe /usr/local/bin/

# Copy application to final image
COPY --from=build-stage /go/ntz/Ntz.exe ./Ntz.exe
COPY --from=build-stage /go/ntz/assets ./assets
COPY --from=build-stage /go/ntz/config ./config
EXPOSE 8080

ENTRYPOINT [ "/Ntz.exe" ]
