package main

import (
	"fmt"
	"sort"
	"strings"
)

// Job é uma senha na fila: trabalho assíncrono aguardando um guichê (worker).
type Job struct {
	ID                 string `json:"id"`
	Nome               string `json:"nome"`
	Prioridade         string `json:"prioridade"` // alta, normal, baixa
	DuracaoSeg         int    `json:"duracao_seg"`
	FalhasAntesSucesso int    `json:"falhas_antes_sucesso"`
	MaxTentativas      int    `json:"max_tentativas"`
}

// Config descreve a agência: quantos guichês e a política de retorno (retry).
type Config struct {
	Workers        int   `json:"workers"`
	BackoffBaseSeg int   `json:"backoff_base_seg"`
	BackoffTetoSeg int   `json:"backoff_teto_seg"`
	Jobs           []Job `json:"jobs"`
}

// Evento é um registro do painel: chamada, atendimento, retorno ou arquivo morto.
type Evento struct {
	Tempo     int    `json:"tempo_seg"`
	Tipo      string `json:"tipo"` // inicio, sucesso, falha, retry, dead_letter
	Job       string `json:"job"`
	Senha     string `json:"senha"`
	Tentativa int    `json:"tentativa"`
	Worker    int    `json:"worker"` // guichê, 1..N (0 = nenhum)
	Detalhe   string `json:"detalhe"`
}

// Resultado resume a vida de uma senha, da retirada ao atendimento final.
type Resultado struct {
	ID             string `json:"id"`
	Nome           string `json:"nome"`
	Senha          string `json:"senha"`
	Prioridade     string `json:"prioridade"`
	Status         string `json:"status"` // concluido, dead_letter
	Tentativas     int    `json:"tentativas"`
	Retries        int    `json:"retries"`
	PrimeiroInicio int    `json:"primeiro_inicio_seg"`
	Fim            int    `json:"fim_seg"`
	EsperaSeg      int    `json:"espera_seg"`
	ExecucaoSeg    int    `json:"execucao_seg"`
	BackoffSeg     int    `json:"backoff_seg"`
}

// Relatorio é o placar do expediente simulado.
type Relatorio struct {
	Workers        int         `json:"workers"`
	BackoffBaseSeg int         `json:"backoff_base_seg"`
	BackoffTetoSeg int         `json:"backoff_teto_seg"`
	Total          int         `json:"total"`
	Concluidos     int         `json:"concluidos"`
	DeadLetter     int         `json:"dead_letter"`
	Retries        int         `json:"retries"`
	MakespanSeg    int         `json:"makespan_seg"`
	UtilizacaoPct  int         `json:"utilizacao_pct"`
	EsperaMediaSeg int         `json:"espera_media_seg"`
	Resultados     []Resultado `json:"resultados"`
	Eventos        []Evento    `json:"eventos"`
	OrdemChamada   []string    `json:"ordem_chamada"` // senhas na ordem da 1ª chamada
}

func pesoPrioridade(p string) (int, bool) {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "alta", "urgente":
		return 3, true
	case "normal", "":
		return 2, true
	case "baixa":
		return 1, true
	}
	return 0, false
}

// Senha traduz prioridade+id para a senha do painel: A=alta, N=normal, B=baixa.
func Senha(j Job, seq int) string {
	letra := "N"
	switch strings.ToLower(strings.TrimSpace(j.Prioridade)) {
	case "alta", "urgente":
		letra = "A"
	case "baixa":
		letra = "B"
	}
	num := ""
	for _, r := range j.ID {
		if r >= '0' && r <= '9' {
			num += string(r)
		}
	}
	if num == "" {
		num = fmt.Sprintf("%03d", seq+1)
	}
	return letra + num
}

// BackoffSeg: espera exponencial determinística após a n-ésima falha
// (base, 2·base, 4·base, …) limitada ao teto. Sem jitter: mesmo erro,
// mesma espera — reprodutível em teste e em produção.
func BackoffSeg(base, teto, falha int) int {
	if base <= 0 {
		base = 1
	}
	if teto < base {
		teto = base
	}
	espera := base
	for i := 1; i < falha; i++ {
		espera *= 2
		if espera >= teto {
			return teto
		}
	}
	if espera > teto {
		return teto
	}
	return espera
}

type estado struct {
	job         Job
	seq         int
	peso        int
	senha       string
	tentativas  int
	disponivel  int // quando pode ser chamado de novo
	primeiroIni int
	fim         int
	execucao    int
	backoff     int
	status      string
}

type atendimento struct {
	est    *estado
	worker int
	fim    int
}

// Processar simula o expediente inteiro num relógio determinístico:
// guichês livres chamam a senha de maior prioridade (desempate FIFO);
// falha agenda retorno com backoff exponencial; esgotadas as tentativas,
// a senha vai para o arquivo morto (dead-letter queue).
func Processar(cfg Config) (Relatorio, error) {
	if cfg.Workers < 1 || cfg.Workers > 16 {
		return Relatorio{}, fmt.Errorf("workers deve estar entre 1 e 16 (veio %d)", cfg.Workers)
	}
	if cfg.BackoffBaseSeg < 0 || cfg.BackoffTetoSeg < 0 {
		return Relatorio{}, fmt.Errorf("backoff não pode ser negativo")
	}
	if cfg.BackoffBaseSeg == 0 {
		cfg.BackoffBaseSeg = 5
	}
	if cfg.BackoffTetoSeg == 0 {
		cfg.BackoffTetoSeg = 60
	}
	if len(cfg.Jobs) == 0 {
		return Relatorio{}, fmt.Errorf("nenhum job na fila")
	}
	rel := Relatorio{Workers: cfg.Workers, BackoffBaseSeg: cfg.BackoffBaseSeg,
		BackoffTetoSeg: cfg.BackoffTetoSeg, Total: len(cfg.Jobs),
		Resultados: []Resultado{}, Eventos: []Evento{}, OrdemChamada: []string{}}
	seen := map[string]bool{}
	var fila []*estado
	for i, j := range cfg.Jobs {
		if strings.TrimSpace(j.ID) == "" {
			j.ID = fmt.Sprintf("J-%03d", i+1)
		}
		if seen[j.ID] {
			return Relatorio{}, fmt.Errorf("id duplicado: %s", j.ID)
		}
		seen[j.ID] = true
		if strings.TrimSpace(j.Nome) == "" {
			j.Nome = j.ID
		}
		peso, ok := pesoPrioridade(j.Prioridade)
		if !ok {
			return Relatorio{}, fmt.Errorf("job %s: prioridade inválida %q (use alta, normal ou baixa)", j.ID, j.Prioridade)
		}
		if j.Prioridade == "" {
			j.Prioridade = "normal"
		}
		if j.DuracaoSeg < 0 || j.FalhasAntesSucesso < 0 || j.MaxTentativas < 0 {
			return Relatorio{}, fmt.Errorf("job %s: duração/falhas/tentativas não podem ser negativos", j.ID)
		}
		if j.DuracaoSeg == 0 {
			j.DuracaoSeg = 1
		}
		if j.MaxTentativas == 0 {
			j.MaxTentativas = 3
		}
		fila = append(fila, &estado{job: j, seq: i, peso: peso, senha: Senha(j, i), primeiroIni: -1})
	}

	tempo := 0
	livres := make([]bool, cfg.Workers)
	for i := range livres {
		livres[i] = true
	}
	var rodando []*atendimento
	restantes := len(fila)

	for restantes > 0 {
		// Chama senhas enquanto houver guichê livre e senha pronta.
		for {
			worker := -1
			for i, livre := range livres {
				if livre {
					worker = i
					break
				}
			}
			if worker < 0 {
				break
			}
			var pronto []*estado
			for _, e := range fila {
				if e.status == "" && e.disponivel <= tempo && !emAtendimento(rodando, e) {
					pronto = append(pronto, e)
				}
			}
			if len(pronto) == 0 {
				break
			}
			sort.SliceStable(pronto, func(a, b int) bool {
				if pronto[a].peso != pronto[b].peso {
					return pronto[a].peso > pronto[b].peso
				}
				return pronto[a].seq < pronto[b].seq
			})
			e := pronto[0]
			livres[worker] = false
			e.tentativas++
			e.execucao += e.job.DuracaoSeg
			if e.primeiroIni < 0 {
				e.primeiroIni = tempo
				rel.OrdemChamada = append(rel.OrdemChamada, e.senha)
			}
			rel.Eventos = append(rel.Eventos, Evento{tempo, "inicio", e.job.ID, e.senha,
				e.tentativas, worker + 1,
				fmt.Sprintf("senha %s chamada no guichê %d (tentativa %d/%d)", e.senha, worker+1, e.tentativas, e.job.MaxTentativas)})
			rodando = append(rodando, &atendimento{e, worker, tempo + e.job.DuracaoSeg})
		}
		if restantes == 0 {
			break
		}
		// Avança o relógio até o próximo fato: fim de atendimento ou retorno pronto.
		proximo := -1
		for _, a := range rodando {
			if proximo < 0 || a.fim < proximo {
				proximo = a.fim
			}
		}
		if len(rodando) < cfg.Workers {
			for _, e := range fila {
				if e.status == "" && !emAtendimento(rodando, e) && e.disponivel > tempo {
					if proximo < 0 || e.disponivel < proximo {
						proximo = e.disponivel
					}
				}
			}
		}
		if proximo < 0 {
			break // inalcançável com validação acima; evita laço infinito
		}
		tempo = proximo
		// Encerra atendimentos que terminaram neste instante (ordem de guichê).
		sort.SliceStable(rodando, func(a, b int) bool { return rodando[a].worker < rodando[b].worker })
		var segue []*atendimento
		for _, a := range rodando {
			if a.fim > tempo {
				segue = append(segue, a)
				continue
			}
			livres[a.worker] = true
			e := a.est
			if e.tentativas <= e.job.FalhasAntesSucesso {
				// Falhou nesta tentativa.
				if e.tentativas >= e.job.MaxTentativas {
					e.status = "dead_letter"
					e.fim = tempo
					restantes--
					rel.Eventos = append(rel.Eventos, Evento{tempo, "dead_letter", e.job.ID, e.senha,
						e.tentativas, a.worker + 1,
						fmt.Sprintf("senha %s não atendida após %d tentativas — arquivo morto (dead letter)", e.senha, e.tentativas)})
				} else {
					espera := BackoffSeg(cfg.BackoffBaseSeg, cfg.BackoffTetoSeg, e.tentativas)
					e.backoff += espera
					e.disponivel = tempo + espera
					rel.Eventos = append(rel.Eventos, Evento{tempo, "retry", e.job.ID, e.senha,
						e.tentativas, a.worker + 1,
						fmt.Sprintf("falha na tentativa %d; senha %s volta em %ds (backoff) — nova chamada às %ds",
							e.tentativas, e.senha, espera, e.disponivel)})
				}
			} else {
				e.status = "concluido"
				e.fim = tempo
				restantes--
				rel.Eventos = append(rel.Eventos, Evento{tempo, "sucesso", e.job.ID, e.senha,
					e.tentativas, a.worker + 1,
					fmt.Sprintf("senha %s atendida no guichê %d", e.senha, a.worker+1)})
			}
		}
		rodando = segue
	}

	esperaTotal, execTotal := 0, 0
	for _, e := range fila {
		espera := e.fim - e.execucao - e.backoff
		if espera < 0 {
			espera = 0
		}
		esperaTotal += espera
		execTotal += e.execucao
		if e.fim > rel.MakespanSeg {
			rel.MakespanSeg = e.fim
		}
		retries := e.tentativas - 1
		if retries < 0 {
			retries = 0
		}
		rel.Retries += retries
		if e.status == "concluido" {
			rel.Concluidos++
		} else {
			rel.DeadLetter++
		}
		rel.Resultados = append(rel.Resultados, Resultado{
			ID: e.job.ID, Nome: e.job.Nome, Senha: e.senha, Prioridade: e.job.Prioridade,
			Status: e.status, Tentativas: e.tentativas, Retries: retries,
			PrimeiroInicio: e.primeiroIni, Fim: e.fim, EsperaSeg: espera,
			ExecucaoSeg: e.execucao, BackoffSeg: e.backoff})
	}
	sort.SliceStable(rel.Resultados, func(a, b int) bool {
		if rel.Resultados[a].Fim != rel.Resultados[b].Fim {
			return rel.Resultados[a].Fim < rel.Resultados[b].Fim
		}
		return rel.Resultados[a].ID < rel.Resultados[b].ID
	})
	if rel.Total > 0 {
		rel.EsperaMediaSeg = esperaTotal / rel.Total
	}
	if rel.MakespanSeg > 0 {
		rel.UtilizacaoPct = execTotal * 100 / (cfg.Workers * rel.MakespanSeg)
	}
	return rel, nil
}

func emAtendimento(rodando []*atendimento, e *estado) bool {
	for _, a := range rodando {
		if a.est == e {
			return true
		}
	}
	return false
}

// ResumoTexto monta o placar do expediente para o terminal.
func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Expediente: %d senha(s), %d guichê(s) (workers), backoff %ds→teto %ds\n",
		r.Total, r.Workers, r.BackoffBaseSeg, r.BackoffTetoSeg)
	fmt.Fprintf(&b, "Ordem de chamada: %s\n", strings.Join(r.OrdemChamada, " → "))
	fmt.Fprintf(&b, "Atendidas %d · arquivo morto (dead letter) %d · retries %d · expediente %ds · guichês %d%% ocupados · espera média %ds\n",
		r.Concluidos, r.DeadLetter, r.Retries, r.MakespanSeg, r.UtilizacaoPct, r.EsperaMediaSeg)
	for _, e := range r.Eventos {
		fmt.Fprintf(&b, "  t=%3ds [%-11s] %s %s — %s\n", e.Tempo, e.Tipo, e.Senha, e.Job, e.Detalhe)
	}
	b.WriteString("Resultado por senha:\n")
	for _, res := range r.Resultados {
		marca := "✓"
		if res.Status == "dead_letter" {
			marca = "✗ arquivo morto"
		}
		fmt.Fprintf(&b, "  %s %-22s %-6s %s tentativas=%d espera=%ds execução=%ds backoff=%ds fim=%ds\n",
			res.Senha, res.Nome, res.Prioridade, marca, res.Tentativas,
			res.EsperaSeg, res.ExecucaoSeg, res.BackoffSeg, res.Fim)
	}
	return b.String()
}
