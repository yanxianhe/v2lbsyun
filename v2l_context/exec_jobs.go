package v2lcontext

import (
	"fmt"
	"strings"
	"time"

	"v2lbsyun/config"
	"v2lbsyun/v2lmethod"

	"github.com/robfig/cron/v3"
)

func ExecJobs() (*cron.Cron, error) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		fmt.Println("Failed to load location:", err)
		return nil, fmt.Errorf("failed to load location: %v", err)
	}
	c := cron.New(cron.WithLocation(loc))
	// 添加定时任务，
	_, err = c.AddFunc("0 2 * * *", func() {
		ak := strings.TrimSpace(config.Cfg.Baidu.AK)
		if ak == "" {
			fmt.Println("skip scheduled warmup: empty AK")
			return
		}
		v2lmethod.Sysv2lbsyun(ak)
		fmt.Println("每天凌晨2点执行的任务...")
	})

	if err != nil {
		fmt.Println("Failed to start cron job:", err)
		return nil, fmt.Errorf("failed to add cron job: %v", err)
	}
	return c, nil
}
