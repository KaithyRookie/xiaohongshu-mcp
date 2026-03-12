package xiaohongshu

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	workflows "github.com/xpzouying/xiaohongshu-mcp/.github/workflows"
)

// mockWorkflow 返回预设的 JSON 字符串，用于单元测试
type mockWorkflow struct {
	jsonResp string
	err     error
}

func (m *mockWorkflow) AnalyzeAccount(input *workflows.AnalyzeInput) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return m.jsonResp, nil
}

// spyWorkflow 记录最近一次收到的 AnalyzeInput，用于验证 toWorkflowInput 的转换
type spyWorkflow struct {
	lastInput *workflows.AnalyzeInput
	jsonResp  string
}

func (s *spyWorkflow) AnalyzeAccount(input *workflows.AnalyzeInput) (string, error) {
	s.lastInput = input
	if s.jsonResp != "" {
		return s.jsonResp, nil
	}
	return `{"category":"","sub_category":"","monetization":"","tone":"","content_style":"","target_audience":""}`, nil
}

// ==================== DefaultWorkflow.AnalyzeAccount ====================

func TestDefaultWorkflow_AnalyzeAccount_NilInput(t *testing.T) {
	var w DefaultWorkflow
	got, err := w.AnalyzeAccount(nil)
	require.NoError(t, err)
	require.Equal(t, "", got)
}

func TestDefaultWorkflow_AnalyzeAccount_ValidInput(t *testing.T) {
	var w DefaultWorkflow
	input := &workflows.AnalyzeInput{NickName: "昵称", Brief: "简介"}
	got, err := w.AnalyzeAccount(input)
	require.NoError(t, err)
	require.NotEmpty(t, got)
	var result AccountAnalysisResult
	require.NoError(t, json.Unmarshal([]byte(got), &result))
}

// ==================== NewAccountAnalyzer ====================

func TestNewAccountAnalyzer_ReturnsAnalyzerWithDefaultWorkflow(t *testing.T) {
	a := NewAccountAnalyzer()
	require.NotNil(t, a)
	require.NotNil(t, a.workflow)
	ctx := context.Background()
	input := &AccountAnalyzerInput{NickName: "n", Brief: "b"}
	result, err := a.Analyze(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, "", result.Category)
	require.Equal(t, "", result.TargetAudience)
}

// ==================== NewAccountAnalyzerWithWorkflow ====================

func TestNewAccountAnalyzerWithWorkflow_UsesInjectedWorkflow(t *testing.T) {
	customJSON := `{"category":"定制","sub_category":"","monetization":"","tone":"","content_style":"","target_audience":""}`
	mock := &mockWorkflow{jsonResp: customJSON}
	a := NewAccountAnalyzerWithWorkflow(mock)
	require.NotNil(t, a)
	ctx := context.Background()
	result, err := a.Analyze(ctx, &AccountAnalyzerInput{NickName: "x", Brief: "y"})
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, "定制", result.Category) // 证明使用的是注入的 mock 而非默认 workflow
}

// ==================== Analyze ====================

func TestAnalyze_NilInput(t *testing.T) {
	a := NewAccountAnalyzer()
	ctx := context.Background()
	result, err := a.Analyze(ctx, nil)
	require.NoError(t, err)
	require.Nil(t, result)
}

func TestAnalyze_Success_DeserializesResult(t *testing.T) {
	validJSON := `{"category":"生活","sub_category":"美食","monetization":"无","tone":"轻松","content_style":"图文","target_audience":"年轻女性"}`
	a := NewAccountAnalyzerWithWorkflow(&mockWorkflow{jsonResp: validJSON})
	ctx := context.Background()
	input := &AccountAnalyzerInput{NickName: "测试", Brief: "简介"}
	result, err := a.Analyze(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, "生活", result.Category)
	require.Equal(t, "美食", result.SubCategory)
	require.Equal(t, "无", result.Monetization)
	require.Equal(t, "轻松", result.Tone)
	require.Equal(t, "图文", result.ContentStyle)
	require.Equal(t, "年轻女性", result.TargetAudience)
}

func TestAnalyze_InvalidJSON_ReturnsError(t *testing.T) {
	a := NewAccountAnalyzerWithWorkflow(&mockWorkflow{jsonResp: "not valid json"})
	ctx := context.Background()
	input := &AccountAnalyzerInput{NickName: "x", Brief: "y"}
	result, err := a.Analyze(ctx, input)
	require.Error(t, err)
	require.Nil(t, result)
}

func TestAnalyze_WorkflowReturnsError_PropagatesError(t *testing.T) {
	a := NewAccountAnalyzerWithWorkflow(&mockWorkflow{err: fmt.Errorf("workflow error")})
	ctx := context.Background()
	input := &AccountAnalyzerInput{NickName: "x", Brief: "y"}
	result, err := a.Analyze(ctx, input)
	require.Error(t, err)
	require.Nil(t, result)
}

// ==================== AnalyzeFromProfile ====================

func TestAnalyzeFromProfile_NilProfile_ReturnsNilResult(t *testing.T) {
	a := NewAccountAnalyzerWithWorkflow(&mockWorkflow{jsonResp: "{}"})
	ctx := context.Background()
	result, err := a.AnalyzeFromProfile(ctx, nil, nil)
	require.NoError(t, err)
	require.Nil(t, result)
}

func TestAnalyzeFromProfile_ValidProfile_CallsAnalyzeWithBuiltInput(t *testing.T) {
	validJSON := `{"category":"美妆","sub_category":"护肤","monetization":"品牌合作","tone":"专业","content_style":"教程","target_audience":"护肤爱好者"}`
	a := NewAccountAnalyzerWithWorkflow(&mockWorkflow{jsonResp: validJSON})
	ctx := context.Background()
	profile := &UserProfileResponse{
		UserBasicInfo: UserBasicInfo{Nickname: "博主", Desc: "美妆达人"},
		Interactions:  []UserInteractions{{Type: "fans", Name: "粉丝", Count: "5000"}},
		Feeds:         []Feed{{ID: "f1", NoteCard: NoteCard{DisplayTitle: "秋冬护肤"}}},
	}
	result, err := a.AnalyzeFromProfile(ctx, profile, nil)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, "美妆", result.Category)
	require.Equal(t, "护肤", result.SubCategory)
}

// ==================== BuildAccountAnalyzerInput ====================

func TestBuildAccountAnalyzerInput_NilProfile_ReturnsNil(t *testing.T) {
	got := BuildAccountAnalyzerInput(nil, nil)
	require.Nil(t, got)
}

func TestBuildAccountAnalyzerInput_EmptyProfile_FillsBasicInfoOnly(t *testing.T) {
	profile := &UserProfileResponse{
		UserBasicInfo: UserBasicInfo{Nickname: "测试用户", Desc: "个人简介"},
		Interactions:  nil,
		Feeds:         nil,
	}
	got := BuildAccountAnalyzerInput(profile, nil)
	require.NotNil(t, got)
	require.Equal(t, "测试用户", got.NickName)
	require.Equal(t, "个人简介", got.Brief)
	require.Empty(t, got.FollowCount)
	require.Empty(t, got.FansCount)
	require.Empty(t, got.LikesCount)
	require.Equal(t, "0", got.NoteCount)
	require.Empty(t, got.RecentTitles)
	require.Empty(t, got.RecentContents)
}

func TestBuildAccountAnalyzerInput_WithInteractions_MapsFollowsFansInteraction(t *testing.T) {
	profile := &UserProfileResponse{
		UserBasicInfo: UserBasicInfo{Nickname: "小红", Desc: "分享生活"},
		Interactions: []UserInteractions{
			{Type: "follows", Name: "关注", Count: "100"},
			{Type: "fans", Name: "粉丝", Count: "1000"},
			{Type: "interaction", Name: "获赞与收藏", Count: "5000"},
		},
		Feeds: []Feed{
			{ID: "f1", NoteCard: NoteCard{DisplayTitle: "标题1"}},
			{ID: "f2", NoteCard: NoteCard{DisplayTitle: "标题2"}},
		},
	}
	got := BuildAccountAnalyzerInput(profile, nil)
	require.NotNil(t, got)
	require.Equal(t, "100", got.FollowCount)
	require.Equal(t, "1000", got.FansCount)
	require.Equal(t, "5000", got.LikesCount)
	require.Equal(t, "2", got.NoteCount)
	require.Len(t, got.RecentTitles, 2)
	require.Equal(t, "标题1", got.RecentTitles[0])
	require.Equal(t, "标题2", got.RecentTitles[1])
	require.Empty(t, got.RecentContents)
}

func TestBuildAccountAnalyzerInput_NoteCountFromInteractions_WhenTypeNotes(t *testing.T) {
	profile := &UserProfileResponse{
		UserBasicInfo: UserBasicInfo{Nickname: "u", Desc: ""},
		Interactions:  []UserInteractions{{Type: "notes", Name: "笔记", Count: "99"}},
		Feeds:        []Feed{{ID: "f1", NoteCard: NoteCard{DisplayTitle: "t"}}},
	}
	got := BuildAccountAnalyzerInput(profile, nil)
	require.NotNil(t, got)
	require.Equal(t, "99", got.NoteCount)
}

func TestBuildAccountAnalyzerInput_WithDetails_FillsRecentContents(t *testing.T) {
	profile := &UserProfileResponse{
		UserBasicInfo: UserBasicInfo{Nickname: "u", Desc: "desc"},
		Feeds: []Feed{
			{ID: "f1", NoteCard: NoteCard{DisplayTitle: "标题A"}},
			{ID: "f2", NoteCard: NoteCard{DisplayTitle: "标题B"}},
		},
	}
	details := []*FeedDetailResponse{
		{Note: FeedDetail{Title: "标题A", Desc: "正文A"}},
		{Note: FeedDetail{Title: "标题B", Desc: ""}},
	}
	got := BuildAccountAnalyzerInput(profile, details)
	require.NotNil(t, got)
	require.Len(t, got.RecentTitles, 2)
	require.Len(t, got.RecentContents, 2)
	require.Equal(t, "标题A\n正文A", got.RecentContents[0])
	require.Equal(t, "标题B", got.RecentContents[1])
}

func TestBuildAccountAnalyzerInput_RecentTitles_CapsAt10(t *testing.T) {
	feeds := make([]Feed, 12)
	for i := range feeds {
		feeds[i] = Feed{ID: fmt.Sprintf("f%d", i), NoteCard: NoteCard{DisplayTitle: fmt.Sprintf("标题%d", i)}}
	}
	profile := &UserProfileResponse{
		UserBasicInfo: UserBasicInfo{Nickname: "u", Desc: ""},
		Feeds:         feeds,
	}
	got := BuildAccountAnalyzerInput(profile, nil)
	require.NotNil(t, got)
	require.Len(t, got.RecentTitles, 10)
	require.Equal(t, "标题0", got.RecentTitles[0])
	require.Equal(t, "标题9", got.RecentTitles[9])
}

func TestBuildAccountAnalyzerInput_DetailsWithNilElement_SkipsNil(t *testing.T) {
	profile := &UserProfileResponse{
		UserBasicInfo: UserBasicInfo{Nickname: "u", Desc: ""},
		Feeds:         []Feed{{ID: "f1", NoteCard: NoteCard{DisplayTitle: "标题1"}}},
	}
	details := []*FeedDetailResponse{
		{Note: FeedDetail{Title: "标题1", Desc: "正文1"}},
		nil,
	}
	got := BuildAccountAnalyzerInput(profile, details)
	require.NotNil(t, got)
	require.Len(t, got.RecentContents, 1)
	require.Equal(t, "标题1\n正文1", got.RecentContents[0])
}

func TestBuildAccountAnalyzerInput_DetailsMoreThan10_OnlyFirst10Contents(t *testing.T) {
	feeds := make([]Feed, 12)
	for i := range feeds {
		feeds[i] = Feed{ID: fmt.Sprintf("f%d", i), NoteCard: NoteCard{DisplayTitle: fmt.Sprintf("标题%d", i)}}
	}
	details := make([]*FeedDetailResponse, 12)
	for i := range details {
		details[i] = &FeedDetailResponse{Note: FeedDetail{Title: fmt.Sprintf("标题%d", i), Desc: fmt.Sprintf("正文%d", i)}}
	}
	profile := &UserProfileResponse{
		UserBasicInfo: UserBasicInfo{Nickname: "u", Desc: ""},
		Feeds:         feeds,
	}
	got := BuildAccountAnalyzerInput(profile, details)
	require.NotNil(t, got)
	require.Len(t, got.RecentContents, 10)
	require.Equal(t, "标题0\n正文0", got.RecentContents[0])
	require.Equal(t, "标题9\n正文9", got.RecentContents[9])
}

// ==================== toWorkflowInput（通过 spy 验证传入 workflow 的入参） ====================

func TestAnalyze_PassesCorrectWorkflowInput_ToWorkflow(t *testing.T) {
	spy := &spyWorkflow{}
	a := NewAccountAnalyzerWithWorkflow(spy)
	ctx := context.Background()
	input := &AccountAnalyzerInput{
		NickName:       "昵称",
		Brief:          "简介",
		Verified:       "已认证",
		FollowCount:    "10",
		FansCount:      "20",
		LikesCount:     "30",
		NoteCount:      "5",
		RecentTitles:   []string{"标题A", "标题B"},
		RecentContents: []string{"内容A", "内容B"},
	}
	_, err := a.Analyze(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, spy.lastInput)
	require.Equal(t, "昵称", spy.lastInput.NickName)
	require.Equal(t, "简介", spy.lastInput.Brief)
	require.Equal(t, "已认证", spy.lastInput.Verified)
	require.Equal(t, "10", spy.lastInput.FollowCount)
	require.Equal(t, "20", spy.lastInput.FansCount)
	require.Equal(t, "30", spy.lastInput.LikesCount)
	require.Equal(t, "5", spy.lastInput.NoteCount)
	require.Equal(t, []string{"标题A", "标题B"}, spy.lastInput.RecentTitles)
	require.Equal(t, []string{"内容A", "内容B"}, spy.lastInput.RecentContents)
}
