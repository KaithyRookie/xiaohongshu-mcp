package xiaohongshu

import (
	"context"
	"encoding/json"
	"strconv"

	workflows "github.com/xpzouying/xiaohongshu-mcp/.github/workflows"
)

// AccountAnalyzerInput 账号分析输入：基本信息、统计数据、最近 10 条笔记标题与内容
type AccountAnalyzerInput struct {
	NickName       string   // 昵称
	Brief          string   // 简介
	Verified       string   // 认证状态（可选）
	FollowCount    string   // 关注数
	FansCount      string   // 粉丝数
	LikesCount     string   // 获赞量
	NoteCount      string   // 笔记数
	RecentTitles   []string // 最近 10 条笔记标题
	RecentContents []string // 最近 10 条笔记内容
}

// AccountAnalysisWorkflow 调用 workflow 分析的接口，便于测试或替换实现
type AccountAnalysisWorkflow interface {
	AnalyzeAccount(input *workflows.AnalyzeInput) (string, error)
}

// DefaultWorkflow 默认使用 workflows 包的 AnalyzeAccount
type DefaultWorkflow struct{}

func (DefaultWorkflow) AnalyzeAccount(input *workflows.AnalyzeInput) (string, error) {
	return workflows.AnalyzeAccount(input)
}

// AccountAnalyzer 账号分析器
type AccountAnalyzer struct {
	workflow AccountAnalysisWorkflow
}

// NewAccountAnalyzer 使用默认 workflow 创建分析器
func NewAccountAnalyzer() *AccountAnalyzer {
	return &AccountAnalyzer{workflow: &DefaultWorkflow{}}
}

// NewAccountAnalyzerWithWorkflow 使用自定义 workflow 创建分析器
func NewAccountAnalyzerWithWorkflow(w AccountAnalysisWorkflow) *AccountAnalyzer {
	return &AccountAnalyzer{workflow: w}
}

// Analyze 根据已组装的输入执行分析，返回反序列化后的结果
func (a *AccountAnalyzer) Analyze(ctx context.Context, input *AccountAnalyzerInput) (*AccountAnalysisResult, error) {
	if input == nil {
		return nil, nil
	}
	winput := toWorkflowInput(input)
	jsonStr, err := a.workflow.AnalyzeAccount(winput)
	if err != nil {
		return nil, err
	}
	var result AccountAnalysisResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AnalyzeFromProfile 从用户主页与笔记详情组装输入并分析
func (a *AccountAnalyzer) AnalyzeFromProfile(ctx context.Context, profile *UserProfileResponse, details []*FeedDetailResponse) (*AccountAnalysisResult, error) {
	input := BuildAccountAnalyzerInput(profile, details)
	return a.Analyze(ctx, input)
}

// BuildAccountAnalyzerInput 从 UserProfileResponse 与最多 10 条 FeedDetailResponse 组装 AccountAnalyzerInput
func BuildAccountAnalyzerInput(profile *UserProfileResponse, details []*FeedDetailResponse) *AccountAnalyzerInput {
	if profile == nil {
		return nil
	}
	input := &AccountAnalyzerInput{
		NickName:       profile.UserBasicInfo.Nickname,
		Brief:          profile.UserBasicInfo.Desc,
		RecentTitles:   make([]string, 0, 10),
		RecentContents: make([]string, 0, 10),
	}
	// 从 Interactions 解析关注数、粉丝数、获赞量
	for _, i := range profile.Interactions {
		switch i.Type {
		case "follows":
			input.FollowCount = i.Count
		case "fans":
			input.FansCount = i.Count
		case "interaction":
			input.LikesCount = i.Count
		}
	}
	// 笔记数：优先从 Interactions 取，否则用 Feeds 长度
	for _, i := range profile.Interactions {
		if i.Name == "笔记" || i.Type == "notes" {
			input.NoteCount = i.Count
			break
		}
	}
	if input.NoteCount == "" {
		input.NoteCount = strconv.Itoa(len(profile.Feeds))
	}

	// 最近 10 条标题：从 profile.Feeds 取
	n := 10
	if len(profile.Feeds) < n {
		n = len(profile.Feeds)
	}
	for i := 0; i < n; i++ {
		input.RecentTitles = append(input.RecentTitles, profile.Feeds[i].NoteCard.DisplayTitle)
	}

	// 最近 10 条内容：从 details 取 Title + Desc，与 profile 顺序对应按 feed ID 匹配或按顺序取
	if len(details) > 0 {
		m := 10
		if len(details) < m {
			m = len(details)
		}
		for i := 0; i < m; i++ {
			d := details[i]
			if d != nil && d.Note.Desc != "" {
				input.RecentContents = append(input.RecentContents, d.Note.Title+"\n"+d.Note.Desc)
			} else if d != nil {
				input.RecentContents = append(input.RecentContents, d.Note.Title)
			}
		}
	}
	// 若未传 details，则只保证 RecentTitles 有值，RecentContents 可为空
	return input
}

func toWorkflowInput(in *AccountAnalyzerInput) *workflows.AnalyzeInput {
	if in == nil {
		return nil
	}
	titles := make([]string, len(in.RecentTitles))
	copy(titles, in.RecentTitles)
	contents := make([]string, len(in.RecentContents))
	copy(contents, in.RecentContents)
	return &workflows.AnalyzeInput{
		NickName:       in.NickName,
		Brief:          in.Brief,
		Verified:       in.Verified,
		FollowCount:    in.FollowCount,
		FansCount:      in.FansCount,
		LikesCount:     in.LikesCount,
		NoteCount:      in.NoteCount,
		RecentTitles:   titles,
		RecentContents: contents,
	}
}
