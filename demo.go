package main

// ConfigDemo é idêntica a exemplo/fila.json (conferido em teste).
// Expediente fictício fixo: uma cobrança urgente que falha e volta,
// um webhook que esgota as tentativas e cai no arquivo morto.
func ConfigDemo() Config {
	return Config{
		Workers: 2, BackoffBaseSeg: 5, BackoffTetoSeg: 40,
		Jobs: []Job{
			{ID: "J-101", Nome: "email-boas-vindas", Prioridade: "normal", DuracaoSeg: 4, FalhasAntesSucesso: 0, MaxTentativas: 3},
			{ID: "J-102", Nome: "cobranca-cartao", Prioridade: "alta", DuracaoSeg: 6, FalhasAntesSucesso: 1, MaxTentativas: 3},
			{ID: "J-103", Nome: "gerar-relatorio", Prioridade: "baixa", DuracaoSeg: 10, FalhasAntesSucesso: 0, MaxTentativas: 3},
			{ID: "J-104", Nome: "webhook-parceiro", Prioridade: "alta", DuracaoSeg: 3, FalhasAntesSucesso: 5, MaxTentativas: 3},
			{ID: "J-105", Nome: "redimensionar-foto", Prioridade: "normal", DuracaoSeg: 5, FalhasAntesSucesso: 2, MaxTentativas: 4},
			{ID: "J-106", Nome: "limpar-cache", Prioridade: "baixa", DuracaoSeg: 2, FalhasAntesSucesso: 0, MaxTentativas: 3},
		},
	}
}

func RelatorioDemo() Relatorio {
	rel, err := Processar(ConfigDemo())
	if err != nil {
		panic(err) // demo fixa e válida
	}
	return rel
}
