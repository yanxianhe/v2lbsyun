package v2lmethod

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"v2lbsyun/config"
	"v2lbsyun/public/client"
	"v2lbsyun/public/utils"
	"v2lbsyun/v2lmethod/v2lstructs"

	"github.com/kataras/iris/v12"
)

func isValidAK(ak string) bool {
	// 简单的正则表达式验证
	match, _ := regexp.MatchString(`^[a-zA-Z0-9]+$`, ak)
	return match
}

// 替换js 获取 js
func getscript(curl string, ak string) error {
	body, err := client.SendHTTPSGetRequest(curl)
	if err != nil {
		return fmt.Errorf("request baidu script failed: %w", err)
	}
	redisClient := client.InitRedis()
	// 将结果存入 Redis
	if err := client.SetValue(redisClient, utils.RedisKeyBaiduScript(ak), body, config.Cfg.Redis.RY_MAP_REDIS_DURATION); err != nil {
		fmt.Printf("cache baidu script failed: %v\n", err)
	}
	// v2l 转化script
	v2l_body := utils.ReplaceDomains(body)
	if err := client.SetValue(redisClient, utils.RedisKeyV2lScript(ak), v2l_body, config.Cfg.Redis.RY_MAP_REDIS_DURATION); err != nil {
		fmt.Printf("cache local script failed: %v\n", err)
	}
	return nil
}

// 替换css 获取css
func getcss(curl string, ak string) error {
	body, err := client.SendHTTPSGetRequest(curl)
	if err != nil {
		return fmt.Errorf("request baidu css failed: %w", err)
	}
	redisClient := client.InitRedis()
	// 将结果存入 Redis
	if err := client.SetValue(redisClient, utils.RedisKeyBaiduCSS(ak), body, config.Cfg.Redis.RY_MAP_REDIS_DURATION); err != nil {
		fmt.Printf("cache baidu css failed: %v\n", err)
	}
	// v2l 转化css
	v2l_body := utils.ReplaceDomains(body)
	if err := client.SetValue(redisClient, utils.RedisKeyV2lCSS(ak), v2l_body, config.Cfg.Redis.RY_MAP_REDIS_DURATION); err != nil {
		fmt.Printf("cache local css failed: %v\n", err)
	}
	return nil
}

// 替换webgl中的url
func replaceWebgl(webgl string, ak string) (string, error) {
	pattern := regexp.MustCompile(`https?://[^\s"']+`)
	urls := pattern.FindAllString(webgl, -1)
	for _, url := range urls {
		if strings.Contains(url, "getscript") {
			if err := getscript(url, ak); err != nil {
				return "", err
			}
			webgl = strings.Replace(webgl, url, utils.LocalScript(ak), 1)
		} else if strings.Contains(url, ".css") {
			if err := getcss(url, ak); err != nil {
				return "", err
			}
			webgl = strings.Replace(webgl, url, utils.LocalCSS(ak), 1)
		}
	}
	redisClient := client.InitRedis()
	// v2l 转化后的结果  Redis
	if err := client.SetValue(redisClient, utils.RedisKeyV2lWebgl(ak), webgl, config.Cfg.Redis.RY_MAP_REDIS_DURATION); err != nil {
		fmt.Printf("cache local webgl failed: %v\n", err)
	}
	return webgl, nil
}

// 清除redis缓存
func clearRedisBaiduV1Key(ak string) {
	redisClient := client.InitRedis()
	client.DelValue(redisClient, utils.RedisKeyBaiduWebgl(ak))
	client.DelValue(redisClient, utils.RedisKeyBaiduScript(ak))
	client.DelValue(redisClient, utils.RedisKeyBaiduCSS(ak))

	client.DelValue(redisClient, utils.RedisKeyV2lWebgl(ak))
	client.DelValue(redisClient, utils.RedisKeyV2lScript(ak))
	client.DelValue(redisClient, utils.RedisKeyV2lCSS(ak))
}

func getCachedValue(key string) string {
	redisClient := client.InitRedis()
	body, err := client.GetValue(redisClient, key)
	if err != nil {
		fmt.Printf("read redis key %s failed: %v\n", key, err)
		return ""
	}
	return body
}

// 检查redis缓存是否存在
func v2lCheck(ak string) string {
	v2l_webgl := getCachedValue(utils.RedisKeyV2lWebgl(ak))
	v2l_script := getCachedValue(utils.RedisKeyV2lScript(ak))
	v2l_css := getCachedValue(utils.RedisKeyV2lCSS(ak))

	if v2l_webgl == "" || v2l_script == "" || v2l_css == "" {
		return ""
	}
	return v2l_webgl
}

// 在拼装数据 入口函数
func v2l_M_Webgl(ak string) (string, error) {
	redisClient := client.InitRedis()
	baidu_url := "" // 定义请求百度地图接口的url
	baidu_url = utils.GetUirBaiduWebgl(ak)
	body, err := client.SendHTTPSGetRequest(baidu_url)
	if err != nil {
		return "", fmt.Errorf("request baidu webgl failed: %w", err)
	}
	// 将结果存入 Redis
	if err := client.SetValue(redisClient, utils.RedisKeyBaiduWebgl(ak), body, config.Cfg.Redis.RY_MAP_REDIS_DURATION); err != nil {
		fmt.Printf("cache baidu webgl failed: %v\n", err)
	}
	v2l_body, err := replaceWebgl(body, ak)
	if err != nil {
		return "", err
	}
	return v2l_body, nil
}

func ensureWebgl(ak string) (string, error) {
	v2lBody := v2lCheck(ak)
	if v2lBody != "" {
		return v2lBody, nil
	}

	clearRedisBaiduV1Key(ak)
	return v2l_M_Webgl(ak)
}

func getCachedOrRefreshScript(ak string) (string, error) {
	body := getCachedValue(utils.RedisKeyV2lScript(ak))
	if body != "" {
		return body, nil
	}

	if _, err := ensureWebgl(ak); err != nil {
		return "", err
	}

	body = getCachedValue(utils.RedisKeyV2lScript(ak))
	if body == "" {
		return "", errors.New("script asset missing after refresh")
	}
	return body, nil
}

func getCachedOrRefreshCSS(ak string) (string, error) {
	body := getCachedValue(utils.RedisKeyV2lCSS(ak))
	if body != "" {
		return body, nil
	}

	if _, err := ensureWebgl(ak); err != nil {
		return "", err
	}

	body = getCachedValue(utils.RedisKeyV2lCSS(ak))
	if body == "" {
		return "", errors.New("css asset missing after refresh")
	}
	return body, nil
}

func writeUpstreamError(ctx iris.Context, asset string, err error) {
	fmt.Printf("load %s failed: %v\n", asset, err)
	ctx.StatusCode(iris.StatusBadGateway)
	ctx.WriteString(fmt.Sprintf("Failed to load %s", asset))
}

func PingGetRedisKeyCount2() v2lstructs.ResponseData {
	redisClient := client.InitRedis()
	keyCount := client.KeyCount(redisClient, "*")
	someData := map[string]string{"data": fmt.Sprintf("%d", keyCount)}
	responseData := v2lstructs.ResponseData{}
	responseData.Status = 200
	if keyCount == -1 {
		responseData.Message = "Redis连接失败"
		responseData.Data = nil
	} else {
		responseData.Message = "Redis连接成功"
		responseData.Data = someData
	}
	return responseData
}

func GetBaiduV1Webgl(ctx iris.Context) {
	ak := ctx.Params().Get("ak")
	if !isValidAK(ak) {
		ctx.StatusCode(iris.StatusBadRequest)
		ctx.WriteString("Invalid AK")
		return
	}

	v2l_body, err := ensureWebgl(ak)
	if err != nil {
		writeUpstreamError(ctx, "webgl", err)
		return
	}
	ctx.ContentType("application/javascript")
	ctx.WriteString(v2l_body)
}

// 获取redis缓存的js
func GetRedisBaiduV1Getscript(ctx iris.Context) {
	ak := ctx.Params().Get("ak")
	if !isValidAK(ak) {
		ctx.StatusCode(iris.StatusBadRequest)
		ctx.WriteString("Invalid AK")
		return
	}

	body, err := getCachedOrRefreshScript(ak)
	if err != nil {
		writeUpstreamError(ctx, "script", err)
		return
	}

	ctx.ContentType("application/javascript")
	ctx.WriteString(body)
}

// 获取redis缓存的css
func GetRedisBaiduV1GetCSS(ctx iris.Context) {
	ak := ctx.Params().Get("ak")
	if !isValidAK(ak) {
		ctx.StatusCode(iris.StatusBadRequest)
		ctx.WriteString("Invalid AK")
		return
	}

	body, err := getCachedOrRefreshCSS(ak)
	if err != nil {
		writeUpstreamError(ctx, "css", err)
		return
	}

	ctx.ContentType("text/css")
	ctx.WriteString(body)
}

// 删除redis缓存
func DeleteRedisBaiduV1Key(ctx iris.Context) {
	ak := ctx.Params().Get("ak")
	if !isValidAK(ak) {
		ctx.StatusCode(iris.StatusBadRequest)
		ctx.WriteString("Invalid AK")
		return
	}

	if !utils.ValidateClearCacheSignature(ak, ctx.URLParam("sk")) {
		ctx.StatusCode(iris.StatusForbidden)
		ctx.WriteString("Invalid signature")
		return
	}

	clearRedisBaiduV1Key(ak)
	ctx.StatusCode(iris.StatusOK)
	ctx.WriteString("ok")
}

func GetCiphertext(ctx iris.Context) {
	var body v2lstructs.Decrypt
	if err := ctx.ReadJSON(&body); err != nil {
		ctx.StatusCode(iris.StatusBadRequest)
		ctx.WriteString("Failed to read request body: " + err.Error())
		return
	}
	pwd := utils.GetDesEncrypt(body.Password)
	ctx.WriteString(pwd)
}

func Sysv2lbsyun(ak string) {
	if !isValidAK(ak) {
		fmt.Println("skip warmup: invalid or empty AK")
		return
	}
	clearRedisBaiduV1Key(ak)
	if _, err := v2l_M_Webgl(ak); err != nil {
		fmt.Printf("warmup failed: %v\n", err)
	}
}
