package narrator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/akira/wcup/internal/model"
)

const apiURL = "https://api.anthropic.com/v1/messages"
const modelID = "claude-sonnet-4-20250514"

type Narrator struct {
	apiKey string
	client *http.Client
}

// New creates a Narrator. If ANTHROPIC_API_KEY is not set, returns nil (use template fallback).
func New() *Narrator {
	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		return nil
	}
	return &Narrator{apiKey: key, client: &http.Client{}}
}

// NarrationRequest is the input for narration generation.
type NarrationRequest struct {
	Scenes  []SceneInput  `json:"scenes"`
	Context ContextInput  `json:"context"`
}

type SceneInput struct {
	Minute int    `json:"minute"`
	Type   string `json:"type"`
	Team   string `json:"team"`
	Player string `json:"player"`
	Facts  string `json:"facts"` // template narration as factual basis
}

type ContextInput struct {
	Home       string `json:"home"`
	Away       string `json:"away"`
	Stage      string `json:"stage"`
	FinalScore string `json:"final_score"`
}

// NarrationResult is the output from Claude.
type NarrationResult struct {
	Scenes []SceneOutput `json:"scenes"`
	Intro  string        `json:"intro"`
}

type SceneOutput struct {
	Title     string `json:"title"`
	Narration string `json:"narration"`
}

// GenerateNarration calls Claude API to rephrase template text into engaging narration.
func (n *Narrator) GenerateNarration(story *model.MatchStory) (*NarrationResult, error) {
	var inputs []SceneInput
	for _, s := range story.Scenes {
		inputs = append(inputs, SceneInput{
			Minute: s.Minute,
			Type:   s.Type,
			Team:   s.Team,
			Player: playerName(s, story),
			Facts:  s.Narration, // template narration = factual basis
		})
	}

	ctx := ContextInput{
		Home:       story.Home.Name,
		Away:       story.Away.Name,
		Stage:      fmt.Sprintf("%s %s", story.Competition, story.Stage),
		FinalScore: fmt.Sprintf("%d-%d", story.Home.Score, story.Away.Score),
	}

	factsJSON, _ := json.Marshal(NarrationRequest{Scenes: inputs, Context: ctx})

	prompt := fmt.Sprintf(`あなたはサッカーの語り手です。以下のワールドカップの試合データを、サッカーをあまり見ないライト層にも楽しめる紙芝居ナレーションに書き換えてください。

【絶対ルール】
1. 与えられた事実(facts)だけを使う。知識からの補完・推測・捏造は禁止。
2. 各場面のtitle: 30字以内の日本語。
3. 各場面のnarration: 90字以内の日本語。臨場感のある語り口で。
4. introは試合全体の導入文。80字以内。

【入力データ】
%s

【出力形式】以下のJSON形式のみ出力。他のテキストは出さない。
{
  "intro": "試合の導入文",
  "scenes": [
    {"title": "場面タイトル", "narration": "場面ナレーション"},
    ...
  ]
}

scenesの数は入力と同じ%d個にすること。`, string(factsJSON), len(inputs))

	resp, err := n.callAPI(prompt)
	if err != nil {
		return nil, err
	}

	var result NarrationResult
	if err := json.Unmarshal([]byte(resp), &result); err != nil {
		// Try to extract JSON from response
		start := bytes.IndexByte([]byte(resp), '{')
		end := bytes.LastIndexByte([]byte(resp), '}')
		if start >= 0 && end > start {
			if err2 := json.Unmarshal([]byte(resp[start:end+1]), &result); err2 != nil {
				return nil, fmt.Errorf("parse response: %w (raw: %s)", err2, resp[:min(200, len(resp))])
			}
		} else {
			return nil, fmt.Errorf("parse response: %w", err)
		}
	}

	return &result, nil
}

func playerName(s model.Scene, story *model.MatchStory) string {
	if len(s.PlayerIDs) == 0 {
		return ""
	}
	for _, p := range story.Players {
		if p.ID == s.PlayerIDs[0] {
			return p.Name
		}
	}
	return ""
}

type apiRequest struct {
	Model     string       `json:"model"`
	MaxTokens int          `json:"max_tokens"`
	Messages  []apiMessage `json:"messages"`
}

type apiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type apiResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (n *Narrator) callAPI(prompt string) (string, error) {
	reqBody := apiRequest{
		Model:     modelID,
		MaxTokens: 2048,
		Messages: []apiMessage{
			{Role: "user", Content: prompt},
		},
	}

	body, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", n.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := n.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("API request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	var apiResp apiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return "", fmt.Errorf("decode response: %w (status %d)", err, resp.StatusCode)
	}

	if apiResp.Error != nil {
		return "", fmt.Errorf("API error: %s", apiResp.Error.Message)
	}

	if len(apiResp.Content) == 0 {
		return "", fmt.Errorf("empty response (status %d)", resp.StatusCode)
	}

	return apiResp.Content[0].Text, nil
}
