package workflows

import "encoding/json"

// AnalyzeInput 账号分析请求入参（含昵称、简介、认证、统计与最近笔记）
type AnalyzeInput struct {
	NickName       string   `json:"nick_name"`
	Brief          string   `json:"brief"`
	Verified       string   `json:"verified,omitempty"`
	FollowCount    string   `json:"follow_count,omitempty"`
	FansCount      string   `json:"fans_count,omitempty"`
	LikesCount     string   `json:"likes_count,omitempty"`
	NoteCount      string   `json:"note_count,omitempty"`
	RecentTitles   []string `json:"recent_titles,omitempty"`
	RecentContents []string `json:"recent_contents,omitempty"`
}

// AnalysisResult workflow 返回的分析结果结构（用于本包序列化/校验）
type AnalysisResult struct {
	Category       string `json:"category"`
	SubCategory    string `json:"sub_category"`
	Monetization   string `json:"monetization"`
	Tone           string `json:"tone"`
	ContentStyle   string `json:"content_style"`
	TargetAudience string `json:"target_audience"`
}

// AnalyzeAccount 根据用户信息与最近笔记分析账号，返回 JSON 字符串。
// 当前为占位实现，返回示例 JSON；后续可替换为 HTTP/LLM 调用。
func AnalyzeAccount(input *AnalyzeInput) (string, error) {
	if input == nil {
		return "", nil
	}
	result := AnalysisResult{
		Category:       "",
		SubCategory:    "",
		Monetization:   "",
		Tone:           "",
		ContentStyle:   "",
		TargetAudience: "",
	}
	// 占位：可根据 input.NickName / input.Brief 等调用外部服务后填充 result
	raw, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
