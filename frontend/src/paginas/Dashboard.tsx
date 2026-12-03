import { useState } from 'react'
import { NavLink } from 'react-router-dom'
import {
  buscarEvolucao,
  buscarFatura,
  buscarParceladas,
  buscarPatrimonio,
  buscarResumo,
  buscarTransacoes,
  visaoMes,
} from '../api'
import { Cabecalho, Cartao, Carregando, Erro, Kpi, Pill, SeletorMes, SeletorVisao, Vazio } from '../componentes/Base'
import { DetalheCompra, ListaCompras } from '../componentes/Parceladas'
import CartaoFatura, { KpiFatura } from '../componentes/Fatura'
import { CartaoAlertas } from '../componentes/Alertas'
import {
  fmtBRL,
  fmtDataCurta,
  fmtMoeda,
  limitesMes,
  linkCategoria,
  mesAtual,
  mesFaturaAberta,
  ordenarCompras,
  periodoFatura,
  rotuloMes,
  useBusca,
} from '../util'

export default function Dashboard() {
  // mes do painel e a visao (compra ou fatura) que a pessoa escolheu. Quem acompanha pela fatura
  // comeca na fatura aberta: do dia 8 em diante ela ja e a do mes seguinte, como no app do banco.
  const [mes, setMes] = useState(() => (visaoMes() === 'fatura' ? mesFaturaAberta() : mesAtual()))
  const [visao, setVisao] = useState<string>(visaoMes)
  const [fatura, recarregarFatura] = useBusca((s) => buscarFatura(mes, s), [mes])
  const { de, ate } = limitesMes(mes)
  const [resumo, recarregar] = useBusca((s) => buscarResumo(s, de, ate), [mes, visao])
  const [ultimas] = useBusca((s) => buscarTransacoes({ limite: 8, de, ate }, s), [mes, visao])
  const [evolucao] = useBusca((s) => buscarEvolucao(s, 6), [visao])
  const [patrimonio] = useBusca((s) => buscarPatrimonio(s))
  const [parcelas, recarregarParcelas] = useBusca((s) => buscarParceladas(mes, s), [mes])
  const [aberta, setAberta] = useState<number | null>(null)

  if (resumo.fase === 'carregando') {
    return (
      <>
        <Cabecalho rotulo="Carregando" titulo="Dashboard" />
        <Carregando linhas={5} />
      </>
    )
  }

  if (resumo.fase === 'erro') {
    return (
      <>
        <Cabecalho rotulo="Erro" titulo="Dashboard" />
        <Erro mensagem={resumo.mensagem} aoTentar={recarregar} />
      </>
    )
  }

  const r = resumo.dados
  const estouradas = r.por_categoria.filter(
    (c) => c.orcamento_centavos && c.total_centavos > c.orcamento_centavos,
  ).length
  const maiorGasto = Math.max(1, ...r.por_categoria.map((c) => c.total_centavos))
  const categorias = r.por_categoria.length === 1 ? '1 categoria' : `${r.por_categoria.length} categorias`
  const f = fatura.fase === 'ok' ? fatura.dados : null
  // na visao por fatura, "dezembro" nao e o mes do calendario: e o que foi comprado de 08/11 a 07/12
  const periodo = visao === 'fatura' && f && f.cartoes.length > 0 ? ` · compras de ${periodoFatura(f)}` : ''

  const semDados = r.transacoes === 0
  const p = parcelas.fase === 'ok' ? parcelas.dados : null
  const ativas = p ? ordenarCompras(p.compras).filter((c) => c.situacao === 'ativa') : []
  const compra = p?.compras.find((c) => c.id === aberta)

  return (
    <>
      <Cabecalho
        rotulo={`Resumo · ${rotuloMes(r.de).toUpperCase()}`}
        titulo={
          semDados ? (
            <>nenhum lançamento ainda</>
          ) : (
            <>
              você gastou <em>{fmtBRL(r.saidas_centavos)}</em>
            </>
          )
        }
        sub={
          semDados
            ? 'importe o CSV do banco para começar'
            : `${r.transacoes} ${r.transacoes === 1 ? 'lançamento' : 'lançamentos'} em ${categorias}${periodo}`
        }
        acao={
          <>
            <SeletorVisao aoMudar={setVisao} />
            <SeletorMes mes={mes} aoMudar={setMes} />
            <NavLink to="/importar" className="botao primario">
              importar CSV
            </NavLink>
          </>
        }
      />

      {semDados ? (
        <Vazio icone="◇" titulo="Sem dados neste mês">
          <p>
            Exporte o extrato ou a fatura do Nubank em CSV e envie na tela de importação.
          </p>
          <NavLink to="/importar" className="botao primario">
            ir para importação
          </NavLink>
        </Vazio>
      ) : (
        <>
          <section className="kpis">
            {f && <KpiFatura fatura={f} indice={0} />}
            <Kpi rotulo="Entradas" centavos={r.entradas_centavos} cor="verde" indice={0} />
            <Kpi rotulo="Saídas" centavos={r.saidas_centavos} cor="vermelho" indice={1} />
            <Kpi
              rotulo="Saldo"
              centavos={r.saldo_centavos}
              cor={r.saldo_centavos >= 0 ? 'verde' : 'vermelho'}
              destaque
              indice={2}
            />
            <Kpi
              rotulo="Lançamentos"
              centavos={r.transacoes}
              cor="neutro"
              indice={3}
              sufixo=""
            />
          </section>

          <CartaoAlertas mes={mes} visao={visao} indice={4} />

          {f && <CartaoFatura fatura={f} aoAcertar={recarregarFatura} indice={4} />}

          <div className="grade">
            <Cartao
              titulo="Gastos por categoria"
              extra={<span className="rotulo fraco">Orçamento</span>}
              indice={4}
              rodape={
                <>
                  <Pill>{categorias}</Pill>
                  {estouradas > 0 && <Pill tom="alerta">{estouradas} estouradas</Pill>}
                </>
              }
            >
              <div className="lista">
                {r.por_categoria.map((c, i) => {
                  const pct = c.orcamento_centavos
                    ? Math.round((c.total_centavos / c.orcamento_centavos) * 100)
                    : null
                  const estourou = pct !== null && pct > 100
                  // sem meta, a barra cheia parecia "orcamento estourado": mede contra o maior gasto do mes
                  const largura = pct ?? (c.total_centavos / maiorGasto) * 100

                  return (
                    <NavLink
                      to={linkCategoria(c.categoria_id, mes)}
                      className="linha clicavel"
                      key={c.categoria_id ?? c.nome}
                      style={{ '--i': i } as React.CSSProperties}
                      title={`ver as compras de ${c.nome}`}
                    >
                      <div className="linha-topo">
                        <span className="linha-nome">
                          <span className="dot" style={{ background: c.cor }} />
                          {c.nome}
                          <em className="linha-qtd">{c.quantidade}x</em>
                        </span>
                        <span className="linha-valor">
                          {fmtBRL(c.total_centavos)}
                          {pct !== null && (
                            <span className={estourou ? 'pct estourou' : 'pct'}>{pct}%</span>
                          )}
                        </span>
                      </div>

                      <div className="barra">
                        <div
                          className={estourou ? 'barra-fill estourou' : 'barra-fill'}
                          style={
                            {
                              '--largura': `${Math.min(largura, 100)}%`,
                              '--i': i,
                              background: estourou ? undefined : c.cor,
                            } as React.CSSProperties
                          }
                        />
                      </div>
                    </NavLink>
                  )
                })}
              </div>
            </Cartao>

            <Cartao
              titulo="Últimos lançamentos"
              indice={5}
              extra={
                <NavLink to="/transacoes" className="link">
                  ver todos →
                </NavLink>
              }
            >
              {ultimas.fase === 'carregando' && <Carregando linhas={5} />}
              {ultimas.fase === 'erro' && <p className="dica">{ultimas.mensagem}</p>}
              {ultimas.fase === 'ok' && (
                <div className="lancamentos">
                  {ultimas.dados.transacoes.map((t, i) => (
                    <div
                      className="lanc"
                      key={t.id}
                      style={{ '--i': i } as React.CSSProperties}
                    >
                      <span className="lanc-data">{fmtDataCurta(t.data)}</span>
                      <span className="lanc-desc">
                        {t.descricao}
                        <em>{t.conta || t.fonte}</em>
                      </span>
                      <span
                        className={
                          t.valor_centavos < 0 ? 'lanc-valor saida' : 'lanc-valor entrada'
                        }
                      >
                        {fmtBRL(t.valor_centavos)}
                      </span>
                    </div>
                  ))}
                </div>
              )}
            </Cartao>
          </div>

          {p && ativas.length > 0 && (
            <Cartao
              titulo="Compras parceladas"
              indice={5}
              extra={
                <NavLink to="/parcelas" className="botao pequeno">
                  ver todas
                </NavLink>
              }
            >
              <div className="parc-resumo">
                <div>
                  <span className="rotulo fraco">Nesta fatura</span>
                  <strong className="kpi-valor vermelho">{fmtBRL(p.no_mes_centavos)}</strong>
                </div>
                <div>
                  <span className="rotulo fraco">Ainda falta</span>
                  <strong className="kpi-valor">{fmtBRL(p.restante_centavos)}</strong>
                </div>
                <div>
                  <span className="rotulo fraco">Compras ativas</span>
                  <strong className="kpi-valor">{p.ativas}</strong>
                </div>
              </div>
              {p.repetidas > 0 && (
                <NavLink to="/parcelas" className="parc-alerta">
                  {p.repetidas === 1
                    ? '1 compra aparece repetida na fatura e pode estar inflando o gasto — conferir'
                    : `${p.repetidas} compras aparecem repetidas na fatura e podem estar inflando o gasto — conferir`}
                </NavLink>
              )}
              <ListaCompras compras={ativas.slice(0, 4)} aoAbrir={setAberta} />
              {ativas.length > 4 && (
                <NavLink to="/parcelas" className="link parc-mais">
                  + {ativas.length - 4} {ativas.length - 4 === 1 ? 'compra' : 'compras'} →
                </NavLink>
              )}
            </Cartao>
          )}

          {patrimonio.fase === 'ok' && (
            <Cartao
              titulo="Investimentos"
              indice={5}
              extra={
                <NavLink to="/investimentos" className="botao pequeno">
                  {patrimonio.dados.ativos.length ? 'ver tudo' : '+ cadastrar'}
                </NavLink>
              }
            >
              {patrimonio.dados.ativos.length === 0 ? (
                <p className="dica">
                  Cadastre suas caixinhas e as contas em euro e dólar para ver o patrimônio aqui.
                </p>
              ) : (
                <div className="patrimonio-resumo">
                  <div>
                    <span className="rotulo fraco">Patrimônio</span>
                    <strong className="kpi-valor verde">{fmtBRL(patrimonio.dados.total_centavos)}</strong>
                  </div>
                  <ul>
                    {patrimonio.dados.ativos.slice(0, 5).map((a) => (
                      <li key={a.id}>
                        <span>{a.nome}</span>
                        <span className="num">
                          {fmtMoeda(a.saldo_centavos, a.moeda)}
                          {a.moeda !== 'BRL' && a.reais_centavos !== null && (
                            <em> ≈ {fmtBRL(a.reais_centavos)}</em>
                          )}
                        </span>
                      </li>
                    ))}
                  </ul>
                </div>
              )}
            </Cartao>
          )}

          {evolucao.fase === 'ok' && evolucao.dados.meses.length > 1 && (
            <Cartao titulo="Evolução mensal" indice={6}>
              <Evolucao meses={evolucao.dados.meses} />
            </Cartao>
          )}
        </>
      )}

      {compra && p && (
        <DetalheCompra
          compra={compra}
          mes={p.mes}
          aoFechar={() => setAberta(null)}
          aoMudar={() => {
            recarregarParcelas()
            recarregar() // a categoria da compra muda os gastos por categoria
          }}
        />
      )}
    </>
  )
}

function Evolucao({ meses }: { meses: { mes: string; total_centavos: number }[] }) {
  const maior = Math.max(...meses.map((m) => m.total_centavos), 1)

  return (
    <div className="evolucao">
      {meses.map((m, i) => (
        <div className="evo-col" key={m.mes} style={{ '--i': i } as React.CSSProperties}>
          <span className="evo-valor">{fmtBRL(m.total_centavos)}</span>
          <div
            className="evo-barra"
            style={
              { '--altura': `${(m.total_centavos / maior) * 100}%`, '--i': i } as React.CSSProperties
            }
          />
          <span className="evo-mes">{m.mes}</span>
        </div>
      ))}
    </div>
  )
}
