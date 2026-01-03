package auth

import (
	"fmt"
	"os"

	"github.com/mdp/qrterminal/v3"
)

// PrintQRCodeToTerminal 在终端显示二维码
func PrintQRCodeToTerminal(url string) {
	fmt.Println()
	fmt.Println("请使用哔哩哔哩手机 APP 扫描下方二维码登录：")
	fmt.Println()

	// 使用 qrterminal 生成紧凑的 ASCII 二维码 (使用半块字符)
	config := qrterminal.Config{
		Level:          qrterminal.L,
		Writer:         os.Stdout,
		HalfBlocks:     true,
		BlackChar:      qrterminal.BLACK_BLACK,
		WhiteBlackChar: qrterminal.WHITE_BLACK,
		WhiteChar:      qrterminal.WHITE_WHITE,
		BlackWhiteChar: qrterminal.BLACK_WHITE,
		QuietZone:      1,
	}
	qrterminal.GenerateWithConfig(url, config)

	fmt.Println()
	fmt.Println("二维码有效期 3 分钟，请尽快扫描")
	fmt.Println()
}
