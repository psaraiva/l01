package viacep

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var (
	ErrCepNotFound = fmt.Errorf("CEP não encontrado")
	ErrInternal    = fmt.Errorf("ocorreu um erro interno ao buscar o CEP")
)

type ViaCepClient interface {
	FindAddressByCep(cep string) (*ViaCepResponse, error)
}

type Logger interface {
	Printf(format string, v ...interface{})
}

type Client struct {
	httpClient *http.Client
	baseURL    string
	logger     Logger
}

type ViaCepResponse struct {
	Cep    string `json:"cep"`
	Street string `json:"logradouro"`
	City   string `json:"localidade"`
	State  string `json:"uf"`
}

func NewClient(logger Logger) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		baseURL: "https://viacep.com.br",
		logger:  logger,
	}
}

func (c *Client) FindAddressByCep(cep string) (*ViaCepResponse, error) {
	url := fmt.Sprintf("%s/ws/%s/json/", c.baseURL, cep)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		c.logger.Printf("erro ao fazer a requisição para o ViaCEP: %v", err)
		return nil, ErrInternal
	}
	defer resp.Body.Close()

	var data ViaCepResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		c.logger.Printf("erro ao decodificar a resposta do ViaCEP: %v", err)
		return nil, ErrInternal
	}

	if data.Cep == "" {
		return nil, ErrCepNotFound
	}

	return &data, nil
}
