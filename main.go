package main

import (
	"encoding/json"
	"net/http"
)

func statusHandler(w http.ResponseWriter, r *http.Request) {
	// Define o cabeçalho da resposta como JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Cria o objeto de resposta
	resp := map[string]string{"status": "ok"}

	// Converte para JSON e escreve na resposta
	json.NewEncoder(w).Encode(resp)
}

func main() {
	http.HandleFunc("/status", statusHandler)

	// Sobe o servidor na porta 3001
	if err := http.ListenAndServe(":3001", nil); err != nil {
		panic(err)
	}
}

