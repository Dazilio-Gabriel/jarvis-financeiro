import { useState } from 'react'
import { NavLink } from 'react-router-dom'
import { buscarEstatisticas, buscarParceladas, type Estatisticas as Dados } from '../api'
import Rosca from '../componentes/Rosca'
import { Cabecalho, Cartao, Carregando, Erro, Kpi, Pill, SeletorMes, SeletorVisao, Vazio } from '../componentes/Base'
import { DetalheCompra, ListaCompras } from '../componentes/Parceladas'
import { fmtBRL, linkCategoria, mesAtual, mesCurto, ordenarCompras, rotuloMes, useBusca } from '../util'

// variacao contra o mes anterior, em texto: "▲ 12%" / "▼ 8%" / "novo"
function Variacao({ atual, anterior }: { atual: number; anterior: number }) {
  if (!anterior) return <span className="var neutra">novo</span>
  const pct = Math.round(((atual - anterior) / anterior) * 100)
  if (pct === 0) return <span className="var neutra">=</span>
  // gasto subindo e ruim (vermelho), caindo e bom (verde)
  return <span className={`var ${pct > 0 ? 'sobe' : 'cai'}`}>{pct > 0 ? `▲ ${pct}%` : `▼ ${-pct}%`}</span>
}

export default function Estatisticas() {
  const [mes, setMes] = useState(mesAtual())
  const [visao, setVisao] = useState('')
  const [estado, recarregar] = useBusca((s) => buscarEstatisticas(mes, s), [mes, visao])
  // parcela e sempre do mes da fatura, qualquer que seja a visao
  const [parcelas, recarregarParcelas] = useBusca((s) => buscarParceladas(mes, s), [mes])
  const [aberta, setAberta] = useState<number | null>(null)

  const cabecalho = (
    <Cabecalho
      rotulo={`Estatísticas · ${rotuloMes(`${mes}-01`).toUpperCase()}`}
      titulo={
        <>
          para onde foi <em>o dinheiro</em>
        </>
      }
      sub="mês da compra: quando você gastou · mês da fatura: quando você paga"
      acao={
        <>
          <SeletorVisao aoMudar={setVisao} />
          <SeletorMes mes={mes} aoMudar={setMes} />
        </>
      }
    />
  )

  if (estado.fase === 'carregando') {
    return (
      <>
        {cabecalho}
        <Carregando linhas={6} />
      </>
    )
  }
  if (estado.fase === 'erro') {
    return (
      <>
        {cabecalho}
        <Erro mensagem={estado.mensagem} aoTentar={recarregar} />
      </>
    )
  }

  const d: Dados = estado.dados
  if (d.transacoes === 0) {
    return (
      <>
        {cabecalho}
        <Vazio titulo="Nenhum lançamento neste mês">
          <p>Use as setas para ir a outro mês, ou importe a fatura na tela de importação.</p>
        </Vazio>
      </>
    )
  }

  const maiorEsta = Math.max(...d.estabelecimentos.map((e) => e.total_centavos), 1)
  const maiorMes = Math.max(...d.evolucao.map((m) => m.total_centavos), 1)
  const topo = d.estabelecimentos[0]
  const p = parcelas.fase === 'ok' ? parcelas.dados : null
  const ativas = p ? ordenarCompras(p.compras).filter((c) => c.situacao === 'ativa') : []
  const compra = p?.compras.find((c) => c.id === aberta)
  const aoMudarCompra = () => {
    recarregarParcelas()
    recarregar() // a categoria da compra muda os totais por categoria do mes
  }

  return (
    <>
      {cabecalho}

      <section className="kpis">
        <Kpi rotulo="Gasto no mês" centavos={d.saidas_centavos} cor="vermelho" destaque indice={0} />
        <Kpi rotulo="Mês anterior" centavos={d.saidas_mes_anterior} indice={1} />
        <Kpi rotulo="Parcelas nesta fatura" centavos={p?.no_mes_centavos ?? 0} indice={2} />
        <Kpi rotulo="Parcelas a vencer" centavos={p?.restante_centavos ?? 0} cor="vermelho" indice={3} />
      </section>

      {topo && (
        <p className="frase-destaque surgir">
          Onde mais saiu dinheiro: <strong>{topo.nome}</strong>, {fmtBRL(topo.total_centavos)} em{' '}
          {topo.quantidade} {topo.quantidade === 1 ? 'compra' : 'compras'}.{' '}
          {d.saidas_mes_anterior > 0 && (
            <>
              No total, você gastou{' '}
              <strong>
                {d.saidas_centavos > d.saidas_mes_anterior ? 'mais' : 'menos'} que no mês anterior
              </strong>{' '}
              ({fmtBRL(Math.abs(d.saidas_centavos - d.saidas_mes_anterior))} de diferença).
            </>
          )}
        </p>
      )}

      <div className="grade">
        <Cartao
          titulo="Por categoria"
          indice={1}
          extra={
            d.categorias.some((c) => c.categoria_id === null) && (
              <NavLink to="/categorias" className="botao pequeno">
                ✦ categorizar com IA
              </NavLink>
            )
          }
        >
          <div className="rosca-bloco">
            <Rosca
              fatias={d.categorias.map((c) => ({ nome: c.nome, cor: c.cor, valor: c.total_centavos }))}
              total={d.saidas_centavos}
            />
            <ul className="legenda">
              {d.categorias.map((c) => (
                <li key={c.nome}>
                  <span className="dot" style={{ background: c.cor }} />
                  <NavLink to={linkCategoria(c.categoria_id, d.mes)} className="legenda-nome link-categoria">
                    {c.nome}
                  </NavLink>
                  <span className="legenda-pct">
                    {d.saidas_centavos ? Math.round((c.total_centavos / d.saidas_centavos) * 100) : 0}%
                  </span>
                </li>
              ))}
            </ul>
          </div>
        </Cartao>

        <Cartao titulo="Onde você mais gastou" indice={2}>
          <ul className="lista-esta">
            {d.estabelecimentos.slice(0, 10).map((e) => (
              <li key={e.nome}>
                <div className="esta-texto">
                  <span>
                    No <strong>{e.nome}</strong> você gastou <strong>{fmtBRL(e.total_centavos)}</strong>
                  </span>
                  <em>
                    {e.quantidade} {e.quantidade === 1 ? 'compra' : 'compras'} · {e.categoria}
                  </em>
                </div>
                <div className="barra">
                  <div
                    className="barra-fill"
                    style={
                      { '--largura': `${(e.total_centavos / maiorEsta) * 100}%`, background: e.cor } as React.CSSProperties
                    }
                  />
                </div>
              </li>
            ))}
          </ul>
        </Cartao>
      </div>

      <Cartao titulo="Categorias em detalhe" indice={3}>
        <div className="tabela-rolagem">
          <table className="tabela-estat">
            <thead>
              <tr>
                <th>categoria</th>
                <th>gasto</th>
                <th>compras</th>
                <th>ticket médio</th>
                <th>vs. mês anterior</th>
                <th>orçamento</th>
              </tr>
            </thead>
            <tbody>
              {d.categorias.map((c) => (
                <tr key={c.nome}>
                  <td>
                    <NavLink to={linkCategoria(c.categoria_id, d.mes)} className="link-categoria">
                      <span className="dot" style={{ background: c.cor }} /> {c.nome}
                    </NavLink>
                  </td>
                  <td className="num">{fmtBRL(c.total_centavos)}</td>
                  <td className="num">{c.quantidade}</td>
                  <td className="num">{fmtBRL(c.ticket_medio_centavos)}</td>
                  <td className="num">
                    <Variacao atual={c.total_centavos} anterior={c.mes_anterior_centavos} />
                  </td>
                  <td className="num">
                    {c.orcamento_centavos ? (
                      <span className={c.total_centavos > c.orcamento_centavos ? 'var sobe' : 'var cai'}>
                        {Math.round((c.total_centavos / c.orcamento_centavos) * 100)}% de{' '}
                        {fmtBRL(c.orcamento_centavos)}
                      </span>
                    ) : (
                      <span className="var neutra">sem meta</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Cartao>

      <Cartao
        titulo="Compras parceladas"
        indice={4}
        extra={
          <span className="cartao-extra">
            {p && p.repetidas > 0 && <Pill tom="aviso">{p.repetidas} repetidas</Pill>}
            {ativas.length > 0 && <Pill tom="alerta">{ativas.length} ativas</Pill>}
            <NavLink to="/parcelas" className="link">
              ver todas →
            </NavLink>
          </span>
        }
      >
        {parcelas.fase === 'carregando' && <Carregando linhas={3} />}
        {parcelas.fase === 'erro' && <p className="dica">{parcelas.mensagem}</p>}
        {p &&
          (ativas.length === 0 ? (
            <p className="dica">Nenhuma parcela na fatura deste mês.</p>
          ) : (
            <ListaCompras compras={ativas} aoAbrir={setAberta} />
          ))}
      </Cartao>

      <Cartao titulo="Evolução por categoria · 6 meses" indice={5}>
        <div className="empilhado">
          {d.evolucao.map((m) => (
            <div key={m.mes} className={`emp-col ${m.mes === d.mes ? 'atual' : ''}`}>
              <span className="emp-valor">{m.total_centavos ? fmtBRL(m.total_centavos) : '—'}</span>
              <div className="emp-pilha" style={{ height: `${(m.total_centavos / maiorMes) * 180}px` }}>
                {m.categorias.map((c) => (
                  <div
                    key={c.nome}
                    style={{ flexGrow: c.total_centavos, background: c.cor }}
                    title={`${c.nome}: ${fmtBRL(c.total_centavos)}`}
                  />
                ))}
              </div>
              <span className="emp-mes">{mesCurto(m.mes)}</span>
            </div>
          ))}
        </div>
      </Cartao>

      {compra && p && (
        <DetalheCompra compra={compra} mes={p.mes} aoFechar={() => setAberta(null)} aoMudar={aoMudarCompra} />
      )}
    </>
  )
}
