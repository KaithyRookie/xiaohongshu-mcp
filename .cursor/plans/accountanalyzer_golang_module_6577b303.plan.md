---
name: AccountAnalyzer Golang Module
overview: 实现 AccountAnalyzer 模块：从用户主页与笔记详情组装输入，调用 workflow 提供的分析接口获取 JSON，并反序列化为结构化分析结果；同时在 .github/workflows/workflow.go 中提供可被调用的分析方法。
todos: []
isProject: false
---

# AccountAnalyzer 模块实现计划

## 现状与依赖

- **[xiaohongshu/user_profile.go](xiaohongshu/user_profile.go)**：`UserProfileAction.UserProfile()` 返回 `*UserProfileResponse`，包含 `UserBasicInfo`（Nickname, Desc）、`Interactions`（关注/粉丝/获赞等）、`Feeds`（笔记列表，每条有 `NoteCard.DisplayTitle`、`Feed.ID`、`Feed.XsecToken`）。
- **[xiaohongshu/types.go](xiaohongshu/types.go)**：`UserBasicInfo`（Nickname, Desc）、`UserInteractions`（Type, Name, Count）、`Feed`、`FeedDetail`（Title, Desc）。
- **[xiaohongshu/feed_detail.go](xiaohongshu/feed_detail.go)**：`FeedDetailAction.GetFeedDetail(ctx, feedID, xsecToken, ...)` 返回 `*FeedDetailResponse`，其中 `Note` 含 `Title`、`Desc`（笔记标题与正文）。
- **[.github/workflows/workflow.go](.github/workflows/workflow.go)**：当前为空，需在此提供“接收输入、返回分析 JSON 字符串”的方法，供 AccountAnalyzer 调用。

认证状态：当前 `UserBasicInfo` 无认证字段，计划在 Analyzer 的输入结构里预留可选字段 `Verified string`，便于后续扩展。

---

## 1. 定义 workflow 的输入/输出与接口（.github/workflows）

- **包名**：`workflows`（目录 `.github/workflows`，import 路径为 `github.com/xpzouying/xiaohongshu-mcp/.github/workflows`）。
- **发送给 workflow 的输入**（你提到的 Map 含 nick_name、brief，并扩展为完整上下文）：
  - 定义结构体，例如 `AnalyzeInput`，包含：
    - `NickName`, `Brief`（必填）
    - 可选：`Verified`（认证状态）、`Stats`（关注数、粉丝数、获赞量、笔记数）、`RecentTitles []string`、`RecentContents []string`（最近 10 条标题与正文）。
  - 调用方将上述结构序列化为 JSON 后传入，或直接传结构体由 workflow 内部序列化（若需调用外部 API）。
- **workflow 提供的方法**：
  - 函数签名建议：`AnalyzeAccount(input *AnalyzeInput) (string, error)`
  - 返回：**JSON 字符串**，格式与下面“分析结果”一致。
- **分析结果 JSON 结构**（与返回示例一致，用于反序列化）可在 workflow 包内定义一份 `AnalysisResult` 结构体，便于测试或复用；真正反序列化到业务侧在 xiaohongshu 包中做。

---

## 2. 实现 .github/workflows/workflow.go

- 在 [.github/workflows/workflow.go](.github/workflows/workflow.go) 中：
  - 定义 `AnalyzeInput` 结构体（含 NickName, Brief, Verified, Stats, RecentTitles, RecentContents 等字段，与上文一致）。
  - 定义 `AnalysisResult` 结构体（category, sub_category, monetization, tone, content_style, target_audience），仅用于本包内或返回前校验；业务侧用 xiaohongshu 包中的结构体反序列化。
  - 实现 `AnalyzeAccount(input *AnalyzeInput) (string, error)`：
    - 若当前无真实后端（如 LLM/HTTP 服务），可先返回写死的示例 JSON 或基于 `input.NickName`/`input.Brief` 的占位实现，以便 AccountAnalyzer 对接与联调。
    - 后续将此处替换为真实 HTTP 调用或 SDK 调用。
- 不修改现有 YAML workflow 文件（若有），仅在该目录下增加 Go API。

---

## 3. xiaohongshu 包中的类型与 AccountAnalyzer

- **分析结果结构体**（与返回 JSON 一致，用于反序列化）  
在 [xiaohongshu/types.go](xiaohongshu/types.go) 或 [xiaohongshu/AccountAnalyzer.go](xiaohongshu/AccountAnalyzer.go) 中定义，例如：

```go
type AccountAnalysisResult struct {
    Category        string `json:"category"`
    SubCategory     string `json:"sub_category"`
    Monetization    string `json:"monetization"`
    Tone            string `json:"tone"`
    ContentStyle    string `json:"content_style"`
    TargetAudience  string `json:"target_audience"`
}
```

- **AccountAnalyzer 输入结构体**  
在 [xiaohongshu/AccountAnalyzer.go](xiaohongshu/AccountAnalyzer.go) 中定义，例如：
  - 用户基本信息：昵称、简介、认证状态（可选）
  - 统计数据：关注数、粉丝数、获赞量、笔记数
  - 最近 10 条笔记标题：`RecentTitles []string`
  - 最近 10 条笔记内容：`RecentContents []string`
  并提供一个从 `*UserProfileResponse` + 最多 10 条 `*FeedDetailResponse` 组装该输入结构的**构造函数/辅助函数**（从 `UserBasicInfo`、`Interactions`、`Feeds` 与详情列表填充）。
- **AccountAnalyzer 核心逻辑**  
  - 依赖：接收“可调用的 workflow 方法”，建议通过接口注入，例如 `type AccountAnalysisWorkflow interface { AnalyzeAccount(input *workflows.AnalyzeInput) (string, error) }`，默认实现为调用 `workflows.AnalyzeAccount`。
  - 流程：  
    1. 根据调用方传入的已组装好的输入结构，或通过辅助函数从 `UserProfileResponse` + 详情列表组装输入；  
    2. 将输入转换为 `workflows.AnalyzeInput`（含 nick_name、brief、统计与最近 10 条标题/内容）；  
    3. 调用 workflow 的 `AnalyzeAccount`，得到 JSON 字符串；  
    4. 使用 `json.Unmarshal` 反序列化为 `AccountAnalysisResult` 并返回。
  - 对外 API 建议：  
    - `Analyze(ctx context.Context, input *AccountAnalyzerInput) (*AccountAnalysisResult, error)`  
    - 可选：`AnalyzeFromProfile(ctx context.Context, profile *UserProfileResponse, details []*FeedDetailResponse) (*AccountAnalysisResult, error)`，内部从 profile + details 组装 `AccountAnalyzerInput`，再调用 `Analyze`。

---

## 4. 统计数据与“最近 10 条”的组装

- **Interactions** 为 `[]UserInteractions`，需按 `Type` 或 `Name` 解析出关注数、粉丝数、获赞与收藏、笔记数（若 API 有返回），并填入 `AccountAnalyzerInput` 的统计字段。
- **最近 10 条笔记**：  
  - 标题：取自 `UserProfileResponse.Feeds[i].NoteCard.DisplayTitle`（最多 10 条）。  
  - 内容：需来自笔记详情。对 `Feeds` 前 10 条的每条调用 `FeedDetailAction.GetFeedDetail(ctx, feed.ID, feed.XsecToken, false, ...)` 得到 `FeedDetailResponse`，取 `Note.Title` 与 `Note.Desc`；若已有详情列表，则用 `details` 中的 `Note.Title`、`Note.Desc` 填充 `RecentTitles`、`RecentContents`（与 profile 中顺序一致，不足 10 条则能取多少取多少）。

---

## 5. 数据流概览

```mermaid
flowchart LR
  subgraph input_sources [输入来源]
    Profile[UserProfileResponse]
    Details[FeedDetailResponse x10]
  end
  subgraph analyzer [AccountAnalyzer]
    Build[组装 AccountAnalyzerInput]
    ToWorkflow[转换为 workflows.AnalyzeInput]
    Call[调用 workflow.AnalyzeAccount]
    Parse[json.Unmarshal 到 AccountAnalysisResult]
  end
  subgraph workflow [.github/workflows/workflow.go]
    AnalyzeAccount[AnalyzeAccount 返回 JSON 字符串]
  end
  Profile --> Build
  Details --> Build
  Build --> ToWorkflow
  ToWorkflow --> Call
  Call --> AnalyzeAccount
  AnalyzeAccount --> Parse
  Parse --> Result[AccountAnalysisResult]
```



---

## 6. 文件变更清单


| 文件                                                               | 变更                                                                                                                                                                           |
| ---------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [.github/workflows/workflow.go](.github/workflows/workflow.go)   | 新增 `workflows` 包：`AnalyzeInput`、`AnalysisResult`、`AnalyzeAccount(input *AnalyzeInput) (string, error)`（可先占位实现返回示例 JSON）。                                                     |
| [xiaohongshu/AccountAnalyzer.go](xiaohongshu/AccountAnalyzer.go) | 定义 `AccountAnalyzerInput`、`AccountAnalysisResult`（若不放 types.go）、从 profile+details 组装的辅助函数、依赖 workflow 的 Analyzer 类型及 `Analyze`（与可选的 `AnalyzeFromProfile`）；调用 workflow 并反序列化。 |
| [xiaohongshu/types.go](xiaohongshu/types.go)                     | 可选：将 `AccountAnalysisResult` 移入此处统一管理类型。                                                                                                                                     |


---

## 7. 设计要点小结

- **workflow 只返回 JSON 字符串**，由 xiaohongshu 包反序列化为 `AccountAnalysisResult`，保证与示例 JSON（category, sub_category, monetization, tone, content_style, target_audience）一致。
- **输入**明确包含 nick_name、brief，以及统计数据与最近 10 条笔记标题与内容，便于 workflow 侧做账号/内容分析。
- **认证状态**在输入结构中以可选字段预留，不依赖当前 `UserBasicInfo` 是否具备该字段。
- **获取最近 10 条内容**依赖已有 `FeedDetailAction.GetFeedDetail`；若调用方已有详情数据，可直接用 `AnalyzeFromProfile(ctx, profile, details)` 避免重复请求。

