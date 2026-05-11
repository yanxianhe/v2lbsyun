package client

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"time"
	"v2lbsyun/config"
)

func newHTTPClient() *http.Client {
	timeout := time.Duration(config.Cfg.Baidu.RY_MAP_BAIDU_TIMEOUT) * time.Second
	if timeout <= 0 {
		timeout = 15 * time.Second
	}

	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: config.Cfg.ShouldSkipTLSVerify()},
		},
	}
}

// sendHTTPSGetRequest 发起 HTTPS GET 请求并返回响应内容
func SendHTTPSGetRequest(url string) (string, error) {
	httpClient := newHTTPClient()
	// 发起 GET 请求
	fmt.Println("SendHTTPSGetRequest :: url:", url)
	resp, err := httpClient.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	// 返回响应体内容
	return string(body), nil
}
