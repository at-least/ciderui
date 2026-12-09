# Playwright's image at playwright-go's driver version, pinned by digest: its
# Chromium and fonts the same on every machine.
FROM mcr.microsoft.com/playwright:v1.62.1-noble@sha256:dcc5531e97840b9b5e794f2814476b21571c5124a3fca2267d73041f56e7580e

# arm64, the mini's OrbStack. The image and its Go binary share one architecture: an amd64 Go beside
# the arm64 Chromium picks an amd64 Tailwind, which fails with "Dynamic loader not found".
ADD --checksum=sha256:3392582988a273a87ab5043ee1b2c9c17a2c3c00580bf9326c47a2e0aaaeac92 https://go.dev/dl/go1.27.4.linux-arm64.tar.gz /tmp/go.tar.gz
RUN tar -C /usr/local -xzf /tmp/go.tar.gz && rm /tmp/go.tar.gz
ENV CIDERUI_CONTAINER=1 PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1 PATH=/usr/local/go/bin:$PATH GOTOOLCHAIN=local
WORKDIR /src/ciderui
# the module's requirements, the pinned tools and Playwright's driver in the
# image: a run fetches nothing, and its build cache (a volume, scripts/docker)
# compiles the repository alone
COPY go.mod go.sum ./
COPY internal/pinned internal/pinned
COPY scripts/fetch scripts/fetch
# a local replace (thtml's checkout, decision 72) is not in this context: the requirements are downloaded
# without it, and scripts/docker copies the directory beside /src/ciderui for a run; this line goes with
# scripts/docker's copyLocalReplaces, when github.com/newlix/thtml is published
RUN for dir in $(sed -n 's|^replace \([^ ]*\) => \.\./.*|\1|p' go.mod); do go mod edit -dropreplace="$dir" -droprequire="$dir"; done \
	&& go mod download && go run ./scripts/fetch && go build github.com/mxschmitt/playwright-go
