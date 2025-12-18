package main

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func cacheHandle(w http.ResponseWriter, r *http.Request) {
	iconPath := r.URL.Path[6:]
	localPath, err := CacheDownload(epg+iconPath, 10*86400)
	if err != nil {
		panic(err)
	}

	fileBytes, err := os.ReadFile(localPath)
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(fileBytes)
}

func localIcon(iconUrl string) string {
	parsed, err := url.Parse(iconUrl)
	if err != nil {
		panic(err)
	}

	return fmt.Sprintf("%s/cache/%s", domain, strings.TrimLeft(parsed.Path, "/"))
}
func localTvg(tvgUrl string) string {
	parsed, err := url.Parse(tvgUrl)
	if err != nil {
		panic(err)
	}

	return fmt.Sprintf("%s/cache/%s", domain, strings.TrimLeft(parsed.Path, "/"))
}
