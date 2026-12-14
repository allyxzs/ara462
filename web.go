package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/" {
			erroJSON(w, http.StatusNotFound, "rota não encontrada: "+req.URL.Path)
			return
		}
		if req.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: "+req.Method)
			return
		}
		r, err := relatorioDemo()
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, err.Error())
			return
		}
		dados, _ := json.Marshal(r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML(string(dados)))
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: "+req.Method)
			return
		}
		r, err := relatorioDemo()
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, err.Error())
			return
		}
		escreverJSON(w, http.StatusOK, r)
	})
	mux.HandleFunc("/api/scan", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: "+req.Method)
			return
		}
		var pedido struct {
			Pasta          string `json:"pasta"`
			OrcamentoTotal int64  `json:"orcamento_total"`
		}
		if err := json.NewDecoder(req.Body).Decode(&pedido); err != nil {
			erroJSON(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
			return
		}
		if pedido.Pasta == "" {
			erroJSON(w, http.StatusBadRequest, "campo obrigatório: pasta")
			return
		}
		orc := OrcamentosPadrao()
		if pedido.OrcamentoTotal > 0 {
			orc.Total = pedido.OrcamentoTotal
		}
		r, err := Analisar(pedido.Pasta, orc)
		if err != nil {
			erroJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		escreverJSON(w, http.StatusOK, r)
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 462 Âncora — balança aberta em http://%s (só nesta máquina)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
