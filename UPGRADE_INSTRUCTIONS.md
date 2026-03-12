# 慕课助手 - 本地 OCR 验证码识别升级指南

---

## 📋 修改摘要

| 文件 | 操作 | 说明 |
|------|------|------|
| `pkg/captcha/ocr.go` | **新建** | OCR 核心识别模块 |
| `pkg/yinghua/y inghua.go` | **修改** | 替换 FuckCaptcha() 函数 |
| `go.mod` | **修改** | 添加 tessgo 依赖 |
| `README.md` | **建议** | 添加 OCR 安装说明 |

---

## 🔧 实际要修改的代码

### 1. pkg/captcha/ocr.go (新文件)

```go
package captcha

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"strings"
	
	"github.com/codingconcepts/tessgo/v2"
)

type OCR struct {
	recognizer *tess.Tess
}

func NewOCR() (*OCR, error) {
	tess, err := tess.NewTess("")
	if err != nil {
		return nil, fmt.Errorf("Tesseract 未安装")
	}
	return &OCR{recognizer: tess}, nil
}

func (o *OCR) RecognizeImageBytes(imgData []byte) (string, error) {
	img, _, err := image.Decode(bytes.NewReader(imgData))
	if err != nil {
		return "", err
	}
	return o.RecognizeImage(img)
}

func (o *OCR) RecognizeImage(img image.Image) (string, error) {
	recog, err := tess.NewTess("")
	if err != nil {
		return "", err
	}
	defer recog.Close()

	tiffBuf := new(bytes.Buffer)
	EncodeToTIFF(img, tiffBuf)

	recog.SetImageFromBytes(tiffBuf.Bytes(), tiffBuf.Len())
	text, _ := recog.GetUTF8Text()
	return strings.ToUpper(strings.TrimSpace(strings.ReplaceAll(text, " ", ""))), nil
}

func (o *OCR) Close() {
	if o.recognizer != nil {
		o.recognizer.Close()
	}
}

func EncodeToTIFF(img image.Image, buf *bytes.Buffer) error {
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
```

---

### 2. pkg/yinghua/y inghua.go (修改部分)

**找到 `FuckCaptcha()` 函数并替换为：**

```go
// 在 YingHua 结构体中添加：
type YingHua struct {
	User    config.User
	Courses []types.CoursesList
	client  *resty.Client
	ocr     *captcha.OCR // 新增
}

// New 函数中初始化 OCR：
func New(user config.User) *YingHua {
	// ... 原有代码保持不变 ...
	
	ocr, err := captcha.NewOCR()
	if err != nil {
		fmt.Printf("[警告] OCR 初始化失败：%v\n", err)
	}
	
	return &YingHua{
		User:   user,
		client: client,
		ocr:    ocr,
	}
}

// FuckCaptcha 完全替换为：
func (i *YingHua) FuckCaptcha() string {
	i.Output("正在使用本地 OCR 识别验证码")
	
	if i.ocr == nil {
		return i.fallbackToThirdParty()
	}
	
	response, err := i.client.R().Get(fmt.Sprintf("/service/code/aa?t=%d", time.Now().UnixNano()))
	if err != nil {
		i.OutputWith("获取验证码失败："+err.Error(), logrus.Errorf)
		return i.fallbackToThirdParty()
	}
	
	code, err := i.ocr.RecognizeImageBytes(response.Body())
	if err != nil || len(code) < 2 {
		i.OutputWith("OCR 识别失败，降级到第三方 API", logrus.Warnf)
		return i.fallbackToThirdParty()
	}
	
	i.Output(fmt.Sprintf("识别成功：%s", code))
	return code
}

// 新增：备用第三方 API
func (i *YingHua) fallbackToThirdParty() string {
	response, err := i.client.R().Get(fmt.Sprintf("/service/code/aa?t=%d", time.Now().UnixNano()))
	if err != nil {
		return ""
	}
	
	resp := new(types.Captcha)
	client := resty.New()
	_, err = client.R().
		SetFileReader("file", "image.png", bytes.NewReader(response.Body())).
		SetResult(resp).
		Post("https://api.opop.vip/captcha/recognize")
	
	if err != nil || resp.Status != "ok" {
		return ""
	}
	
	return resp.Data.(string)
}
```

---

### 3. go.mod

**在 require 部分添加：**

```go
require github.com/codingconcepts/tessgo/v2 v2.0.0
```

然后执行：
```bash
go mod tidy
```

---

## ⚙️ 编译与测试

```bash
# 1. 系统依赖 (Ubuntu/Debian)
sudo apt install tesseract-ocr tesseract-ocr-chi-sim libtesseract-dev

# 2. Go 依赖
go get github.com/codingconcepts/tessgo/v2@latest
go mod tidy

# 3. 编译
go build -o mooc_client main.go

# 4. 运行
./mooc_client
```

---

## 🎯 预期效果

```
[协程 ID=12][user123] 正在使用本地 OCR 识别验证码
[协程 ID=12][user123] 识别成功：ABCD
```

---

## ⚠️ 注意事项

1. **首次运行时可能较慢** —— Tesseract 需要加载语言数据
2. **识别率取决于验证码复杂度** —— 简单字符验证码效果好
3. **建议保留第三方 API 作为备用** —— 防止 OCR 偶尔失败

---

## 📞 遇到问题？

如果编译或运行有问题，请提供：
- 错误日志
- `go version` 输出
- `tesseract --version` 输出
