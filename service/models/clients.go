package models

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"github.com/manojrevenkar12-web/guided-practice-engine/service/curriculum"
	"github.com/manojrevenkar12-web/guided-practice-engine/service/verify"
)

// Prompt asks a model for an explanation in the card schema. The checker, not the prompt, decides what is shown.
func Prompt(it curriculum.Item) string {
	return fmt.Sprintf(`You are a friendly study companion for a school student. Explain how to solve this problem.
Problem (%s): %s
Reply with JSON only, in this shape:
{"hint": "one sentence that nudges without giving the answer",
 "steps": [{"kind": "identity" | "equation", "text": "what to do, in plain words", "math": "left = right"}],
 "answer": "the final answer"%s}
Rules: each step's "math" uses only numbers, x, y, + - * / ^ and brackets; "identity" means both sides are equal for every x,
"equation" means it is true at the solution. Never put the final answer in "hint".`, it.Topic, it.Prompt,
		map[bool]string{true: `,
 "graph": {"fn": "the function of x to plot", "x_min": number, "x_max": number, "points": [[x, y], ...]}`, false: ""}[it.Graph != nil])
}

// ParseExplanation reads a model reply, tolerating a fenced code block around the JSON.
func ParseExplanation(s string) (verify.Explanation, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	var ex verify.Explanation
	if err := json.Unmarshal([]byte(strings.TrimSpace(s)), &ex); err != nil {
		return ex, fmt.Errorf("reply is not the card JSON: %w", err)
	}
	return ex, nil
}

// HTTPModel calls an OpenAI-compatible chat completions endpoint (OpenAI, Mistral, Gemini's compatible API) or the
// Anthropic messages API. Prices are per call, set from config; the engine treats it exactly like a simulated model.
type HTTPModel struct {
	ModelName string
	Kind      string // "openai" or "anthropic"
	BaseURL   string
	APIKey    string
	Model     string
	PriceUSD  float64
	Client    *http.Client
}

func (m HTTPModel) Name() string { return m.ModelName }

func (m HTTPModel) Explain(ctx context.Context, it curriculum.Item, _ *rand.Rand) (verify.Explanation, Usage, Faults, error) {
	start := time.Now()
	var body any
	var url string
	h := http.Header{"Content-Type": {"application/json"}}
	switch m.Kind {
	case "anthropic":
		url = strings.TrimRight(m.BaseURL, "/") + "/v1/messages"
		h.Set("x-api-key", m.APIKey)
		h.Set("anthropic-version", "2023-06-01")
		body = map[string]any{"model": m.Model, "max_tokens": 800, "messages": []map[string]string{{"role": "user", "content": Prompt(it)}}}
	default:
		url = strings.TrimRight(m.BaseURL, "/") + "/chat/completions"
		h.Set("Authorization", "Bearer "+m.APIKey)
		body = map[string]any{"model": m.Model, "response_format": map[string]string{"type": "json_object"},
			"messages": []map[string]string{{"role": "user", "content": Prompt(it)}}}
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return verify.Explanation{}, Usage{}, Faults{}, err
	}
	req.Header = h
	c := m.Client
	if c == nil {
		c = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return verify.Explanation{}, Usage{}, Faults{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return verify.Explanation{}, Usage{}, Faults{}, fmt.Errorf("%s returned %d", m.ModelName, resp.StatusCode)
	}
	var text string
	if m.Kind == "anthropic" {
		var r struct {
			Content []struct{ Text string } `json:"content"`
		}
		if err := json.Unmarshal(raw, &r); err != nil || len(r.Content) == 0 {
			return verify.Explanation{}, Usage{}, Faults{}, fmt.Errorf("unexpected reply from %s", m.ModelName)
		}
		text = r.Content[0].Text
	} else {
		var r struct {
			Choices []struct {
				Message struct{ Content string } `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(raw, &r); err != nil || len(r.Choices) == 0 {
			return verify.Explanation{}, Usage{}, Faults{}, fmt.Errorf("unexpected reply from %s", m.ModelName)
		}
		text = r.Choices[0].Message.Content
	}
	ex, err := ParseExplanation(text)
	u := Usage{Model: m.ModelName, CostUSD: m.PriceUSD, LatencyMS: float64(time.Since(start).Milliseconds())}
	return ex, u, Faults{}, err
}
