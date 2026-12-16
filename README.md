# ARA 784 — Fila de Jobs

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo ARA 784">

**Jobs assíncronos com prioridade, retry e dead letter — uma agência bancária de senhas e guichês, sem nada sair da máquina.**

O ARA 784 simula (deterministicamente, num relógio de segundos) uma fila de jobs: cada job retira uma **senha** — `A` para prioridade alta, `N` normal, `B` baixa — e aguarda nas cadeiras até um **guichê** (worker) chamar. Guichê livre chama sempre a senha de maior prioridade pronta (desempate FIFO, sem preempção de quem já está sendo atendido). Se o job falha, ele volta para a fila após um **backoff exponencial** (`base, 2·base, 4·base…` até o teto, sem jitter — mesmo erro, mesma espera). Esgotadas as tentativas, a senha vai para o **arquivo morto** (dead-letter queue) em vez de travar a agência. Serve para dimensionar workers, testar política de retry e prever makespan/espera antes de ligar a fila de verdade.

![print da agência com senhas e guichês](assets/print.png)

## Como a agência funciona

| Conceito da fila | Na agência |
|---|---|
| job | senha de papel (`A102`, `N101`, `B103`…) |
| prioridade alta/normal/baixa | letra da senha — `A` é chamada antes de `N`, que é chamada antes de `B` |
| worker | guichê de vidro (1 a 16) |
| retry com backoff exponencial | senha que volta em `base·2^(falhas−1)` segundos, limitado ao teto |
| dead-letter queue | gaveta do arquivo morto, após `max_tentativas` |
| makespan / utilização / espera média | duração do expediente, % de guichê ocupado, tempo médio na cadeira |

A simulação é um relógio de eventos determinístico: a mesma fila sempre produz o mesmo registro de chamadas, segundo a segundo.

## Exemplo real (demo)

`./bin/ara784 demo` processa `exemplo/fila.json` (6 jobs, 2 guichês, backoff 5s→teto 40s). A cobrança urgente falha e volta; o webhook esgota as 3 tentativas e cai no arquivo morto:

```text
Expediente: 6 senha(s), 2 guichê(s) (workers), backoff 5s→teto 40s
Ordem de chamada: A102 → A104 → N101 → N105 → B103 → B106
Atendidas 5 · arquivo morto (dead letter) 1 · retries 5 · expediente 37s · guichês 70% ocupados · espera média 7s
  t=  0s [inicio     ] A102 J-102 — senha A102 chamada no guichê 1 (tentativa 1/3)
  t=  0s [inicio     ] A104 J-104 — senha A104 chamada no guichê 2 (tentativa 1/3)
  t=  3s [retry      ] A104 J-104 — falha na tentativa 1; senha A104 volta em 5s (backoff) — nova chamada às 8s
  t=  6s [retry      ] A102 J-102 — falha na tentativa 1; senha A102 volta em 5s (backoff) — nova chamada às 11s
  t= 33s [dead_letter] A104 J-104 — senha A104 não atendida após 3 tentativas — arquivo morto (dead letter)
  t= 37s [sucesso    ] N105 J-105 — senha N105 atendida no guichê 2
Resultado por senha:
  N101 email-boas-vindas      normal ✓ tentativas=1 espera=3s execução=4s backoff=0s fim=7s
  A102 cobranca-cartao        alta   ✓ tentativas=2 espera=0s execução=12s backoff=5s fim=17s
  B103 gerar-relatorio        baixa  ✓ tentativas=1 espera=7s execução=10s backoff=0s fim=17s
  B106 limpar-cache           baixa  ✓ tentativas=1 espera=20s execução=2s backoff=0s fim=22s
  A104 webhook-parceiro       alta   ✗ arquivo morto tentativas=3 espera=9s execução=9s backoff=15s fim=33s
  N105 redimensionar-foto     normal ✓ tentativas=3 espera=7s execução=15s backoff=15s fim=37s
```

Repare: a `A104` volta do backoff aos 8s, mas os dois guichês estão ocupados com senhas já chamadas — prioridade vale na hora da chamada, não interrompe atendimento. É exatamente o comportamento de uma fila real sem preempção.

![gráfico de tempo por senha](assets/grafico.svg)

## Formato da fila

```json
{"workers": 2, "backoff_base_seg": 5, "backoff_teto_seg": 40,
 "jobs": [{"id": "J-102", "nome": "cobranca-cartao", "prioridade": "alta",
           "duracao_seg": 6, "falhas_antes_sucesso": 1, "max_tentativas": 3}]}
```

`falhas_antes_sucesso` modela quantas tentativas falham antes de o job passar (use um número ≥ `max_tentativas` para forçar dead letter). Padrões: prioridade `normal`, duração 1s, 3 tentativas, backoff 5s→60s.

## Como rodar (CLI)

Requer Go 1.22+ (só biblioteca padrão). O lançador compila na primeira chamada.

```bash
./bin/ara784 demo                          # expediente determinístico de exemplo
./bin/ara784 fila exemplo/fila.json        # processa uma fila (exit 2 se houver dead letter)
./bin/ara784 fila --json exemplo/fila.json # relatório completo em JSON
cat fila.json | ./bin/ara784 fila          # fila pelo stdin
./bin/ara784 grafico assets/grafico.svg    # regenera o gráfico (determinístico)
./bin/ara784 serve                         # interface web local
./bin/ara784 --version
```

## Interface web

`./bin/ara784 serve` abre a **agência bancária** em <http://127.0.0.1:7840>: painel LED chamando a senha, guichês de vidro com a última senha de cada worker, cadeiras de espera com as senhas atendidas, gaveta do arquivo morto e o dispensador para montar outra fila em JSON e chamar na hora.

API JSON (só localhost):

- `GET /api/health` → `{"ok":true,"agente":"ara784","versao":"1.0.0","porta":7840}`
- `GET /api/demo` → relatório da demo
- `POST /api/fila` com a configuração da fila → relatório completo (eventos, resultados, placar)

## Testes

```bash
make test    # go vet + go test ./... (prioridade, FIFO, backoff, dead letter, servidor)
make check   # testes + gráfico byte a byte + demo
```

## Privacidade

Tudo roda localmente: sem rede externa, sem CDN, sem telemetria, sem dependências além da stdlib do Go. O servidor escuta só em `127.0.0.1:7840`. É um simulador determinístico para projetar a fila — ele não executa os jobs de verdade nem guarda estado entre chamadas.

## Licença

MIT © 2026 allyxzs. Família ARA 7xx — Engenharia & Qualidade.
