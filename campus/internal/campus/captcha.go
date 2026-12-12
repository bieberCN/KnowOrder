package campus

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/big"
	"net/http"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const (
	captchaWidth  = 120
	captchaHeight = 40
	captchaLength = 4
	captchaTTL    = 5 * time.Minute
)

// 验证码字符集，排除易混淆字符 0O1Il
var captchaChars = []rune("23456789ABCDEFGHJKMNPQRSTUVWXYZ")

// GenerateCaptchaCode 生成指定长度的验证码字符串
func GenerateCaptchaCode(length int) (string, error) {
	code := make([]rune, length)
	for i := 0; i < length; i++ {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(captchaChars))))
		if err != nil {
			return "", err
		}
		code[i] = captchaChars[idx.Int64()]
	}
	return string(code), nil
}

// GenerateCaptchaImage 生成验证码图片
func GenerateCaptchaImage(code string) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, captchaWidth, captchaHeight))

	// 随机背景色（浅色）
	bgR, _ := rand.Int(rand.Reader, big.NewInt(50))
	bgG, _ := rand.Int(rand.Reader, big.NewInt(50))
	bgB, _ := rand.Int(rand.Reader, big.NewInt(50))
	bgColor := color.RGBA{
		R: uint8(200 + bgR.Int64()),
		G: uint8(200 + bgG.Int64()),
		B: uint8(200 + bgB.Int64()),
		A: 255,
	}

	// 填充背景
	for y := 0; y < captchaHeight; y++ {
		for x := 0; x < captchaWidth; x++ {
			img.Set(x, y, bgColor)
		}
	}

	// 添加干扰线
	for i := 0; i < 5; i++ {
		x1, _ := rand.Int(rand.Reader, big.NewInt(captchaWidth))
		y1, _ := rand.Int(rand.Reader, big.NewInt(captchaHeight))
		x2, _ := rand.Int(rand.Reader, big.NewInt(captchaWidth))
		y2, _ := rand.Int(rand.Reader, big.NewInt(captchaHeight))

		lineR, _ := rand.Int(rand.Reader, big.NewInt(100))
		lineG, _ := rand.Int(rand.Reader, big.NewInt(100))
		lineB, _ := rand.Int(rand.Reader, big.NewInt(100))
		lineColor := color.RGBA{
			R: uint8(100 + lineR.Int64()),
			G: uint8(100 + lineG.Int64()),
			B: uint8(100 + lineB.Int64()),
			A: 255,
		}
		drawLine(img, int(x1.Int64()), int(y1.Int64()), int(x2.Int64()), int(y2.Int64()), lineColor)
	}

	// 绘制验证码文字
	drawer := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.RGBA{R: 50, G: 50, B: 50, A: 255}),
		Face: basicfont.Face7x13,
	}

	charWidth := captchaWidth / len(code)
	for i, ch := range code {
		// 随机Y偏移
		yOffset, _ := rand.Int(rand.Reader, big.NewInt(10))
		y := 25 + int(yOffset.Int64())

		// 随机X偏移
		xOffset, _ := rand.Int(rand.Reader, big.NewInt(5))
		x := charWidth*i + 10 + int(xOffset.Int64())

		// 随机颜色（深色）
		textR, _ := rand.Int(rand.Reader, big.NewInt(100))
		textG, _ := rand.Int(rand.Reader, big.NewInt(100))
		textB, _ := rand.Int(rand.Reader, big.NewInt(100))
		drawer.Src = image.NewUniform(color.RGBA{
			R: uint8(textR.Int64()),
			G: uint8(textG.Int64()),
			B: uint8(textB.Int64()),
			A: 255,
		})

		drawer.Dot = fixed.Point26_6{
			X: fixed.Int26_6(x * 64),
			Y: fixed.Int26_6(y * 64),
		}
		drawer.DrawString(string(ch))
	}

	// 添加干扰点
	for i := 0; i < 100; i++ {
		x, _ := rand.Int(rand.Reader, big.NewInt(captchaWidth))
		y, _ := rand.Int(rand.Reader, big.NewInt(captchaHeight))
		dotR, _ := rand.Int(rand.Reader, big.NewInt(150))
		dotG, _ := rand.Int(rand.Reader, big.NewInt(150))
		dotB, _ := rand.Int(rand.Reader, big.NewInt(150))
		dotColor := color.RGBA{
			R: uint8(dotR.Int64()),
			G: uint8(dotG.Int64()),
			B: uint8(dotB.Int64()),
			A: 255,
		}
		img.Set(int(x.Int64()), int(y.Int64()), dotColor)
	}

	// 编码为PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// drawLine 绘制直线（Bresenham算法）
func drawLine(img *image.RGBA, x1, y1, x2, y2 int, col color.Color) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx := 1
	if x1 > x2 {
		sx = -1
	}
	sy := 1
	if y1 > y2 {
		sy = -1
	}
	err := dx - dy

	for {
		if x1 >= 0 && x1 < captchaWidth && y1 >= 0 && y1 < captchaHeight {
			img.Set(x1, y1, col)
		}
		if x1 == x2 && y1 == y2 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// StoreCaptcha 存储验证码到Redis
func (s *Server) StoreCaptcha(ctx context.Context, sessionID, code string) error {
	key := fmt.Sprintf("captcha:%s", sessionID)
	return s.Redis.Set(ctx, key, strings.ToUpper(code), captchaTTL).Err()
}

// VerifyCaptcha 验证用户输入的验证码
func (s *Server) VerifyCaptcha(ctx context.Context, sessionID, userInput string) bool {
	if sessionID == "" || userInput == "" {
		return false
	}

	key := fmt.Sprintf("captcha:%s", sessionID)
	storedCode, err := s.Redis.Get(ctx, key).Result()
	if err != nil {
		return false
	}

	// 验证后立即删除，防止重复使用
	s.Redis.Del(ctx, key)

	// 不区分大小写比较
	return strings.EqualFold(storedCode, strings.TrimSpace(userInput))
}

// handleCaptcha 处理验证码生成请求
func (s *Server) handleCaptcha(w http.ResponseWriter, r *http.Request) error {
	// 生成会话ID
	sessionID := ID()

	// 生成验证码
	code, err := GenerateCaptchaCode(captchaLength)
	if err != nil {
		return err
	}

	// 存储到Redis
	if err := s.StoreCaptcha(r.Context(), sessionID, code); err != nil {
		return err
	}

	// 生成图片
	imgData, err := GenerateCaptchaImage(code)
	if err != nil {
		return err
	}

	// 返回图片
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("X-Captcha-Id", sessionID)
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	w.WriteHeader(http.StatusOK)
	w.Write(imgData)

	return nil
}

// validateCaptcha 中间件：验证请求中的验证码
func (s *Server) validateCaptcha(r *http.Request) error {
	captchaID := r.Header.Get("X-Captcha-Id")
	captchaCode := r.Header.Get("X-Captcha-Code")

	if captchaID == "" || captchaCode == "" {
		return bad("请提供验证码")
	}

	if !s.VerifyCaptcha(r.Context(), captchaID, captchaCode) {
		return bad("验证码错误或已过期")
	}

	return nil
}

var _ = math.Abs
