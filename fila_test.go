package main

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestDemoValores(t *testing.T) {
	r := RelatorioDemo()
	if r.Total != 6 || r.Concluidos != 5 || r.DeadLetter != 1 || r.Retries != 5 {
		t.Fatalf("placar: %+v", r)
	}
	if r.MakespanSeg != 37 || r.UtilizacaoPct != 70 || r.EsperaMediaSeg != 7 {
		t.Fatalf("tempo: makespan=%d util=%d espera=%d", r.MakespanSeg, r.UtilizacaoPct, r.EsperaMediaSeg)
	}
	esperada := []string{"A102", "A104", "N101", "N105", "B103", "B106"}
	if !reflect.DeepEqual(r.OrdemChamada, esperada) {
		t.Fatalf("ordem de chamada: %v", r.OrdemChamada)
	}
}

func TestDemoIgualExemplo(t *testing.T) {
	b, err := os.ReadFile("exemplo/fila.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg, ConfigDemo()) {
		t.Fatalf("exemplo difere da demo: %+v", cfg)
	}
}

func TestPrioridadeChamaAltaPrimeiro(t *testing.T) {
	rel, err := Processar(Config{Workers: 1, Jobs: []Job{
		{ID: "J-1", Nome: "baixa", Prioridade: "baixa", DuracaoSeg: 5},
		{ID: "J-2", Nome: "alta", Prioridade: "alta", DuracaoSeg: 5},
		{ID: "J-3", Nome: "normal", Prioridade: "normal", DuracaoSeg: 5},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rel.OrdemChamada, []string{"A2", "N3", "B1"}) {
		t.Fatalf("prioridade ignorada: %v", rel.OrdemChamada)
	}
}

func TestDesempateFIFO(t *testing.T) {
	rel, _ := Processar(Config{Workers: 1, Jobs: []Job{
		{ID: "J-9", Prioridade: "normal", DuracaoSeg: 2},
		{ID: "J-8", Prioridade: "normal", DuracaoSeg: 2},
	}})
	if !reflect.DeepEqual(rel.OrdemChamada, []string{"N9", "N8"}) {
		t.Fatalf("FIFO quebrado: %v", rel.OrdemChamada)
	}
}

func TestBackoffExponencialComTeto(t *testing.T) {
	casos := []struct{ base, teto, falha, quer int }{
		{5, 40, 1, 5}, {5, 40, 2, 10}, {5, 40, 3, 20}, {5, 40, 4, 40}, {5, 40, 9, 40},
		{3, 10, 3, 10}, {0, 0, 1, 1},
	}
	for _, c := range casos {
		if got := BackoffSeg(c.base, c.teto, c.falha); got != c.quer {
			t.Errorf("BackoffSeg(%d,%d,%d)=%d, quer %d", c.base, c.teto, c.falha, got, c.quer)
		}
	}
}

func TestRetryAteSucesso(t *testing.T) {
	rel, _ := Processar(Config{Workers: 1, BackoffBaseSeg: 5, BackoffTetoSeg: 40, Jobs: []Job{
		{ID: "J-1", Prioridade: "alta", DuracaoSeg: 2, FalhasAntesSucesso: 2, MaxTentativas: 4},
	}})
	r := rel.Resultados[0]
	// 2s exec + 5 backoff + 2 exec + 10 backoff + 2 exec = 21s, sem espera de fila.
	if r.Status != "concluido" || r.Tentativas != 3 || r.Retries != 2 || r.Fim != 21 || r.BackoffSeg != 15 || r.EsperaSeg != 0 {
		t.Fatalf("retry: %+v", r)
	}
}

func TestDeadLetterAposMaxTentativas(t *testing.T) {
	rel, _ := Processar(Config{Workers: 1, BackoffBaseSeg: 5, Jobs: []Job{
		{ID: "J-1", Prioridade: "alta", DuracaoSeg: 3, FalhasAntesSucesso: 99, MaxTentativas: 3},
	}})
	r := rel.Resultados[0]
	if r.Status != "dead_letter" || r.Tentativas != 3 || rel.DeadLetter != 1 || r.Fim != 24 {
		t.Fatalf("dead letter: %+v placar=%+v", r, rel)
	}
	ultimo := rel.Eventos[len(rel.Eventos)-1]
	if ultimo.Tipo != "dead_letter" {
		t.Fatalf("último evento: %+v", ultimo)
	}
}

func TestWorkersParalelos(t *testing.T) {
	jobs := []Job{{ID: "J-1", DuracaoSeg: 10}, {ID: "J-2", DuracaoSeg: 10}, {ID: "J-3", DuracaoSeg: 10}}
	um, _ := Processar(Config{Workers: 1, Jobs: jobs})
	tres, _ := Processar(Config{Workers: 3, Jobs: jobs})
	if um.MakespanSeg != 30 || tres.MakespanSeg != 10 || tres.UtilizacaoPct != 100 {
		t.Fatalf("paralelismo: 1 worker=%ds, 3 workers=%ds util=%d", um.MakespanSeg, tres.MakespanSeg, tres.UtilizacaoPct)
	}
}

func TestGuicheOciosoEsperaBackoff(t *testing.T) {
	// Um job só, falhando: o relógio pula o backoff sem travar.
	rel, _ := Processar(Config{Workers: 2, BackoffBaseSeg: 30, BackoffTetoSeg: 30, Jobs: []Job{
		{ID: "J-1", DuracaoSeg: 1, FalhasAntesSucesso: 1, MaxTentativas: 2},
	}})
	if rel.MakespanSeg != 32 || rel.Concluidos != 1 {
		t.Fatalf("espera de backoff: %+v", rel)
	}
}

func TestValidacao(t *testing.T) {
	casos := []Config{
		{Workers: 0, Jobs: []Job{{ID: "J-1"}}},
		{Workers: 99, Jobs: []Job{{ID: "J-1"}}},
		{Workers: 1},
		{Workers: 1, Jobs: []Job{{ID: "J-1", Prioridade: "urgentissima"}}},
		{Workers: 1, Jobs: []Job{{ID: "J-1"}, {ID: "J-1"}}},
		{Workers: 1, Jobs: []Job{{ID: "J-1", DuracaoSeg: -1}}},
	}
	for i, cfg := range casos {
		if _, err := Processar(cfg); err == nil {
			t.Errorf("caso %d devia falhar: %+v", i, cfg)
		}
	}
}

func TestPadroesEIdsAutomaticos(t *testing.T) {
	rel, err := Processar(Config{Workers: 1, Jobs: []Job{{Nome: "sem-id"}}})
	if err != nil || rel.Resultados[0].ID != "J-001" || rel.Resultados[0].Senha != "N001" ||
		rel.BackoffBaseSeg != 5 || rel.BackoffTetoSeg != 60 {
		t.Fatalf("padrões: %+v err=%v", rel, err)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "A104") {
		t.Fatal("gráfico não determinístico ou sem senhas")
	}
	b, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != GraficoSVG() {
		t.Fatal("assets/grafico.svg difere do gerado")
	}
}
