package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ViaCEP struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
	Api         string
}

type ApiCEP struct {
	Code     string `json:"code"`
	State    string `json:"state"`
	City     string `json:"city"`
	District string `json:"district"`
	Address  string `json:"address"`
	Status   int    `json:"status"`
	Ok       bool   `json:"ok"`
	Api      string
}

func main() {
	cep := "01153000"

	viacepChan := make(chan ViaCEP)
	apicepChan := make(chan ApiCEP)

	go getViaCEP(cep, viacepChan)
	go getApiCEP(cep, apicepChan)

	select {
	case res := <-viacepChan:
		fmt.Printf("Resposta da API: ViaCEP\n%+v\n", res)
	case res := <-apicepChan:
		fmt.Printf("Resposta da API: BrasilAPI\n%+v\n", res)
	case <-time.After(time.Second):
		fmt.Println("TimeOut")
	}
}

func getViaCEP(cep string, out chan ViaCEP) {
	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", cep)
	var result ViaCEP
	if err := fetchAPI(url, &result); err == nil {
		result.Api = "ViaCEP"
		out <- result
	}
}

func getApiCEP(cep string, out chan ApiCEP) {
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
	var result ApiCEP
	if err := fetchAPI(url, &result); err == nil {
		result.Api = "BrasilAPI"
		out <- result
	}
}

func fetchAPI(url string, target interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(target)
}
