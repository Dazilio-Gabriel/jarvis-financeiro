import { useEffect, useRef, useState } from 'react'
import {
  apagarRepetidas,
  buscarCategorias,
  categorizarCompra,
  criarCategoria,
  type CompraParcelada,
  type Parceladas,
} from '../api'
import Icone from './Icone'
import { Pill } from './Base'
import Rosca from './Rosca'
import { fatiasDe, fmtBRL, fmtCurto, fmtData, mesCurto, naLegenda, somarMes, useBusca, type Fatia } from '../util'

function situacao(c: CompraParcelada) {
  if (c.situacao === 'cancelada') return `cancelada · estornada na fatura de ${mesCurto(c.cancelada)}`
  if (c.situacao === 'futura') return `começa na fatura de ${mesCurto(c.inicio)}`
  if (c.situacao === 'quitada') return `${c.total}x · terminou em ${mesCurto(c.termina)}`
  return `parcela ${c.numero} de ${c.total}`
}

/** Uma linha por compra (e nao por parcela): clicar abre o detalhe. */
export function ListaCompras({
  compras,
  aoAbrir,
}: {
  compras: CompraParcelada[]
  aoAbrir: (id: number) => void
}) {
  return (
    <ul className="lista-parc">
      {compras.map((c, i) => (
        <li key={c.id}>
          <button className="parc-item" onClick={() => aoAbrir(c.id)} title="ver a compra">
            <div className="parc-topo">
              <span className="parc-nome">
                <strong>{c.estabelecimento}</strong>
                {c.copias > 1 && <Pill tom="aviso">{c.copias}× na fatura</Pill>}
              </span>
              <span className="num">
                {fmtBRL(c.valor_centavos * c.copias)}
                <em>/mês</em>
              </span>
            </div>
            <div className="barra">
              <div
                className="barra-fill"
                style={
                  {
                    '--largura': `${(c.pagas / c.total) * 100}%`,
                    '--i': i,
                    background: c.cor,
                  } as React.CSSProperties
                }
              />
            </div>
            <div className="parc-rodape">
              <span>
                <span className="dot" style={{ background: c.cor }} /> {c.categoria} · {situacao(c)}
              </span>
              <span>
                {c.restante_centavos > 0
                  ? `faltam ${fmtBRL(c.restante_centavos)} · até ${mesCurto(c.termina)}`
                  : c.situacao === 'ativa'
                    ? 'última parcela'
                    : c.situacao}
              </span>
            </div>
          </button>
        </li>
      ))}
    </ul>
  )
}

/** Linha de nomes com a cor de cada categoria, na ordem da pilha (de baixo para cima). */
export function LegendaCategorias({ legenda }: { legenda: Fatia[] }) {
  return (
    <ul className="legenda-linha">
      {legenda.map((f) => (
        <li key={f.nome}>
          <span className="dot" style={{ background: f.cor }} />
          {f.nome}
        </li>
      ))}
    </ul>
  )
}

/**
 * Quanto as parcelas tiram de cada fatura daqui para frente, empilhado por categoria. Cada
 * categoria fica sempre na mesma altura da pilha (a maior embaixo), para dar para seguir de um mes
 * para o outro.
 */
export function GraficoProjecao({
  projecao,
  mes,
  legenda,
}: {
  projecao: Parceladas['projecao']
  mes: string
  legenda: Fatia[]
}) {
  const maior = Math.max(...projecao.map((m) => m.total_centavos), 1)
  return (
    <div className="empilhado projecao">
      {projecao.map((m, i) => (
        <div
          key={m.mes}
          className={`emp-col ${m.mes === mes ? 'atual' : ''}`}
          title={`fatura de ${mesCurto(m.mes)}: ${fmtBRL(m.total_centavos)}`}
        >
          {/* valor so onde muda: parcela e degrau, e 12 rotulos iguais lado a lado se atropelam */}
          <span className="emp-valor">
            {m.total_centavos === 0 ? '—' : i > 0 && m.total_centavos === projecao[i - 1].total_centavos ? '' : fmtCurto(m.total_centavos)}
          </span>
          <div className="emp-pilha" style={{ height: `${(m.total_centavos / maior) * 180}px` }}>
            {naLegenda(fatiasDe(m.categorias), legenda).map((c) => (
              <div
                key={c.nome}
                style={{ flexGrow: c.valor, background: c.cor }}
                title={`${c.nome}: ${fmtBRL(c.valor)}`}
              />
            ))}
          </div>
          <span className="emp-mes">{mesCurto(m.mes)}</span>
        </div>
      ))}
    </div>
  )
}

/** Pizza do que ainda falta pagar, por categoria, com o valor e a fatia de cada uma ao lado. */
export function PizzaRestante({ compras, legenda }: { compras: CompraParcelada[]; legenda: Fatia[] }) {
  const partes = naLegenda(
    compras.map((c) => ({ nome: c.categoria, cor: c.cor, valor: c.restante_centavos })),
    legenda,
  )
  const total = partes.reduce((s, f) => s + f.valor, 0)
  if (total === 0) return null

  return (
    <div className="rosca-bloco">
      <Rosca fatias={partes} total={total} rotulo="o que falta pagar, por categoria" />
      <ul className="legenda">
        {partes.map((f) => (
          <li key={f.nome}>
            <span className="dot" style={{ background: f.cor }} />
            <span className="legenda-nome">{f.nome}</span>
            <span className="legenda-valor">{fmtBRL(f.valor)}</span>
            <span className="legenda-pct">{Math.round((f.valor / total) * 100)}%</span>
          </li>
        ))}
      </ul>
    </div>
  )
}

/**
 * Detalhe de uma compra parcelada, num <dialog> nativo (Esc e clique fora fecham).
 * Mudar a categoria vale para todas as parcelas; a repetida pode ser apagada.
 */
export function DetalheCompra({
  compra: c,
  mes,
  aoFechar,
  aoMudar,
}: {
  compra: CompraParcelada
  mes: string
  aoFechar: () => void
  aoMudar: () => void
}) {
  const ref = useRef<HTMLDialogElement>(null)
  const [categorias, recarregarCategorias] = useBusca((s) => buscarCategorias(s))
  const [salvando, setSalvando] = useState(false)
  const [erro, setErro] = useState('')
  const [feito, setFeito] = useState('')

  // sem close() na limpeza: o close dispara onClose, e no StrictMode a montagem dupla fecharia na hora
  useEffect(() => {
    const d = ref.current
    if (d && !d.open) d.showModal()
  }, [])

  const escolhiveis = categorias.fase === 'ok' ? categorias.dados.categorias.filter((x) => x.nome !== 'Entrada') : []
  const repetidoPorMes = c.valor_centavos * (c.copias - 1)

  async function rodar(acao: () => Promise<string>) {
    setSalvando(true)
    setErro('')
    setFeito('')
    try {
      const msg = await acao()
      if (!msg) return // desistiu no prompt
      setFeito(msg)
      aoMudar()
    } catch (e: unknown) {
      setErro(e instanceof Error ? e.message : 'não deu para salvar')
    } finally {
      setSalvando(false)
    }
  }

  function mudarCategoria(valor: string) {
    rodar(async () => {
      let id: number | null = valor === '' ? null : Number(valor)
      if (valor === 'nova') {
        const nome = prompt(`Nome da nova categoria para ${c.estabelecimento} (ex.: Jogos):`)?.trim()
        if (!nome) return ''
        id = (await criarCategoria(nome, '')).id // o servidor escolhe uma cor que a familia nao usa
        recarregarCategorias()
      }
      const r = await categorizarCompra(c.id, id)
      return `${r.parcelas} ${r.parcelas === 1 ? 'parcela atualizada' : 'parcelas atualizadas'}`
    })
  }

  function apagar() {
    const ok = confirm(
      `Apagar a cópia repetida de ${c.estabelecimento}? Fica uma parcela de ${fmtBRL(c.valor_centavos)} por fatura ` +
        `e os gastos caem ${fmtBRL(repetidoPorMes)} por mês. Reimportar a fatura não traz a cópia de volta.`,
    )
    if (!ok) return
    rodar(async () => {
      const r = await apagarRepetidas(c.id)
      return `${r.removidas} ${r.removidas === 1 ? 'linha repetida apagada' : 'linhas repetidas apagadas'}`
    })
  }

  return (
    <dialog
      ref={ref}
      className="detalhe-compra"
      aria-labelledby="dc-titulo"
      onClose={aoFechar}
      // clique no fundo escuro: o alvo e o proprio <dialog>, que nao tem padding
      onClick={(e) => e.target === ref.current && ref.current.close()}
    >
      <div className="dc-corpo">
        <header className="dc-topo">
          <div>
            <span className="rotulo">compra parcelada · {c.total}x</span>
            <h2 id="dc-titulo">{c.estabelecimento}</h2>
            <p className="dica">{c.descricao}</p>
          </div>
          <button className="btn-icone" onClick={() => ref.current?.close()} aria-label="fechar">
            <Icone nome="x" />
          </button>
        </header>

        {c.situacao === 'cancelada' && (
          <div className="dc-alerta neutro">
            <div>
              <strong>Compra cancelada</strong>
              <p>
                O estorno da compra inteira veio na fatura de {mesCurto(c.cancelada)}: as parcelas que faltavam não
                entram mais na conta.
              </p>
            </div>
          </div>
        )}

        {c.copias > 1 && c.situacao !== 'cancelada' && (
          <div className="dc-alerta">
            <div>
              <strong>Aparece {c.copias} vezes em cada fatura</strong>
              <p>
                Se você comprou uma vez só, é importação repetida e está somando{' '}
                <b>{fmtBRL(repetidoPorMes)} a mais por mês</b>. Se foram {c.copias} compras iguais, pode deixar.
              </p>
            </div>
            <button className="botao perigo" onClick={apagar} disabled={salvando}>
              apagar a repetida
            </button>
          </div>
        )}

        <div className="dc-numeros">
          <div>
            <span>parcela</span>
            <strong>{fmtBRL(c.valor_centavos * c.copias)}</strong>
            <em>{c.copias > 1 ? `${c.copias}× ${fmtBRL(c.valor_centavos)}` : 'por mês'}</em>
          </div>
          <div>
            <span>valor da compra</span>
            <strong>{fmtBRL(c.valor_total_centavos)}</strong>
            <em>em {c.total}x</em>
          </div>
          <div>
            <span>já foi</span>
            <strong>{fmtBRL(c.valor_total_centavos - c.restante_centavos)}</strong>
            <em>
              {c.pagas} de {c.total}, até {mesCurto(mes)}
            </em>
          </div>
          <div>
            <span>falta</span>
            <strong className={c.restante_centavos > 0 ? 'vermelho' : 'verde'}>{fmtBRL(c.restante_centavos)}</strong>
            <em>{c.restante_centavos > 0 ? `última em ${mesCurto(c.termina)}` : 'quitada'}</em>
          </div>
        </div>

        <div className="dc-linha" role="img" aria-label={`parcela ${Math.max(c.pagas, 0)} de ${c.total} em ${mesCurto(mes)}`}>
          {Array.from({ length: c.total }, (_, i) => {
            const n = i + 1
            const estado = n < c.numero ? 'paga' : n === c.numero ? 'atual' : 'futura'
            return (
              <span
                key={n}
                className={`dc-seg ${estado}`}
                style={estado === 'futura' ? undefined : { background: c.cor }}
                title={`${n}/${c.total} · fatura de ${mesCurto(somarMes(c.inicio, i))}`}
              />
            )
          })}
        </div>
        <div className="dc-linha-legenda">
          <span>1ª · {mesCurto(c.inicio)}</span>
          <span>{c.situacao === 'ativa' ? `${c.numero}ª nesta fatura` : situacao(c)}</span>
          <span>
            {c.total}ª · {mesCurto(c.termina)}
          </span>
        </div>

        <label className="dc-campo">
          <span>Categoria</span>
          <select value={c.categoria_id ?? ''} onChange={(e) => mudarCategoria(e.target.value)} disabled={salvando}>
            <option value="">Sem categoria</option>
            {escolhiveis.map((x) => (
              <option key={x.id} value={x.id}>
                {x.nome}
              </option>
            ))}
            <option value="nova">+ nova categoria…</option>
          </select>
          <small>Vale para todas as parcelas, inclusive as que vierem nas próximas faturas.</small>
        </label>

        {feito && <p className="dc-feito">✓ {feito}</p>}
        {erro && <p className="entrar-erro">{erro}</p>}

        <details className="dc-importadas">
          <summary>
            {c.parcelas.length} {c.parcelas.length === 1 ? 'linha importada' : 'linhas importadas'} das faturas
          </summary>
          <ul>
            {c.parcelas.map((p) => (
              <li key={p.id}>
                <span className="num">
                  {p.numero}/{c.total}
                </span>
                <span>fatura {mesCurto(p.mes)}</span>
                <span className="fraco">{fmtData(p.data)}</span>
                <span className="num">{fmtBRL(p.valor_centavos)}</span>
              </li>
            ))}
          </ul>
        </details>
      </div>
    </dialog>
  )
}
