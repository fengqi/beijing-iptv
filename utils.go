package main

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func CacheDownload(remoteUrl string, cacheTime int) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	u, err := url.Parse(remoteUrl)
	if err != nil {
		panic(err)
	}

	// 缓存路径
	cacheId := Md5(remoteUrl)
	ext := filepath.Ext(u.Path)
	if u.Path == "" || ext == "" {
		ext = ".txt"
	}

	cacheFile := fmt.Sprintf("%s/cache/%s.%s", wd, cacheId, strings.TrimLeft(ext, "."))

	// 修改时间
	ct := ChangeTime(cacheFile)
	cts := int(time.Now().Sub(ct).Seconds())
	if FileExists(cacheFile) && cts < cacheTime {
		return cacheFile, nil
	}

	return cacheFile, DownloadFile(remoteUrl, cacheFile)
}

func DownloadFile(url string, filename string) error {
	if info, err := os.Stat(filename); err == nil && info.Size() > 0 {
		return nil
	}

	resp, err := http.DefaultClient.Get(url)
	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			panic(err)
		}
	}(resp.Body)

	if resp.StatusCode != 200 {
		return errors.New(resp.Status)
	}

	f, err := os.OpenFile(filename, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer func(f *os.File) {
		err := f.Close()
		if err != nil {
		}
	}(f)

	_, err = io.Copy(f, resp.Body)
	if err != nil {
		return err
	}

	return nil
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	} else if err != nil {
		panic(err)
	}
	return true
}

func Md5(str string) string {
	h := md5.New()
	h.Write([]byte(str))
	return hex.EncodeToString(h.Sum(nil))
}

func ChangeTime(filePath string) time.Time {
	fi, err := os.Stat(filePath)
	if err != nil {
		return time.Now()
	}

	return fi.ModTime()
}
