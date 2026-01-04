package auth

import (
	"context"
	"fmt"
	"log"
	"time"
)

const (
	// PollInterval 轮询间隔
	PollInterval = 2 * time.Second
	// LoginTimeout 登录超时时间
	LoginTimeout = 180 * time.Second
)

// RunLogin 执行登录流程，返回登录凭据
func RunLogin() (*LoginResult, error) {
	fmt.Println("====================================")
	fmt.Println("       BiliBeacon 扫码登录")
	fmt.Println("====================================")

	// 1. 获取二维码
	fmt.Println("正在获取登录二维码...")
	qrData, err := GetLoginQRCode()
	if err != nil {
		return nil, fmt.Errorf("获取二维码失败: %w", err)
	}

	// 2. 显示二维码
	PrintQRCodeToTerminal(qrData.URL)

	// 3. 轮询登录状态
	ctx, cancel := context.WithTimeout(context.Background(), LoginTimeout)
	defer cancel()

	ticker := time.NewTicker(PollInterval)
	defer ticker.Stop()

	lastCode := -1
	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("登录超时，请重新尝试")
		case <-ticker.C:
			result, err := PollLoginStatus(qrData.QRCodeKey)
			if err != nil {
				log.Printf("轮询失败: %v", err)
				continue
			}

			// 状态变化时打印
			if result.Code != lastCode {
				lastCode = result.Code
				switch result.Code {
				case 0:
					// 登录成功
					fmt.Println("✅ 登录成功！")
					return handleLoginSuccess(result)
				case 86038:
					return nil, fmt.Errorf("二维码已失效，请重新登录")
				case 86090:
					fmt.Println("📱 已扫描，请在手机上确认登录...")
				case 86101:
					// 未扫码，继续等待
				default:
					log.Printf("未知状态码: %d - %s", result.Code, result.Message)
				}
			}
		}
	}
}

// handleLoginSuccess 处理登录成功
func handleLoginSuccess(result *PollResult) (*LoginResult, error) {
	// 解析登录结果
	loginResult, err := ParseLoginResult(result.URL, result.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("解析登录结果失败: %w", err)
	}

	fmt.Println()
	fmt.Println("====================================")
	fmt.Println("       登录信息")
	fmt.Println("====================================")
	fmt.Printf("用户 ID: %s\n", loginResult.DedeUserID)
	fmt.Printf("SESSDATA: %s...\n", truncate(loginResult.SESSDATA, 20))
	fmt.Printf("bili_jct: %s...\n", truncate(loginResult.BiliJct, 20))
	fmt.Println()

	return loginResult, nil
}

// truncate 截断字符串
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
