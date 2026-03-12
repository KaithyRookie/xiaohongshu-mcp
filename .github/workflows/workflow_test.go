package workflows

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAnalyzeAccount_NilInput(t *testing.T) {
	got, err := AnalyzeAccount(nil)
	require.NoError(t, err)
	require.Equal(t, "", got)
}

func TestAnalyzeAccount_ValidInput_ReturnsValidJSON(t *testing.T) {
	input := &AnalyzeInput{
		NickName:     "测试用户",
		Brief:        "个人简介",
		FollowCount:  "100",
		FansCount:    "1000",
		RecentTitles: []string{"标题1"},
	}
	got, err := AnalyzeAccount(input)
	require.NoError(t, err)
	require.NotEmpty(t, got)

	var parsed AnalysisResult
	err = json.Unmarshal([]byte(got), &parsed)
	require.NoError(t, err)
	require.Equal(t, "", parsed.Category)
	require.Equal(t, "", parsed.SubCategory)
	require.Equal(t, "", parsed.Monetization)
	require.Equal(t, "", parsed.Tone)
	require.Equal(t, "", parsed.ContentStyle)
	require.Equal(t, "", parsed.TargetAudience)
}
