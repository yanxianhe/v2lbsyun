package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"v2lbsyun/config"
	"v2lbsyun/public/client"
	"v2lbsyun/public/utils"
	"v2lbsyun/v2lmethod/v2lstructs"
)

func boolPtr(v bool) *bool {
	return &v
}

func TestGetDesEncryptRoundTrip(t *testing.T) {
	config.Cfg.Secret.RY_MAP_SECRET_KEY = "12345678abcdef"

	encrypted := utils.GetDesEncrypt("yanxianhe")
	decrypted := utils.GetDesDecrypt(encrypted)

	if decrypted != "yanxianhe" {
		t.Fatalf("unexpected decrypted value: %s", decrypted)
	}
}

func TestTLSVerifyModeDescription(t *testing.T) {
	var cfg config.Configs

	if got := cfg.TLSVerifyModeDescription(); got != "skip verification (default)" {
		t.Fatalf("unexpected default mode description: %s", got)
	}

	cfg.Baidu.RY_MAP_BAIDU_TLS_SKIP_VERIFY = boolPtr(true)
	if got := cfg.TLSVerifyModeDescription(); got != "skip verification" {
		t.Fatalf("unexpected skip verify description: %s", got)
	}

	cfg.Baidu.RY_MAP_BAIDU_TLS_SKIP_VERIFY = boolPtr(false)
	if got := cfg.TLSVerifyModeDescription(); got != "verify certificates" {
		t.Fatalf("unexpected verify description: %s", got)
	}
}

func TestValidateClearCacheSignature(t *testing.T) {
	config.Cfg.Secret.RY_MAP_SECRET_KEY = "clear-cache-secret"
	ak := "AK123456"

	if !utils.ValidateClearCacheSignature(ak, utils.ClearCacheSignature(ak)) {
		t.Fatal("expected hmac signature to be accepted")
	}

	if !utils.ValidateClearCacheSignature(ak, utils.LegacyClearCacheSignature(ak)) {
		t.Fatal("expected legacy signature to remain accepted")
	}

	if utils.ValidateClearCacheSignature(ak, "bad-signature") {
		t.Fatal("unexpected signature accepted")
	}
}

func TestReplaceDomains(t *testing.T) {
	config.Cfg.Dmz.RY_MAP_DMZ_EXTERNAL_HOST = "10.0.0.1"
	config.Cfg.Dmz.RY_MAP_DMZ_EXTERNAL_PORTS_PREFIX = "/11443"

	input := "https://api.map.baidu.com/getscript https://mapopen.cdn.bcebos.com/static/app.js"
	output := utils.ReplaceDomains(input)

	if !strings.Contains(output, "https://10.0.0.1/11443/api_map_baidu_com/getscript") {
		t.Fatalf("api.map.baidu.com was not replaced: %s", output)
	}
	if !strings.Contains(output, "https://10.0.0.1/11443/mapopen_cdn_bcebos_com/static/app.js") {
		t.Fatalf("mapopen.cdn.bcebos.com was not replaced: %s", output)
	}
}

func TestSendHTTPSGetRequest(t *testing.T) {
	config.Cfg.Baidu.RY_MAP_BAIDU_TIMEOUT = 2
	config.Cfg.Baidu.RY_MAP_BAIDU_TLS_SKIP_VERIFY = nil

	successServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))
	defer successServer.Close()

	body, err := client.SendHTTPSGetRequest(successServer.URL)
	if err != nil {
		t.Fatalf("unexpected error on success response: %v", err)
	}
	if body != "ok" {
		t.Fatalf("unexpected response body: %s", body)
	}

	failureServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte("upstream error"))
	}))
	defer failureServer.Close()

	if _, err := client.SendHTTPSGetRequest(failureServer.URL); err == nil {
		t.Fatal("expected non-2xx response to return error")
	}
}

func TestSendHTTPSGetRequestTLSVerifySwitch(t *testing.T) {
	config.Cfg.Baidu.RY_MAP_BAIDU_TIMEOUT = 2

	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("secure ok"))
	}))
	defer tlsServer.Close()

	config.Cfg.Baidu.RY_MAP_BAIDU_TLS_SKIP_VERIFY = nil
	body, err := client.SendHTTPSGetRequest(tlsServer.URL)
	if err != nil {
		t.Fatalf("expected default skip verify to allow self-signed cert: %v", err)
	}
	if body != "secure ok" {
		t.Fatalf("unexpected tls response body: %s", body)
	}

	config.Cfg.Baidu.RY_MAP_BAIDU_TLS_SKIP_VERIFY = boolPtr(false)
	if _, err := client.SendHTTPSGetRequest(tlsServer.URL); err == nil {
		t.Fatal("expected tls verification to fail with self-signed cert when skip verify is false")
	}

	config.Cfg.Baidu.RY_MAP_BAIDU_TLS_SKIP_VERIFY = boolPtr(true)
	if _, err := client.SendHTTPSGetRequest(tlsServer.URL); err != nil {
		t.Fatalf("expected explicit skip verify=true to allow self-signed cert: %v", err)
	}
}

func TestResponseDataJSONTag(t *testing.T) {
	body, err := json.Marshal(v2lstructs.ResponseData{
		Status:  200,
		Message: "ok",
		Data:    map[string]string{"key": "value"},
	})
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}

	text := string(body)
	if strings.Contains(text, "someData") {
		t.Fatalf("unexpected legacy json tag found: %s", text)
	}
	if !strings.Contains(text, "\"data\"") {
		t.Fatalf("expected data json tag in output: %s", text)
	}
}
