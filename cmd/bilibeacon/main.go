package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
	"github.com/GEMILUXVII/BiliBeacon/internal/coordinator"
)

const configPath = "configs/config.yaml"

func main() {
	// Parse command line flags
	loginMode := flag.Bool("login", false, "通过终端或本机网页扫码登录 B 站，保存会话并启动服务")
	version := flag.Bool("version", false, "显示版本号后退出")
	groupID := flag.Bool("qq-group-id", false, "临时监听 QQ 群 @ 消息，获取 group_openid 后退出")
	flag.Parse()
	if *version {
		fmt.Println(coordinator.Version)
		return
	}

	if *groupID {
		if err := discoverQQGroup(); err != nil {
			log.Fatal(err)
		}
		return
	}

	// Create application coordinator
	app, err := coordinator.NewApp(configPath, *loginMode)
	if err != nil {
		log.Fatalf("初始化应用失败: %v", err)
	}

	// Initialize all components
	if err := app.Initialize(); err != nil {
		log.Fatalf("初始化组件失败: %v", err)
	}

	// Run the application (blocks until shutdown signal)
	if err := app.Run(); err != nil {
		log.Fatalf("运行错误: %v", err)
	}
}

func discoverQQGroup() error {
	cfg, err := config.LoadWithoutValidation(configPath)
	if err != nil {
		return err
	}
	qq := cfg.Push.QQOfficial
	if err := qq.Validate(); err != nil {
		return err
	}
	p := pusher.NewQQOfficialPusher(qq.Credentials())
	defer p.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	id, err := p.DiscoverGroupID(ctx, func() {
		log.Println("已连接 QQ 网关，请在目标群 @机器人 并输入 群ID ，三分钟内有效")
	})
	if err != nil {
		return err
	}
	fmt.Printf("group_openid: %q\n", id)
	return nil
}
