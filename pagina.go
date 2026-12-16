package main

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

// PaginaHTML: agência bancária — painel LED chamando senhas, dispensador
// de papel, guichês de vidro, cadeiras de espera e a gaveta do arquivo
// morto. Senha A = prioridade alta, N = normal, B = baixa.
func PaginaHTML() string {
	rel := RelatorioDemo()
	cfgJSON, _ := json.MarshalIndent(ConfigDemo(), "", "  ")

	// Última senha chamada em cada guichê, para o letreiro de vidro.
	ultima := map[int]Evento{}
	for _, e := range rel.Eventos {
		if e.Tipo == "inicio" {
			ultima[e.Worker] = e
		}
	}
	var guiches strings.Builder
	for g := 1; g <= rel.Workers; g++ {
		e := ultima[g]
		fmt.Fprintf(&guiches, `<div class="guiche"><div class="vidro"><span class="num">GUICHÊ %d</span>`+
			`<span class="led">%s</span><small>%s</small></div><div class="balcao"></div></div>`,
			g, html.EscapeString(e.Senha), html.EscapeString(e.Job))
	}
	var cadeiras, arquivo strings.Builder
	for _, r := range rel.Resultados {
		if r.Status == "dead_letter" {
			fmt.Fprintf(&arquivo, `<div class="ficha-morta"><b>%s</b> %s<small>%d tentativas — ninguém atendeu</small></div>`,
				r.Senha, html.EscapeString(r.Nome), r.Tentativas)
			continue
		}
		fmt.Fprintf(&cadeiras, `<div class="cadeira"><div class="senha p-%s"><b>%s</b><span>%s</span>`+
			`<small>%s · %d tentativa(s) · fim %ds</small></div><div class="assento"></div></div>`,
			r.Prioridade, r.Senha, html.EscapeString(r.Nome), r.Prioridade, r.Tentativas, r.Fim)
	}
	if arquivo.Len() == 0 {
		arquivo.WriteString(`<div class="ficha-morta vazia">gaveta vazia — toda senha foi atendida</div>`)
	}
	var chamadas strings.Builder
	for _, e := range rel.Eventos {
		fmt.Fprintf(&chamadas, `<li><span class="hora">t=%ds</span> <b>%s</b> %s</li>`,
			e.Tempo, e.Senha, html.EscapeString(e.Detalhe))
	}
	primeira := rel.OrdemChamada[0]

	return fmt.Sprintf(`<!DOCTYPE html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 784 — Fila de Jobs</title><style>
*{box-sizing:border-box}body{margin:0;font-family:Verdana,Geneva,sans-serif;color:#123c33;
background:repeating-conic-gradient(#dfe8dd 0%% 25%%,#cfddd0 0%% 50%%) 0 0/56px 56px}
.agencia{max-width:1020px;margin:0 auto;padding:18px 14px 42px}
.painel{background:#10151c;border:6px solid #2b3a42;border-radius:10px;padding:16px 22px;
display:flex;justify-content:space-between;align-items:center;box-shadow:0 8px 22px #0007}
.painel .rotulo{color:#8fb8a8;letter-spacing:3px;font-size:13px}
.painel .chamada{font-family:'Courier New',monospace;font-size:52px;font-weight:bold;color:#ff3b30;
text-shadow:0 0 12px #ff3b3088;letter-spacing:4px}
.painel .destino{font-family:'Courier New',monospace;font-size:24px;color:#ffd60a}
.faixa{background:#0e5c46;color:#eaf5ee;padding:10px 18px;margin-top:14px;border-radius:4px;
display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px}
.faixa h1{margin:0;font-size:24px;letter-spacing:1px}.faixa p{margin:2px 0;font-size:13px;color:#bfe3d2}
.guiches{display:flex;gap:18px;margin:20px 0 6px;flex-wrap:wrap}
.guiche{flex:1;min-width:220px}
.vidro{background:linear-gradient(160deg,#cfe8e2cc,#9fc8bd99);border:4px solid #5b7a6e;border-bottom:0;
border-radius:8px 8px 0 0;padding:14px;text-align:center;min-height:118px}
.vidro .num{display:block;letter-spacing:3px;font-size:13px;color:#33524a}
.vidro .led{display:block;font-family:'Courier New',monospace;font-size:44px;font-weight:bold;color:#0e5c46}
.vidro small{color:#33524a;font-family:monospace}
.balcao{height:26px;background:repeating-linear-gradient(90deg,#8a6b45 0 46px,#7a5c39 46px 48px);
border-radius:0 0 6px 6px;box-shadow:0 5px 10px #0005}
h2{letter-spacing:2px;font-size:15px;text-transform:uppercase;color:#0e5c46;margin:26px 0 10px}
.cadeiras{display:flex;gap:14px;flex-wrap:wrap}
.cadeira{width:150px}
.senha{background:#fffdf4;border:1px dashed #9db8a9;border-top:6px solid #177e63;padding:10px;
text-align:center;box-shadow:0 3px 8px #0003;transform:rotate(-1deg)}
.senha b{display:block;font-family:'Courier New',monospace;font-size:30px}
.senha span{font-size:12px;word-break:break-all}.senha small{display:block;color:#5b7a6e;margin-top:5px;font-size:11px}
.senha.p-alta{border-top-color:#c0392b}.senha.p-baixa{border-top-color:#8a97a5}
.assento{height:16px;margin-top:8px;background:#33524a;border-radius:8px 8px 3px 3px;
box-shadow:inset 0 -5px 0 #22382f}
.dois{display:grid;grid-template-columns:1.4fr 1fr;gap:20px}@media(max-width:760px){.dois{grid-template-columns:1fr}}
.quadro{background:#f4f8f2;border:2px solid #9db8a9;border-radius:6px;padding:8px 18px;box-shadow:0 4px 12px #0003}
.quadro ol{margin:8px 0;padding-left:22px;font-size:13px;line-height:1.75}
.hora{font-family:monospace;color:#0e5c46;font-weight:bold}
.gaveta{background:linear-gradient(#6e6257,#574c42);border-radius:6px;padding:14px;box-shadow:inset 0 0 0 3px #463c33}
.gaveta .puxador{width:90px;height:10px;background:#c9b48a;border-radius:5px;margin:0 auto 12px}
.ficha-morta{background:#e8ddc8;border-left:6px solid #c0392b;padding:9px 12px;margin:8px 0;font-size:13px}
.ficha-morta small{display:block;color:#7a4a3a}.ficha-morta.vazia{border-color:#8a97a5;color:#5b7a6e}
.dispensador{background:#eaf5ee;border:2px solid #0e5c46;border-radius:6px;padding:16px 18px;margin-top:8px}
textarea{width:100%%;min-height:190px;font-family:monospace;font-size:13px;background:#fffdf4;
border:1px solid #9db8a9;padding:10px}
button{background:#0e5c46;color:#fff;border:0;padding:12px 26px;font-size:16px;letter-spacing:1px;
cursor:pointer;border-radius:24px}button:hover{background:#093f30}
footer{text-align:center;color:#33524a;margin-top:22px;font-size:13px}
</style></head><body><div class="agencia">
<div class="painel"><div><div class="rotulo">SENHA</div><div class="chamada" id="led-senha">%s</div></div>
<div style="text-align:right"><div class="rotulo">DIRIJA-SE AO</div><div class="destino" id="led-destino">GUICHÊ 1</div></div></div>
<div class="faixa"><div><h1>ARA 784 — Fila de Jobs</h1>
<p>Jobs assíncronos com prioridade, retry com backoff exponencial e dead letter · agência local, só na sua máquina</p></div>
<p id="placar"><b>%d</b> atendidas · <b>%d</b> arquivo morto · <b>%d</b> retries · expediente <b>%ds</b></p></div>
<section class="guiches" id="guiches">%s</section>
<h2>Cadeiras de espera — senhas atendidas (A alta · N normal · B baixa)</h2>
<section class="cadeiras" id="cadeiras">%s</section>
<div class="dois"><div><h2>Registro de chamadas</h2><div class="quadro"><ol id="chamadas">%s</ol></div></div>
<div><h2>Arquivo morto (dead letter)</h2><div class="gaveta"><div class="puxador"></div><div id="arquivo">%s</div></div></div></div>
<h2>Dispensador — monte outra fila</h2>
<div class="dispensador"><p>Edite o JSON (workers = guichês; <code>falhas_antes_sucesso</code> simula o job que volta;
backoff dobra a cada falha até o teto) e retire as senhas:</p>
<textarea id="cfg">%s</textarea>
<p><button id="btn">Retirar senhas e chamar</button> <span id="erro"></span></p></div>
<footer>ARA 784 · porta 7840 · nenhuma senha sai desta agência</footer></div>
<script>
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
document.getElementById('btn').onclick=async()=>{
 let cfg;try{cfg=JSON.parse(document.getElementById('cfg').value)}
 catch(e){document.getElementById('erro').textContent='JSON inválido: '+e.message;return}
 const r=await fetch('/api/fila',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(cfg)});
 if(!r.ok){document.getElementById('erro').textContent=await r.text();return}
 document.getElementById('erro').textContent='';
 const d=await r.json();
 document.getElementById('led-senha').textContent=d.ordem_chamada[0]||'—';
 document.getElementById('placar').innerHTML='<b>'+d.concluidos+'</b> atendidas · <b>'+d.dead_letter+
  '</b> arquivo morto · <b>'+d.retries+'</b> retries · expediente <b>'+d.makespan_seg+'s</b>';
 const ult={};d.eventos.forEach(e=>{if(e.tipo==='inicio')ult[e.worker]=e});
 document.getElementById('guiches').innerHTML=Array.from({length:d.workers},(_,i)=>{const e=ult[i+1]||{senha:'—',job:''};
  return '<div class="guiche"><div class="vidro"><span class="num">GUICHÊ '+(i+1)+'</span><span class="led">'+
  esc(e.senha)+'</span><small>'+esc(e.job)+'</small></div><div class="balcao"></div></div>'}).join('');
 document.getElementById('cadeiras').innerHTML=d.resultados.filter(x=>x.status!=='dead_letter').map(x=>
  '<div class="cadeira"><div class="senha p-'+x.prioridade+'"><b>'+x.senha+'</b><span>'+esc(x.nome)+
  '</span><small>'+x.prioridade+' · '+x.tentativas+' tentativa(s) · fim '+x.fim_seg+'s</small></div><div class="assento"></div></div>').join('');
 const mortos=d.resultados.filter(x=>x.status==='dead_letter');
 document.getElementById('arquivo').innerHTML=mortos.length?mortos.map(x=>
  '<div class="ficha-morta"><b>'+x.senha+'</b> '+esc(x.nome)+'<small>'+x.tentativas+' tentativas — ninguém atendeu</small></div>').join('')
  :'<div class="ficha-morta vazia">gaveta vazia — toda senha foi atendida</div>';
 document.getElementById('chamadas').innerHTML=d.eventos.map(e=>
  '<li><span class="hora">t='+e.tempo_seg+'s</span> <b>'+e.senha+'</b> '+esc(e.detalhe)+'</li>').join('');
};
</script></body></html>`, primeira, rel.Concluidos, rel.DeadLetter, rel.Retries, rel.MakespanSeg,
		guiches.String(), cadeiras.String(), chamadas.String(), arquivo.String(),
		html.EscapeString(string(cfgJSON)))
}
