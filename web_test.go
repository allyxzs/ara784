package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	if h["ok"] != true || h["agente"] != "ara784" || h["porta"] != float64(7840) {
		t.Fatalf("health inesperado: %v", h)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var r Relatorio
	_ = json.NewDecoder(resp.Body).Decode(&r)
	if r.Concluidos != 5 || r.DeadLetter != 1 || r.MakespanSeg != 37 {
		t.Fatalf("demo via API: %+v", r)
	}
	resp, _ = http.Get(srv.URL + "/")
	if resp.StatusCode != 200 {
		t.Fatalf("página: %d", resp.StatusCode)
	}
	corpo, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(corpo), "GUICHÊ") || !strings.Contains(string(corpo), "A102") {
		t.Fatal("página sem guichês/senhas da demo")
	}
}

func TestFilaViaAPI(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/fila", "application/json",
		strings.NewReader(`{"workers":1,"jobs":[{"id":"J-1","prioridade":"baixa","duracao_seg":5},{"id":"J-2","prioridade":"alta","duracao_seg":5}]}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("fila: %v %v", resp, err)
	}
	var r Relatorio
	_ = json.NewDecoder(resp.Body).Decode(&r)
	if len(r.OrdemChamada) != 2 || r.OrdemChamada[0] != "A2" {
		t.Fatalf("esperava A2 primeiro: %v", r.OrdemChamada)
	}
	resp, _ = http.Post(srv.URL+"/api/fila", "application/json", strings.NewReader(`{"workers":0,"jobs":[]}`))
	if resp.StatusCode != 400 {
		t.Fatalf("fila inválida devia dar 400: %d", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/api/fila")
	if resp.StatusCode != 405 {
		t.Fatalf("GET em /api/fila devia dar 405: %d", resp.StatusCode)
	}
}
