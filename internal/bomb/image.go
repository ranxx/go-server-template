package bomb

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"os/exec"
)

// CardData 卡片数据结构
type CardData struct {
	AvatarBase64 string // 头像 Base64 编码
	UserName     string // 用户名
	UserDesc     string // 用户描述
	MiddleLabel  string // 中间标签描述
	Currency     string // 币种符号
	Amount       string // 金额
	AmountLabel  string // 金额说明
}

// CardGenerator 卡片生成器
type CardGenerator struct {
	templatePath string // SVG 模板路径
}

// NewCardGenerator 创建卡片生成器
func NewCardGenerator(templatePath string) *CardGenerator {
	return &CardGenerator{
		templatePath: templatePath,
	}
}

// GenerateCard 生成卡片图片（返回 PNG 字节数据）
func (g *CardGenerator) GenerateCard(ctx context.Context, data CardData) ([]byte, error) {
	// 1. 解析模板
	tpl, err := template.ParseFiles(g.templatePath)
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}

	// 2. 执行模板生成 SVG
	var svgBuf bytes.Buffer
	if err := tpl.Execute(&svgBuf, data); err != nil {
		return nil, fmt.Errorf("execute template: %w", err)
	}

	// 3. 将 SVG 渲染为 PNG
	pngBytes, err := renderSVGToPNG(svgBuf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("render svg to png: %w", err)
	}

	return pngBytes, nil
}

// renderSVGToPNG 将 SVG 渲染为 PNG
// 优先使用 resvg 命令行工具（高性能，支持完整 SVG 规范，支持手动加载字体库）
// Alpine: apk add resvg
// macOS: brew install resvg
// Linux: https://github.com/RazrFalcon/resvg/releases
func renderSVGToPNG(svgData []byte) ([]byte, error) {
	// 尝试查找渲染工具，优先使用 resvg
	renderPath, err := exec.LookPath("resvg")
	isResvg := true
	if err != nil {
		// 如果没有 resvg，尝试使用 rsvg-convert (librsvg)
		renderPath, err = exec.LookPath("rsvg-convert")
		isResvg = false
		if err != nil {
			return nil, fmt.Errorf("rendering tool not found (resvg or rsvg-convert). Please install resvg (recommended)")
		}
	}

	// 创建临时 SVG 文件
	tmpSVG, err := os.CreateTemp("", "bomb-card-*.svg")
	if err != nil {
		return nil, fmt.Errorf("create temp svg: %w", err)
	}
	defer os.Remove(tmpSVG.Name())
	defer tmpSVG.Close()

	if _, err := tmpSVG.Write(svgData); err != nil {
		return nil, fmt.Errorf("write temp svg: %w", err)
	}
	tmpSVG.Close()

	// 创建临时 PNG 文件
	tmpPNG, err := os.CreateTemp("", "bomb-card-*.png")
	if err != nil {
		return nil, fmt.Errorf("create temp png: %w", err)
	}
	defer os.Remove(tmpPNG.Name())
	tmpPNG.Close()

	var args []string
	if isResvg {
		// resvg 参数
		args = []string{
			"--zoom", "2",
		}
		// 尝试加载字体目录（如果存在）
		// resvg 支持通过 --use-fonts-dir 直接加载非系统字体
		if _, err := os.Stat("template/fonts"); err == nil {
			args = append(args, "--use-fonts-dir", "template/fonts")
		}
		args = append(args, tmpSVG.Name(), tmpPNG.Name())
	} else {
		// rsvg-convert 参数
		// 注意：rsvg-convert 不支持命令行直接指定字体目录，它依赖系统 Fontconfig
		// 在 Docker 环境下，需要将 fonts 复制到 /usr/share/fonts 并运行 fc-cache
		args = []string{
			"--zoom", "2",
			tmpSVG.Name(),
			"-o",
			tmpPNG.Name(),
		}
	}

	cmd := exec.Command(renderPath, args...)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("resvg failed: %w\nStderr: %s", err, stderr.String())
	}

	// 读取生成的 PNG
	pngBytes, err := os.ReadFile(tmpPNG.Name())
	if err != nil {
		return nil, fmt.Errorf("read png: %w", err)
	}

	return pngBytes, nil
}

// FetchImageFromURL 从 URL 获取图片
func FetchImageFromURL(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status: %d", resp.StatusCode)
	}

	imageBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return imageBytes, nil
}

// EncodeImageToBase64 将图片字节编码为 Base64
func EncodeImageToBase64(imageBytes []byte) string {
	return base64.StdEncoding.EncodeToString(imageBytes)
}
