package weatherapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

var (
	ErrCityNotFound = fmt.Errorf("cidade não encontrada")
	ErrInternal     = fmt.Errorf("ocorreu um erro interno ao buscar o clima")
)

type WeatherApiClient interface {
	FindTemperatureByCity(city string) (*WeatherApiResponse, error)
}

type Logger interface {
	Printf(format string, v ...interface{})
}

type Client struct {
	apiKey     string
	httpClient *http.Client
	logger     Logger
	baseURL    string
}

type WeatherApiResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
		TempF float64 `json:"temp_f"`
	} `json:"current"`
}

func NewClient(apiKey string, logger Logger) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		baseURL: "https://api.weatherapi.com/v1",
		logger:  logger,
	}
}

func (c *Client) FindTemperatureByCity(city string) (*WeatherApiResponse, error) {
	fullURL := fmt.Sprintf("%s/current.json?key=%s&q=%s", c.baseURL, c.apiKey, url.QueryEscape(city))
	resp, err := c.httpClient.Get(fullURL)

	if err != nil {
		c.logger.Printf("erro ao fazer a requisição para a WeatherAPI: %v", err)
		return nil, ErrInternal
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest {
		return nil, ErrCityNotFound
	}

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		c.logger.Printf("WeatherAPI retornou status %d: %s", resp.StatusCode, string(bodyBytes))
		return nil, ErrInternal
	}

	var data WeatherApiResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		c.logger.Printf("erro ao decodificar a resposta da WeatherAPI: %v", err)
		return nil, ErrInternal
	}

	return &data, nil
}
