package assistant

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// The one AI call: an OpenAI-compatible chat completion, streamed, through
// the platform's streaming client (a.Streaming), only ever to the fixed
// endpoint of the configuration, core.Conf().Assistant (URL, Model, Key,
// Effort); tests point it at a fake server.

// message is one chat turn.
type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// usage is the token count the provider reports on its last chunk.
type usage struct{ Prompt, Completion int }

// stream asks for the answer to messages and hands each piece of text to
// onDelta as it arrives. It never logs the key or the request body, and
// never repeats the provider's error body.
func stream(ctx context.Context, client *http.Client, url, model, key, effort string, messages []message, onDelta func(string)) (usage, error) {
	var u usage
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	in := map[string]any{"model": model, "messages": messages, "stream": true, "max_tokens": maxTokens,
		"stream_options": map[string]bool{"include_usage": true}, "temperature": 0}
	if effort != "" { // sent only when set: some providers refuse a field they do not know
		in["reasoning_effort"] = effort
	}
	body, err := json.Marshal(in)
	if err != nil {
		return u, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(url, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return u, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return u, ctx.Err()
		}
		return u, fmt.Errorf("assistant: request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return u, fmt.Errorf("assistant: provider status %d", res.StatusCode)
	}
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	finished := false
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue
		}
		if data = strings.TrimSpace(data); data == "[DONE]" {
			return u, nil
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
			Usage *struct {
				Prompt     int `json:"prompt_tokens"`
				Completion int `json:"completion_tokens"`
			} `json:"usage"`
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			continue // one bad chunk does not end the answer
		}
		if len(chunk.Error) > 0 && string(chunk.Error) != "null" {
			return u, errors.New("assistant: provider error in the stream")
		}
		for _, c := range chunk.Choices {
			if c.Delta.Content != "" {
				onDelta(c.Delta.Content)
			}
			finished = finished || c.FinishReason != nil
		}
		if chunk.Usage != nil {
			u = usage{chunk.Usage.Prompt, chunk.Usage.Completion}
		}
	}
	if err := sc.Err(); err != nil {
		if ctx.Err() != nil {
			return u, ctx.Err()
		}
		return u, fmt.Errorf("assistant: reading the answer: %w", err)
	}
	if !finished { // cut short: never take a partial answer as whole
		return u, errors.New("assistant: the answer ended without [DONE] or a finish_reason")
	}
	return u, nil
}
