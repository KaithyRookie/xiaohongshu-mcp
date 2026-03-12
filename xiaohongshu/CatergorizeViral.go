package xiaohongshu

import (
	"bufio"
	"context"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// ViralRule 爆款判定规则
type ViralRule struct {
	LikeRatioThreshold float64 // 点赞数/粉丝数比例阈值，如 0.01 表示 1%
	MinLikes30Days     int64   // 30 天内笔记的最小点赞数算爆款，如 10000（万赞）
	MinCommentHits     int     // 评论中命中关键词条数 >= 此值即算爆款，如 3
}

// DefaultViralRule 默认爆款规则
var DefaultViralRule = ViralRule{
	LikeRatioThreshold: 0.1,
	MinLikes30Days:     10000,
	MinCommentHits:     3,
}

// ViralNoteRow 爆款笔记表格行：标题、文案、链接
type ViralNoteRow struct {
	Title string `json:"title"`
	Desc  string `json:"desc"`
	Link  string `json:"link"`
}

// FeedDetailInput 调用方传入的单条笔记详情，用于 CategorizeViral
type FeedDetailInput struct {
	FeedID    string
	XsecToken string
	Detail    *FeedDetailResponse
}

// ParseCount 解析前端展示的计数字符串，如 "1234"、"1.2万"、"10w"，返回整数
func ParseCount(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	s = strings.ReplaceAll(s, ",", "")
	if idx := strings.Index(s, "万"); idx != -1 {
		numStr := strings.TrimSpace(s[:idx])
		f, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			return 0
		}
		return int64(f * 10000)
	}
	reW := regexp.MustCompile(`(?i)^([\d.]+)\s*w\s*$`)
	if m := reW.FindStringSubmatch(strings.TrimSpace(s)); len(m) > 1 {
		f, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return 0
		}
		return int64(f * 10000)
	}
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

// GetFansCount 从 UserProfileResponse.Interactions 中取粉丝数
func GetFansCount(interactions []UserInteractions) int64 {
	for _, v := range interactions {
		if strings.Contains(v.Name, "粉丝") {
			return ParseCount(v.Count)
		}
	}
	return 0
}

// CountCommentKeywordHits 统计评论中包含任一关键词的评论条数，每条评论只计一次
func CountCommentKeywordHits(comments []Comment, keywords []string) int {
	if len(keywords) == 0 {
		return 0
	}
	count := 0
	for _, c := range comments {
		content := strings.TrimSpace(c.Content)
		if content == "" {
			continue
		}
		for _, kw := range keywords {
			if strings.Contains(content, kw) {
				count++
				break
			}
		}
	}
	return count
}

// IsViral 判断一条笔记是否为爆款
func IsViral(detail *FeedDetail, comments []Comment, fansCount int64, keywords []string, rule ViralRule) bool {
	likes := ParseCount(detail.InteractInfo.LikedCount)
	if len(keywords) > 0 {
		hits := CountCommentKeywordHits(comments, keywords)
		if hits >= rule.MinCommentHits {
			return true
		}
	}
	if fansCount > 0 {
		ratio := float64(likes) / float64(fansCount)
		if ratio >= rule.LikeRatioThreshold {
			return true
		}
	}
	noteTime := time.UnixMilli(detail.Time)
	if time.Since(noteTime) <= 30*24*time.Hour && likes >= rule.MinLikes30Days {
		return true
	}
	return false
}

// LoadKeywords 从 path 指定文件加载关键词，解析规则：空行跳过、# 开头为注释、去重
func LoadKeywords(path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	seen := make(map[string]bool)
	var list []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !seen[line] {
			seen[line] = true
			list = append(list, line)
		}
	}
	return list, scanner.Err()
}

// CategorizeViral 从已拉取的 profile 与每条笔记详情中筛选爆款，返回表格行
func CategorizeViral(profile *UserProfileResponse, feedDetails []FeedDetailInput, keywords []string, rule ViralRule) []ViralNoteRow {
	fansCount := GetFansCount(profile.Interactions)
	var rows []ViralNoteRow
	for _, fd := range feedDetails {
		if fd.Detail == nil {
			continue
		}
		comments := fd.Detail.Comments.List
		if !IsViral(&fd.Detail.Note, comments, fansCount, keywords, rule) {
			continue
		}
		link := "https://www.xiaohongshu.com/explore/" + fd.FeedID + "?xsec_token=" + fd.XsecToken + "&xsec_source=pc_feed"
		rows = append(rows, ViralNoteRow{
			Title: fd.Detail.Note.Title,
			Desc:  fd.Detail.Note.Desc,
			Link:  link,
		})
	}
	return rows
}

// FormatViralTable 将爆款行格式化为 Markdown 表格
func FormatViralTable(rows []ViralNoteRow) string {
	if len(rows) == 0 {
		return "暂无符合标准的爆款笔记。"
	}
	const maxCellLen = 200
	var b strings.Builder
	b.WriteString("| 标题 | 文案 | 链接 |\n| --- | --- | --- |\n")
	for _, r := range rows {
		title := escapeTableCell(r.Title, maxCellLen)
		desc := escapeTableCell(r.Desc, maxCellLen)
		b.WriteString("| ")
		b.WriteString(title)
		b.WriteString(" | ")
		b.WriteString(desc)
		b.WriteString(" | ")
		b.WriteString(r.Link)
		b.WriteString(" |\n")
	}
	return b.String()
}

func escapeTableCell(s string, maxLen int) string {
	r := []rune(s)
	if len(r) > maxLen {
		r = r[:maxLen]
		s = string(r) + "..."
	} else {
		s = string(r)
	}
	s = strings.ReplaceAll(s, "|", "｜")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

// profilePathRegex 匹配 /user/profile/{userID}
var profilePathRegex = regexp.MustCompile(`(?i)/user/profile/([a-zA-Z0-9]+)`)

// parseProfileURL 从个人主页链接解析 userID 与 xsec_token（若有）
func parseProfileURL(raw string) (userID, xsecToken string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", errEmptyProfileURL
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", err
	}
	path := u.Path
	if u.RawPath != "" {
		path = u.RawPath
	}
	m := profilePathRegex.FindStringSubmatch(path)
	if len(m) < 2 {
		return "", "", errInvalidProfileURL
	}
	userID = m[1]
	xsecToken = strings.TrimSpace(u.Query().Get("xsec_token"))
	return userID, xsecToken, nil
}

var errEmptyProfileURL = &profileURLError{msg: "profile url is empty"}
var errInvalidProfileURL = &profileURLError{msg: "profile url path must match /user/profile/{userID}"}

type profileURLError struct{ msg string }

func (e *profileURLError) Error() string { return e.msg }

// ViralProfileURLOptions 个人主页爆款拉取的可选 token
type ViralProfileURLOptions struct {
	TokenPCFeed string // pc_feed，个人主页入口；URL 无 token 时用此
	TokenPCUser string // pc_user，访问笔记详情与评论区时使用
}

// DefaultKeywordsPath 默认关键词文件路径
const DefaultKeywordsPath = "docs/viral_keywords.txt"

// FindViralFromProfileURL 从个人主页链接拉取数据并筛选爆款，返回爆款行与表格字符串。
// page 由调用方创建并管理；opts 可为 nil，提供时按 TokenPCFeed/TokenPCUser 区分使用。
func FindViralFromProfileURL(ctx context.Context, profileURL string, page *rod.Page, opts *ViralProfileURLOptions) ([]ViralNoteRow, string, error) {
	userID, xsecToken, err := parseProfileURL(profileURL)
	if err != nil {
		return nil, "", err
	}
	tokenPCFeed := ""
	if opts != nil {
		tokenPCFeed = strings.TrimSpace(opts.TokenPCFeed)
	}
	if xsecToken == "" && tokenPCFeed != "" {
		xsecToken = tokenPCFeed
	}
	if xsecToken == "" {
		fl := NewFeedsListAction(page)
		feeds, err := fl.GetFeedsList(ctx)
		if err != nil || len(feeds) == 0 {
			return nil, "", errNoXsecToken
		}
		xsecToken = feeds[0].XsecToken
	}
	profileAction := NewUserProfileAction(page)
	profile, err := profileAction.UserProfile(ctx, userID, xsecToken)
	if err != nil {
		return nil, "", err
	}
	tokenPCUser := ""
	if opts != nil {
		tokenPCUser = strings.TrimSpace(opts.TokenPCUser)
	}
	detailAction := NewFeedDetailAction(page)
	var feedDetails []FeedDetailInput
	for _, f := range profile.Feeds {
		token := tokenPCUser
		if token == "" {
			token = f.XsecToken
		}
		if token == "" {
			token = xsecToken
		}
		detail, err := detailAction.GetFeedDetailWithConfig(ctx, f.ID, token, true, DefaultCommentLoadConfig())
		if err != nil {
			continue
		}
		feedDetails = append(feedDetails, FeedDetailInput{FeedID: f.ID, XsecToken: token, Detail: detail})
	}
	keywordsPath := DefaultKeywordsPath
	if _, err := os.Stat(keywordsPath); err != nil {
		keywordsPath = filepath.Join("..", "docs", "viral_keywords.txt")
	}
	keywords, _ := LoadKeywords(keywordsPath)
	rows := CategorizeViral(profile, feedDetails, keywords, DefaultViralRule)
	table := FormatViralTable(rows)
	return rows, table, nil
}

var errNoXsecToken = &profileURLError{msg: "url has no xsec_token and failed to get from feeds list"}
