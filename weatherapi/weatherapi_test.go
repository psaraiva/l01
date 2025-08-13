package weatherapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockLogger struct{}

func (m *mockLogger) Printf(format string, v ...interface{}) {}

func TestFindTemperatureByCity_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/current.json" {
			t.Errorf("Path esperado '/current.json', mas obteve '%s'", r.URL.Path)
		}

		if r.URL.Query().Get("q") != "São Paulo" {
			t.Errorf("Parâmetro 'q' esperado 'São Paulo', mas obteve '%s'", r.URL.Query().Get("q"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"current":{"temp_c": 25.5, "temp_f": 77.9}}`))
	}))
	defer server.Close()

	client := NewClient("fake-api-key", &mockLogger{})
	client.baseURL = server.URL
	weather, err := client.FindTemperatureByCity("São Paulo")

	if err != nil {
		t.Fatalf("esperado nenhum erro, mas obteve: %v", err)
	}

	if weather.Current.TempC != 25.5 {
		t.Errorf("esperado TempC 25.5, mas obteve '%f'", weather.Current.TempC)
	}

	if weather.Current.TempF != 77.9 {
		t.Errorf("esperado TempF 77.9, mas obteve '%f'", weather.Current.TempF)
	}
}

func TestFindTemperatureByCity_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	client := NewClient("fake-api-key", &mockLogger{})
	client.baseURL = server.URL

	_, err := client.FindTemperatureByCity("CidadeInexistente")
	if err != ErrCityNotFound {
		t.Errorf("esperado o erro '%v', mas obteve '%v'", ErrCityNotFound, err)
	}
}
