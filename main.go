package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"time"
)

type BrasilAPIResponse struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"service"`
}

type ViaCEPResponse struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Unidade     string `json:"unidade"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Estado      string `json:"estado"`
	Regiao      string `json:"regiao"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
}

type Result struct {
	ApiSource string
	Data      interface{}
}

func fetchBrasilAPI(ctx context.Context, cep string, ch chan<- Result) {
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var data BrasilAPIResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return
	}

	ch <- Result{
		ApiSource: "BrasilAPI",
		Data:      data,
	}
}

func fetchViaCEP(ctx context.Context, cep string, ch chan<- Result) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var data ViaCEPResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return
	}

	ch <- Result{
		ApiSource: "ViaCEP",
		Data:      data,
	}
}

func validateCEP(cep string) bool {
	digits := regexp.MustCompile(`\D`).ReplaceAllString(cep, "")
	return len(digits) == 8
}

func formatCEP(cep string) string {
	return regexp.MustCompile(`\D`).ReplaceAllString(cep, "")
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Uso: %s <cep>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Exemplo: %s 01153000\n", os.Args[0])
		os.Exit(1)
	}

	cep := os.Args[1]

	if !validateCEP(cep) {
		fmt.Fprintf(os.Stderr, "Erro: Formato de CEP inválido. O CEP deve conter exatamente 8 dígitos.\n")
		os.Exit(1)
	}

	cep = formatCEP(cep)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	ch := make(chan Result, 2)

	go fetchBrasilAPI(ctx, cep, ch)
	go fetchViaCEP(ctx, cep, ch)

	select {
	case result := <-ch:
		fmt.Printf("API: %s\n\n", result.ApiSource)

		jsonData, err := json.MarshalIndent(result.Data, "", "  ")
		if err != nil {
			fmt.Printf("%+v\n", result.Data)
		} else {
			fmt.Println(string(jsonData))
		}

	case <-ctx.Done():
		fmt.Println("Erro: Timeout - Nenhuma API respondeu dentro de 1 segundo")
		os.Exit(1)
	}
}
