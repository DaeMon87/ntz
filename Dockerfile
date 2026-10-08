ARG NODE_VERSION=24.7.0-alpine
RG GO_VERSION=1.26-alpine
ARG FINAL_VERSION=latest

# =========================================
# Stage 1: Build the React.js Application
# =========================================
FROM node:${NODE_VERSION} AS react-builder

WORKDIR /app

COPY package.json package-lock.json esbuild.js ./
RUN --mount=type=cache,target=/root/.npm npm ci

COPY frontend ./frontend
COPY public ./public
RUN npm run dev

# =========================================
# Stage 2: Build the Go Application
# =========================================
FROM golang:${GO_VERSION} AS go-build-stage

# Optional overrides; when unset, Makefile derives values from .git
ARG VERSION
ARG COMMIT_SHA

RUN apk --no-cache add make git

WORKDIR /src

# Local sibling module provided via compose/build additional_contexts
COPY --from=coretoolkit . /deps/coretoolkit

COPY .git ./.git
COPY Makefile go.mod go.sum ./
COPY main.go ./
COPY src ./src

# Use Makefile `build` so Version/CommitSHA ldflags match local builds.
# Unset empty ARGs so Makefile `?=` can derive values from git.
RUN go mod edit -replace=github.com/DaeMon87/coretoolkit=/deps/coretoolkit \
	&& go mod download \
	&& ver="${VERSION}" \
	&& sha="${COMMIT_SHA}" \
	&& unset VERSION COMMIT_SHA \
	&& if [ -n "${ver}" ]; then \
		CGO_ENABLED=0 make build VERSION="${ver}" COMMIT_SHA="${sha}"; \
	else \
		CGO_ENABLED=0 make build; \
	fi

# =========================================
# Stage 3: Final runtime image
# =========================================
FROM alpine:${FINAL_VERSION} AS runtime-stage

RUN apk --no-cache add ca-certificates python3 curl \
	&& curl -fsSL -o /usr/bin/yt-dlp \
		https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp \
	&& chmod a+rx /usr/bin/yt-dlp \
	&& apk del curl \
	&& adduser -D -H -u 10001 appuser

COPY --from=mwader/static-ffmpeg:7.1 /ffmpeg /usr/local/bin/
COPY --from=mwader/static-ffmpeg:7.1 /ffprobe /usr/local/bin/

WORKDIR /app

COPY --from=go-build-stage /src/output/Ntz.exe ./Ntz.exe
COPY assets ./assets
COPY config ./config
COPY views ./views
COPY --from=react-builder /app/public ./public

RUN chown -R appuser:appuser /app
USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/Ntz.exe"]
