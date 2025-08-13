package viacep

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockLogger struct{}

func (m *mockLogger) Printf(format string, v ...interface{}) {}

func TestFindAddressByCep_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/01001-000/json/" {
			t.Errorf("Path esperado '/ws/01001-000/json/', mas obteve '%s'", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"cep": "01001-000", "localidade": "São Paulo"}`))
	}))
	defer server.Close()

	client := NewClient(&mockLogger{})
	client.baseURL = server.URL

	address, err := client.FindAddressByCep("01001-000")

	if err != nil {
		t.Fatalf("esperado nenhum erro, mas obteve: %v", err)
	}

	if address == nil {
		t.Fatal("esperado um endereço, mas obteve nil")
	}

	if address.City != "São Paulo" {
		t.Errorf("esperado a cidade 'São Paulo', mas obteve '%s'", address.City)
	}
}

func TestFindAddressByCep_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"erro": true}`))
	}))
	defer server.Close()

	client := NewClient(&mockLogger{})
	client.baseURL = server.URL

	_, err := client.FindAddressByCep("99999-999")

	if err != ErrCepNotFound {
		t.Errorf("esperado o erro '%v', mas obteve '%v'", ErrCepNotFound, err)
	}
}
