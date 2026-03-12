package captcha

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	"github.com/codingconcepts/tessgo/v2"
)

// OCR 验证码识别器
type OCR struct {
	recognizer *tess.Tess
}

// NewOCR 创建新的 OCR 实例
func NewOCR() (*OCR, error) {
	// 检查 Tesseract 是否已安装
	tess, err := tess.NewTess("")
	if err != nil {
		return nil, fmt.Errorf("Tesseract 未安装或未找到：请运行 'sudo apt install tesseract-ocr tesseract-ocr-chi-sim' 或参考 README 安装")
	}
	defer tess.Close()

	return &OCR{
		recognizer: tess,
	}, nil
}

// RecognizeImageBytes 从字节数据识别验证码
func (o *OCR) RecognizeImageBytes(imgData []byte) (string, error) {
	// 解码图片
	img, _, err := image.Decode(bytes.NewReader(imgData))
	if err != nil {
		return "", fmt.Errorf("图片解码失败：%w", err)
	}

	return o.RecognizeImage(img)
}

// RecognizeImage 识别图片中的文字
func (o *OCR) RecognizeImage(img image.Image) (string, error) {
	if o.recognizer == nil {
		return "", errors.New("OCR 识别器未初始化")
	}

	// 使用新创建的实例进行识别
	recog, err := tess.NewTess("")
	if err != nil {
		return "", fmt.Errorf("无法创建 OCR 实例：%w", err)
	}
	defer recog.Close()

	// 设置语言为中英文混合（根据验证码类型调整）
	// "chi_sim+eng" - 简体中文 + 英文
	// "eng" - 仅英文
	if err := recog.SetPageSegMode(tess.PSM_SINGLE_LINE); err != nil {
		return "", fmt.Errorf("设置页面模式失败：%w", err)
	}

	// 将 image 转换为 TIFF 格式供 Tesseract 处理
	tiffBuf := new(bytes.Buffer)
	if err := EncodeToTIFF(img, tiffBuf); err != nil {
		return "", fmt.Errorf("图片转换失败：%w", err)
	}

	// 执行识别
	if err := recog.SetImageFromBytes(tiffBuf.Bytes(), tiffBuf.Len()); err != nil {
		return "", fmt.Errorf("设置识别图像失败：%w", err)
	}

	text, err := recog.GetUTF8Text()
	if err != nil {
		return "", fmt.Errorf("获取识别结果失败：%w", err)
	}

	// 后处理：去除空格、转大写、移除特殊字符
	cleaned := strings.TrimSpace(text)
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	cleaned = strings.ToUpper(cleaned)
	// 只保留字母和数字
	result := removeNonAlphanumeric(cleaned)

	return result, nil
}

// Close 释放资源
func (o *OCR) Close() {
	if o.recognizer != nil {
		o.recognizer.Close()
	}
}

// 辅助函数：只保留字母和数字
func removeNonAlphanumeric(s string) string {
	var result strings.Builder
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// EncodeToTIFF 将 image.Image 编码为 TIFF 格式
// 简化版本，实际可考虑使用 gopkg.in/tomb.v1 或其他库
func EncodeToTIFF(img image.Image, buf *bytes.Buffer) error {
	// 这里使用简单的 PPM 格式作为中间格式
	// Tesseract 能很好地处理 PPM 格式
	width := img.Bounds().Dx()
	height := img.Bounds().Dy()

	buf.WriteString(fmt.Sprintf("P6\n%d %d\n255\n", width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			buf.WriteByte(byte(r >> 8))
			buf.WriteByte(byte(g >> 8))
			buf.WriteByte(byte(b >> 8))
		}
	}
	return nil
}
