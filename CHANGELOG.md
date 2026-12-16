# Changelog

## 1.0.0 — 2026-12-16

- Fila de jobs assíncronos local: prioridade (alta/normal/baixa, desempate FIFO),
  workers simulados, retry com backoff exponencial determinístico com teto e
  dead-letter queue ao esgotar as tentativas.
- Interface agência bancária com senhas e guichês em 127.0.0.1:7840, CLI e API JSON.
