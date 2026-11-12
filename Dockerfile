ARG NODE_VERSION=24.7.0-alpine
ARG GO_VERSION=1.26-alpine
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
# Stage 2: Shared Go build context
# =========================================
FROM golang:${GO_VERSION} AS go-base

RUN apk --no-cache add make git

WORKDIR /src

ENV GOPRIVATE=github.com/DaeMon87/*

COPY .git ./.git
COPY Makefile go.mod go.sum ./
COPY src ./src

# =========================================
# Stage 2a: Development Go build
# Uses a local coretoolkit checkout (compose additional_contexts).
# =========================================
FROM go-base AS go-build-dev

# Optional overrides; when unset, Makefile derives values from .git
ARG VERSION
ARG COMMIT_SHA

COPY --from=coretoolkit . /deps/coretoolkit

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
# Stage 2b: Production Go build
# Resolves coretoolkit from the GitHub module path in go.mod.
# Requires BuildKit secret github_token (PAT with repo read access).
# =========================================
FROM go-base AS go-build-prod

ARG VERSION
ARG COMMIT_SHA

RUN --mount=type=secret,id=github_token \
	go mod edit -dropreplace=github.com/DaeMon87/coretoolkit \
	&& token="$(cat /run/secrets/github_token)" \
	&& printf 'machine github.com\nlogin x-access-token\npassword %s\n' "${token}" > /root/.netrc \
	&& chmod 600 /root/.netrc \
	&& go mod download \
	&& rm -f /root/.netrc \
	&& ver="${VERSION}" \
	&& sha="${COMMIT_SHA}" \
	&& unset VERSION COMMIT_SHA \
	&& if [ -n "${ver}" ]; then \
		CGO_ENABLED=0 make build VERSION="${ver}" COMMIT_SHA="${sha}"; \
	else \
		CGO_ENABLED=0 make build; \
	fi

# =========================================
# Stage 3: Shared runtime base
# =========================================
FROM alpine:${FINAL_VERSION} AS runtime-base

RUN apk --no-cache add ca-certificates python3 curl \
	&& curl -fsSL -o /usr/bin/yt-dlp \
		https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp \
	&& chmod a+rx /usr/bin/yt-dlp \
	&& apk del curl \
	&& adduser -D -H -u 10001 appuser \
	&& mkdir -p /data \
	&& chown appuser:appuser /data

COPY --from=mwader/static-ffmpeg:7.1 /ffmpeg /usr/local/bin/
COPY --from=mwader/static-ffmpeg:7.1 /ffprobe /usr/local/bin/

WORKDIR /app

COPY --chown=appuser:appuser assets ./assets
COPY --chown=appuser:appuser config ./config
COPY --chown=appuser:appuser views ./views
COPY --chown=appuser:appuser --from=react-builder /app/public ./public

# SQLite library DB; mount a named/host volume here at runtime.
VOLUME ["/data"]

EXPOSE 8080

ENTRYPOINT ["/app/Ntz.exe"]

# =========================================
# Stage 3a: Development image
# =========================================
FROM runtime-base AS development

COPY --chown=appuser:appuser --from=go-build-dev /src/output/Ntz.exe ./Ntz.exe
USER appuser

# =========================================
# Stage 3b: Production image (default target)
# =========================================
FROM runtime-base AS production

COPY --chown=appuser:appuser --from=go-build-prod /src/output/Ntz.exe ./Ntz.exe
USER appuser
