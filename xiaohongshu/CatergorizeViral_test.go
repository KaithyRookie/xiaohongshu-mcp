package xiaohongshu

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xpzouying/xiaohongshu-mcp/browser"
)

// TestParseCount 单元测试：解析计数字符串
func TestParseCount(t *testing.T) {
	tests := []struct {
		in   string
		want int64
	}{
		{"", 0},
		{"1234", 1234},
		{"1.2万", 12000},
		{"10万", 100000},
		{"10w", 100000},
		{" 1.5万 ", 15000},
	}
	for _, tt := range tests {
		got := ParseCount(tt.in)
		if got != tt.want {
			t.Errorf("ParseCount(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// TestFindViralFromProfileURL_Manual 独立测试：输入个人主页链接，输出爆款表格到本地文件。
//
// 输入：环境变量 XHS_PROFILE_URL（个人主页链接，必填）
// 输出：表格写入 XHS_VIRAL_OUTPUT 指定路径，默认 viral_output.md
// 可选：XHS_XSEC_TOKEN_PC_FEED / XHS_XSEC_TOKEN_PC_USER 区分 token；或仅设 XHS_XSEC_TOKEN 同时作为两者
//
// PowerShell 示例：
//
//	$env:XHS_PROFILE_URL="https://www.xiaohongshu.com/user/profile/xxx"
//	$env:XHS_VIRAL_OUTPUT=".\output\viral_result.md"
//	go test -v -run TestFindViralFromProfileURL_Manual ./xiaohongshu
func TestFindViralFromProfileURL_Manual(t *testing.T) {
	profileURL := strings.TrimSpace(os.Getenv("XHS_PROFILE_URL"))
	if profileURL == "" {
		t.Skip("skip: set XHS_PROFILE_URL (e.g. $env:XHS_PROFILE_URL=\"https://www.xiaohongshu.com/user/profile/xxx\")")
	}
	tokenPCFeed := strings.TrimSpace(os.Getenv("XHS_XSEC_TOKEN_PC_FEED"))
	tokenPCUser := strings.TrimSpace(os.Getenv("XHS_XSEC_TOKEN_PC_USER"))
	if tokenPCFeed == "" && tokenPCUser == "" {
		tokenPCFeed = strings.TrimSpace(os.Getenv("XHS_XSEC_TOKEN"))
		tokenPCUser = tokenPCFeed
	}
	var opts *ViralProfileURLOptions
	if tokenPCFeed != "" || tokenPCUser != "" {
		opts = &ViralProfileURLOptions{TokenPCFeed: tokenPCFeed, TokenPCUser: tokenPCUser}
	}

	outputPath := strings.TrimSpace(os.Getenv("XHS_VIRAL_OUTPUT"))
	if outputPath == "" {
		outputPath = "viral_output.md"
	}
	if dir := filepath.Dir(outputPath); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("mkdir output dir: %v", err)
		}
	}

	b := browser.NewBrowser(false)
	defer b.Close()
	page := b.NewPage()
	defer page.Close()

	ctx := context.Background()
	rows, table, err := FindViralFromProfileURL(ctx, profileURL, page, opts)
	if err != nil {
		t.Fatalf("FindViralFromProfileURL: %v", err)
	}
	if err := os.WriteFile(outputPath, []byte(table), 0644); err != nil {
		t.Fatalf("write output file: %v", err)
	}
	t.Logf("爆款数量: %d, 已写入: %s", len(rows), outputPath)
}
