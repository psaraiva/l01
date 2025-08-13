package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"regexp"

	"l01/viacep"
	"l01/weatherapi"

	"github.com/joho/godotenv"
)

const regextCepPattern = `^[0-9]{5}-[0-9]{3}$`

type application struct {
	viaCepClient     viacep.ViaCepClient
	weatherApiClient weatherapi.WeatherApiClient
	logger           *log.Logger
}

type response struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

var cepRegex = regexp.MustCompile(regextCepPattern)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Aviso: Não foi possível encontrar o arquivo .env")
	}

	weatherAPIKey := os.Getenv("WEATHER_API_KEY")
	if weatherAPIKey == "" {
		log.Fatal("A variável de ambiente WEATHER_API_KEY é obrigatória")
	}

	logger := log.New(os.Stderr, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)

	app := &application{
		viaCepClient:     viacep.NewClient(logger),
		weatherApiClient: weatherapi.NewClient(weatherAPIKey, logger),
		logger:           logger,
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	handler := http.HandlerFunc(app.handler)
	http.Handle("/", app.logRequest(handler))

	app.logger.Printf("Server listening on port %s", port)
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}

func (app *application) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.Header.Get("X-Forwarded-For")
		if ip == "" {
			ip = r.RemoteAddr
		}
		app.logger.Printf("Request: IP=%s Method=%s URL=%s User-Agent=\"%s\"", ip, r.Method, r.URL.RequestURI(), r.UserAgent())
		next.ServeHTTP(w, r)
	})
}

func (app *application) handler(w http.ResponseWriter, r *http.Request) {
	cep := r.URL.Query().Get("cep")
	if cep == "" {
		http.Error(w, "parâmetro 'cep' é obrigatório", http.StatusBadRequest)
		return
	}

	if !cepRegex.MatchString(cep) {
		http.Error(w, "cep inválido", http.StatusUnprocessableEntity)
		return
	}

	// 1.
	address, err := app.viaCepClient.FindAddressByCep(cep)
	if err != nil {
		if err == viacep.ErrCepNotFound {
			http.Error(w, viacep.ErrCepNotFound.Error(), http.StatusNotFound)
		} else {
			http.Error(w, "ocorreu um erro ao processar sua requisição", http.StatusInternalServerError)
		}
		return
	}

	// 2.
	weather, err := app.weatherApiClient.FindTemperatureByCity(address.City)
	if err != nil {
		http.Error(w, "ocorreu um erro ao processar sua requisição", http.StatusInternalServerError)
		return
	}

	// 3.
	response := response{
		City:  address.City,
		TempC: weather.Current.TempC,
		TempF: weather.Current.TempF,
		TempK: weather.Current.TempC + 273, // Kelvin
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
