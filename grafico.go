package main

import (
	"fmt"
	"sort"
	"strings"
)

// GraficoSVG desenha, por senha da demo, de que foi feito o tempo total:
// espera na cadeira, atendimento no guichê e retorno (backoff). Determinístico.
func GraficoSVG() string {
	rel := RelatorioDemo()
	res := append([]Resultado(nil), rel.Resultados...)
	sort.Slice(res, func(i, j int) bool { return res[i].Senha < res[j].Senha })
	maximo := 1
	for _, r := range res {
		if r.Fim > maximo {
			maximo = r.Fim
		}
	}
	escala := 380.0 / float64(maximo)
	var b strings.Builder
	altura := 96 + len(res)*36
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="720" height="%d" viewBox="0 0 720 %d">`+"\n", altura, altura)
	b.WriteString(`<rect width="720" height="100%" fill="#eef3ec"/>` + "\n")
	fmt.Fprintf(&b, `<text x="24" y="34" font-family="Verdana,sans-serif" font-size="19" font-weight="bold" fill="#123c33">ARA 784 — para onde foi o tempo de cada senha (demo)</text>`+"\n")
	fmt.Fprintf(&b, `<text x="24" y="56" font-family="Verdana,sans-serif" font-size="13" fill="#4c665e">%d atendidas · %d no arquivo morto · %d retries · expediente de %ds em %d guichês</text>`+"\n",
		rel.Concluidos, rel.DeadLetter, rel.Retries, rel.MakespanSeg, rel.Workers)
	legenda := []struct{ cor, rotulo string }{{"#b9c4bb", "espera"}, {"#177e63", "atendimento"}, {"#e0a100", "backoff"}, {"#c0392b", "arquivo morto"}}
	x := 24
	for _, l := range legenda {
		fmt.Fprintf(&b, `<rect x="%d" y="66" width="14" height="14" fill="%s"/><text x="%d" y="78" font-family="Verdana,sans-serif" font-size="12" fill="#123c33">%s</text>`+"\n",
			x, l.cor, x+19, l.rotulo)
		x += 19 + len(l.rotulo)*8 + 22
	}
	for i, r := range res {
		y := 96 + i*36
		fmt.Fprintf(&b, `<text x="24" y="%d" font-family="monospace" font-size="13" font-weight="bold" fill="#123c33">%s</text>`+"\n", y+16, r.Senha)
		fmt.Fprintf(&b, `<text x="76" y="%d" font-family="Verdana,sans-serif" font-size="12" fill="#4c665e">%s</text>`+"\n", y+16, r.Nome)
		px := 250.0
		segmentos := []struct {
			seg int
			cor string
		}{{r.EsperaSeg, "#b9c4bb"}, {r.ExecucaoSeg, "#177e63"}, {r.BackoffSeg, "#e0a100"}}
		for _, s := range segmentos {
			if s.seg == 0 {
				continue
			}
			largura := float64(s.seg) * escala
			fmt.Fprintf(&b, `<rect x="%.1f" y="%d" width="%.1f" height="20" fill="%s"/>`+"\n", px, y, largura, s.cor)
			px += largura
		}
		rotulo := fmt.Sprintf("%ds · %d tentativa(s)", r.Fim, r.Tentativas)
		if r.Status == "dead_letter" {
			fmt.Fprintf(&b, `<rect x="%.1f" y="%d" width="10" height="20" fill="#c0392b"/>`+"\n", px, y)
			px += 10
			rotulo += " · arquivo morto"
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="12" fill="#123c33">%s</text>`+"\n", px+8, y+16, rotulo)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
