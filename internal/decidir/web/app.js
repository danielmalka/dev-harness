'use strict';
/* The questions come from the agent and may quote third-party text: every string reaches the DOM through
   textContent only (R21), and no id or attribute is built from it. */

const $ = (id) => document.getElementById(id);
const OAR = [['ok', 'OK'], ['ajustar', 'Ajustar'], ['rejeitar', 'Rejeitar']];
let estados = []; /* one per question: {item, fs, controles: [{el, id}], area, erro, base} */
let ocupado = false;
let fim = false;

function el(tag, texto, classe) {
  const e = document.createElement(tag);
  if (texto !== undefined) e.textContent = texto;
  if (classe) e.className = classe;
  return e;
}

function estado(texto) { $('estado').textContent = texto; }

function opcao(fs, n, m, tipo, rotulo, descricao) {
  const linha = el('div', undefined, 'opcao');
  const input = document.createElement('input');
  input.type = tipo;
  input.name = 'q' + n;
  input.id = 'q' + n + 'o' + m;
  const label = el('label', rotulo);
  label.htmlFor = input.id;
  if (descricao) label.append(el('span', descricao, 'desc'));
  linha.append(input, label);
  fs.append(linha);
  return input;
}

function campoTexto(fs, n, rotulo) {
  const area = document.createElement('textarea');
  area.id = 'q' + n + 't';
  const label = el('label', rotulo, 'campo');
  label.htmlFor = area.id;
  fs.append(label, area);
  return area;
}

function montar(item, n) {
  const fs = el('fieldset');
  const legend = el('legend', item.titulo);
  legend.append(el('span', item.obrigatoria ? '(obrigatória)' : '(opcional)', 'marca'));
  fs.append(legend);
  const base = [];
  if (item.contexto) {
    const p = el('p', item.contexto, 'contexto');
    p.id = 'q' + n + 'c';
    base.push(p.id);
    fs.append(p);
  }
  if (item.recomendacao) {
    const p = el('p', 'Recomendação do agente: ' + item.recomendacao, 'recomendacao');
    p.id = 'q' + n + 'r';
    base.push(p.id);
    fs.append(p);
  }
  if (base.length) fs.setAttribute('aria-describedby', base.join(' '));
  const e = { item, fs, controles: [], area: null, erro: null, base };
  if (item.tipo === 'escolha' || item.tipo === 'multipla') {
    const tipo = item.tipo === 'escolha' ? 'radio' : 'checkbox';
    item.opcoes.forEach((o, m) => e.controles.push({ el: opcao(fs, n, m, tipo, o.rotulo, o.descricao), id: o.id }));
  } else if (item.tipo === 'ok_ajustar_rejeitar') {
    OAR.forEach(([id, rotulo], m) => e.controles.push({ el: opcao(fs, n, m, 'radio', rotulo), id }));
    e.area = campoTexto(fs, n, 'Texto (obrigatório com Ajustar, opcional com Rejeitar)');
  } else {
    e.area = campoTexto(fs, n, 'Resposta');
  }
  return e;
}

/* Returns the answer of one question, null when it was left blank, or {local} with a message the page can name itself. */
function ler(e) {
  const marcados = e.controles.filter((c) => c.el.checked).map((c) => c.id);
  const texto = e.area ? e.area.value : '';
  const tem = texto.trim() !== '';
  const id = e.item.id;
  switch (e.item.tipo) {
    case 'escolha': return marcados.length ? { id, decisao: 'escolhida', opcao_id: marcados[0] } : null;
    case 'multipla': return marcados.length ? { id, decisao: 'escolhida', opcao_ids: marcados } : null;
    case 'texto': return tem ? { id, decisao: 'texto', texto } : null;
  }
  if (!marcados.length) return tem ? { local: 'Escolha OK, Ajustar ou Rejeitar, ou apague o texto.' } : null;
  if (marcados[0] === 'ok' && tem) return { local: 'O texto só vale com Ajustar ou Rejeitar; apague-o ou troque a decisão.' };
  const r = { id, decisao: marcados[0] };
  if (tem) r.texto = texto;
  return r;
}

function limpar() {
  $('violacoes').replaceChildren();
  estados.forEach((e) => {
    e.fs.classList.remove('invalido');
    if (e.erro) e.erro.remove();
    e.erro = null;
    e.fs.removeAttribute('aria-invalid');
    if (e.base.length) e.fs.setAttribute('aria-describedby', e.base.join(' '));
    else e.fs.removeAttribute('aria-describedby');
  });
}

/* itens: the questions in the order of the answers the server validated (see enviar), to name the item of a violation. */
function mostrar(violacoes, itens) {
  limpar();
  estados.forEach((e) => { e.foco = null; });
  const lista = el('ul');
  const comErro = [];
  violacoes.forEach((v) => {
    const m = /^itens\[(\d+)\]/.exec(v.caminho);
    const pelaFalta = /item obrigatório "([^"]*)"/.exec(v.mensagem);
    const e = v.item || (m && itens[Number(m[1])]) || (pelaFalta && estados.find((s) => s.item.id === pelaFalta[1]));
    if (!e) {
      lista.append(el('li', v.caminho + ': ' + v.mensagem));
      return;
    }
    lista.append(el('li', e.item.titulo + ': ' + v.mensagem));
    if (!e.erro) {
      e.erro = el('p', undefined, 'erro-item');
      e.erro.id = 'q' + estados.indexOf(e) + 'e';
      e.fs.append(e.erro);
      e.fs.classList.add('invalido');
      e.fs.setAttribute('aria-invalid', 'true');
      e.fs.setAttribute('aria-describedby', e.base.concat(e.erro.id).join(' '));
      comErro.push(e);
    }
    if (e.area && /\.texto$/.test(v.caminho)) e.foco = e.area;
    e.erro.append(el('span', v.mensagem), document.createElement('br'));
  });
  const alvo = $('violacoes');
  alvo.append(el('p', violacoes.length === 1 ? 'Há 1 problema no envio:' : 'Há ' + violacoes.length + ' problemas no envio:'), lista);
  const primeiro = comErro.length ? comErro[0].foco || comErro[0].fs.querySelector('input, textarea') : alvo;
  primeiro.focus();
}

function concluir(texto) {
  fim = true;
  if (fonte) fonte.close();
  $('form').hidden = true;
  $('contexto').hidden = true;
  estado('');
  $('conexao').textContent = '';
  $('concluido-texto').textContent = texto;
  $('concluido').hidden = false;
  $('concluido-titulo').focus();
}

async function chamar(url, corpo) {
  return fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: corpo });
}

async function enviar(ev) {
  ev.preventDefault();
  if (ocupado || fim) return;
  limpar();
  const itens = [];
  const respondidos = [];
  const locais = [];
  estados.forEach((e) => {
    const r = ler(e);
    if (r && r.local) locais.push({ item: e, caminho: '', mensagem: r.local });
    else if (r) itens.push(r);
    if (r || !e.item.obrigatoria) respondidos.push(e); /* the server adds `pulada` to the optional ones left out */
  });
  if (locais.length) return mostrar(locais, respondidos);
  ocupado = true;
  $('enviar').disabled = true;
  estado('Enviando…');
  try {
    const r = await chamar('/enviar', JSON.stringify({ itens }));
    if (r.status === 200) return concluir('Respostas enviadas ao dh. Pode fechar esta aba.');
    if (r.status === 409) return concluir('A sessão já terminou ou já recebeu um envio. Pode fechar esta aba.');
    const corpo = await r.json().catch(() => ({}));
    estado('');
    if (r.status === 422 && Array.isArray(corpo.violacoes)) mostrar(corpo.violacoes, respondidos);
    else estado('O dh recusou o envio (' + r.status + '). Tente de novo.');
  } catch (err) {
    estado('Não consegui falar com o dh. Se ele já encerrou, feche esta aba; senão, tente de novo.');
  } finally {
    ocupado = false;
    if (!fim) $('enviar').disabled = false;
  }
}

async function cancelar() {
  if (ocupado || fim) return;
  ocupado = true;
  try {
    const r = await chamar('/cancelar', '');
    if (r.status === 200 || r.status === 409) return concluir(r.status === 200 ? 'Cancelado. Nenhuma resposta foi enviada. Pode fechar esta aba.' : 'A sessão já terminou. Pode fechar esta aba.');
    estado('O dh recusou o cancelamento (' + r.status + ').');
  } catch (err) {
    estado('Não consegui falar com o dh. Se ele já encerrou, feche esta aba.');
  } finally {
    ocupado = false;
  }
}

async function carregar() {
  try {
    const r = await fetch('/perguntas.json');
    if (!r.ok) throw new Error(String(r.status));
    const p = await r.json();
    if (fim) return; /* Cancelar or Enviar finished the session while the questions were loading */
    document.title = p.tema + ' · dh decidir';
    $('titulo').textContent = p.tema;
    if (p.contexto) {
      $('contexto').textContent = p.contexto;
      $('contexto').hidden = false;
    }
    estados = p.itens.map(montar);
    $('itens').replaceChildren(...estados.map((e) => e.fs));
    if (!estados.length) return estado('Este formulário não tem perguntas. Use Cancelar ou feche a aba.');
    estado('');
    $('enviar').disabled = false;
  } catch (err) {
    if (fim) return;
    estado('Não consegui carregar as perguntas. Feche esta aba e rode o comando de novo.');
  }
}

/* The server reads the open stream as "tab open"; closing the tab (not reloading) cancels the session. */
const fonte = new EventSource('/eventos');
fonte.onopen = () => { $('conexao').textContent = ''; };
fonte.onerror = () => { if (!fim) $('conexao').textContent = 'Conexão com o dh perdida. Se ele já encerrou, feche esta aba.'; };

$('form').addEventListener('submit', enviar);
$('cancelar').addEventListener('click', cancelar);
carregar();
