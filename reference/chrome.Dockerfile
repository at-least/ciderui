# @external: The test image with Google Chrome beside Playwright's Chromium, for a probe
# whose page plays what only Chrome can (tv.apple.com's trailers: Widevine). Google's own
# arm64 package, as the test image is arm64: Playwright's installer has no Chrome for Linux
# arm64 ("not supported on Linux Arm64"). Chrome is the stable Google serves the day of the
# build, not pinned: a result records the one it read in.
ARG BASE
FROM ${BASE}
RUN wget -q -O /tmp/chrome.deb https://dl.google.com/linux/direct/google-chrome-stable_current_arm64.deb \
    && apt-get update && apt-get install -y --no-install-recommends /tmp/chrome.deb && rm /tmp/chrome.deb
