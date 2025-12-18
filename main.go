package main

import (
	"net/http"
	"strings"
)

var (
	m3u    = "https://raw.githubusercontent.com/qwerttvv/Beijing-IPTV/master/IPTV-Unicom.m3u"
	epg    = "http://epg.51zmt.top:8000"
	domain = "http://iptv.fengqi.io"
)

func main() {
	http.HandleFunc("/", router)
	if err := http.ListenAndServe(":80", nil); err != nil {
		panic(err)
	}
}

func router(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	split := strings.Split(p, "/")
	switch split[1] {
	case "cache":
		cacheHandle(w, r)
	default:
		m3uHandle(w, r)
	}
}
