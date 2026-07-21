ARG NODE_VERSION=24.7.0-alpine
ARG GO_VERSION=1.23.4-alpine3.21
ARG FINAL_VERSION=latest

# =========================================
# Stage 1: Build the React.js Application
# =========================================

# Use a lightweight Node.js image for building (customizable via ARG)
FROM node:${NODE_VERSION} AS react-builder

WORKDIR /app

# Copy package-related files first to leverage Docker's caching mechanism
COPY package.json package-lock.json esbuild.js ./

# Install project dependencies using npm ci (ensures a clean, reproducible install)
RUN --mount=type=cache,target=/root/.npm npm ci

# Copy the rest of the application source code into the container
ADD . ./

# Build the React.js application
RUN npm run dev

# =========================================
# Stage 2: Build the GO Application
# =========================================
FROM golang:${GO_VERSION} AS go-build-stage

ARG GITHUB_TOKEN=""
ENV GITHUB_TOKEN=$GITHUB_TOKEN

# Setup GIT
#RUN apk update
RUN apk --no-cache --update add --virtual build-dependencies --allow-untrusted
RUN apk --no-cache --allow-untrusted add git

RUN git config --global http.extraheader "PRIVATE-TOKEN: <token>"
RUN git config --global url."git@github.com/".insteadOf "https://github.com/"

RUN export GOPRIVATE=*.github.com
#RUN git config \
#    --global \
#    url."https://${GITHUB_TOKEN}:x-oauth-basic@github.com/".insteadOf "https://github.com/"

RUN mkdir /go/ntz
WORKDIR /go/ntz

# Copy src code
COPY --from=react-builder /app ./

# install all dependencies
#RUN go mod download
RUN go get github.com/DaeMon87/ntz

# Build Application
RUN go build -o Ntz.exe ./

# =========================================
# Stage 3: Build Final Execution image
# =========================================
FROM alpine:${FINAL_VERSION} AS runtime-stage

# install youtube downloader
#RUN apk -U add yt-dlp

# install ffmpeg executables
COPY --from=mwader/static-ffmpeg:7.1 /ffmpeg /usr/local/bin/
COPY --from=mwader/static-ffmpeg:7.1 /ffprobe /usr/local/bin/

# Copy application to final image
COPY --from=go-build-stage /go/ntz/Ntz.exe ./Ntz.exe
COPY --from=go-build-stage /go/ntz/assets ./assets
COPY --from=go-build-stage /go/ntz/config ./config
COPY --from=react-builder /app/public ./public
COPY --from=react-builder /app/views ./views
COPY --from=react-builder /app/frontend ./frontend

EXPOSE 8080

ENTRYPOINT [ "/Ntz.exe" ]
