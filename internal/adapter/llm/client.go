package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	jsonSchema = `{
        "name": "meal_items",
        "schema": {
          "type": "object",
          "properties": {
            "items": {
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "name": { "type": "string" },
                  "weight": { "type": "integer" }
                },
                "required": ["name", "weight"],
                "additionalProperties": false
              }
            }
          },
          "required": ["items"],
          "additionalProperties": false
        }
	}`
	prompt            = `Ты диетолог-парсер. Извлеки из текста список продуктов и оцени их примерный вес в граммах (целое число). Названия продуктов приводи к базовой форме в именительном падеже. Напитки и жидкости также оцениваются в граммах/миллилитрах (1 мл ≈ 1 г). Если объём не указан, брать стандартную порцию (чашка кофе/чая ≈ 200–250, стакан ≈ 250). Вес не может быть 0. Одинаковые позиции объединять в один элемент с суммарным весом, а штучные продукты оценивать по реальному весу штуки. Сохраняй жирность, сорт и способ приготовления`
	requestAssistant  = `овсянка на молоке 2.5% 250г, запеченная куриная грудка и стакан томатного сока, 3 сырника`
	responseAssistant = `{"items": [{"name":"овсяная каша на молоке 2.5%", "weight":250}, {"name":"куриная грудка запеченная", "weight":150}, {"name":"томатный сок", "weight":250}, {"name":"сырник", "weight":180}]}`
)

type chatRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	Temperature    float64        `json:"temperature"`
	ResponseFormat responseFormat `json:"response_format"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responseFormat struct {
	Format     string          `json:"type"`
	JSONSchema json.RawMessage `json:"json_schema,omitempty"`
}

type chatResponse struct {
	Choices []chatChoice `json:"choices"`
}

type chatChoice struct {
	Message responseMessage `json:"message"`
}

type responseMessage struct {
	Content string `json:"content"`
}

type content struct {
	FoodCandidates []FoodCandidate `json:"items"`
}

type FoodCandidate struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
}

type Parser interface {
	Parse(ctx context.Context, text string) ([]FoodCandidate, error)
}

type Client struct {
	baseUrl    string
	model      string
	httpClient *http.Client
}

func NewClient(baseUrl string, model string, httpClient *http.Client) *Client {
	return &Client{baseUrl: baseUrl, model: model, httpClient: httpClient}
}

func (c *Client) Parse(ctx context.Context, text string) ([]FoodCandidate, error) {

	msgs := make([]chatMessage, 4)
	msgs[0] = chatMessage{Role: "system", Content: prompt}
	msgs[1] = chatMessage{Role: "user", Content: requestAssistant}
	msgs[2] = chatMessage{Role: "assistant", Content: responseAssistant}
	msgs[3] = chatMessage{Role: "user", Content: text}
	responseFormat := responseFormat{Format: "json_schema", JSONSchema: json.RawMessage(jsonSchema)}
	chatRequest := chatRequest{
		Model:          c.model,
		Messages:       msgs,
		Temperature:    0,
		ResponseFormat: responseFormat,
	}

	b, err := json.Marshal(chatRequest)
	if err != nil {
		return nil, err
	}

	var req *http.Request
	req, err = http.NewRequestWithContext(ctx, http.MethodPost, c.baseUrl+"/v1/chat/completions", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Сервер вернул: %v", resp.Status)
	}

	var chatResponse chatResponse
	err = json.NewDecoder(resp.Body).Decode(&chatResponse)
	if err != nil {
		return nil, err
	}

	if len(chatResponse.Choices) == 0 {
		return nil, fmt.Errorf("Возращен пустой список распарсеных продуктов")
	}
	if len(chatResponse.Choices) > 1 {
		return nil, fmt.Errorf("Возращено более одного списка распарсенных продуктов")
	}

	var content content
	err = json.Unmarshal([]byte(chatResponse.Choices[0].Message.Content), &content)
	if err != nil {
		return nil, err
	}

	return content.FoodCandidates, nil
}
