# 本地 OCR 验证码识别 - 安装指南

## 系统依赖：Tesseract OCR

### Ubuntu/Debian
```bash
sudo apt update
sudo apt install tesseract-ocr tesseract-ocr-chi-sim libtesseract-dev
```

### CentOS/RHEL
```bash
sudo yum install tesseract tesseract-langpack-eng libtesseract
```

### macOS
```bash
brew install tesseract tesseract-lang
```

### Windows
1. 下载并安装：https://github.com/UB-Mannheim/tesseract/wiki
2. 添加 Tesseract 到系统 PATH
3. 安装中文语言包（可选）

---

## Go 依赖

在项目根目录执行：

```bash
go get github.com/codingconcepts/tessgo/v2@latest
go mod tidy
```

---

## 验证安装

运行以下命令测试 OCR 是否正常工作：

```bash
cd /tmp/mooc-clone
go run examples/test_ocr.go
```

---

## 故障排查

| 问题 | 解决方法 |
|------|---------|
| `Tesseract not found` | 确认 tesseract 已正确安装并加入 PATH |
| `cannot find language data` | 安装对应语言包 (如 tesseract-ocr-chi-sim) |
| `build constraints exclude all Go files` | 确保 Go 版本 >= 1.18 |

---

## 性能优化建议

1. **验证码预处理**：在 OCR 前对图片进行二值化、去噪
2. **缓存识别结果**：相同验证码可能重复出现
3. **失败降级**：本地 OCR 失败时自动切换到第三方 API

---

## 配置文件示例

如果你想在 config.json 中配置 OCR 选项：

```json
{
  "global": {
    "server": ":10086",
    "limit": 99,
    "captcha": {
      "method": "local",  // local = 本地 OCR, remote = 第三方 API
      "timeout": 5        // 超时时间 (秒)
    }
  },
  "users": [...]
}
```
