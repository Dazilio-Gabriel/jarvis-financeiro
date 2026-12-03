import { useState } from 'react'
import { NavLink } from 'react-router-dom'
import { buscarParceladas } from '../api'
import { Cabecalho, Cartao, Carregando, Erro, Kpi, Pill, SeletorMes, Vazio } from '../componentes/Base'
import { DetalheCompra, GraficoProjecao, LegendaCategorias, ListaCompras, PizzaRestante } from '../componentes/Parceladas'
import { fmtBRL, legendaProjecao, mesAtual, ordenarCompras, rotuloMes, useBusca } from '../util'

type Filtro = 'abertas' | 'quitadas' | 'todas' // quitadas inclui as canceladas

export default function Parceladas() {
  const [mes, setMes] = useState(mesAtual())
  const [filtro, setFiltro] = useState<Filtro>('abertas')
  const [aberta, setAberta] = useState<number | null>(null)
  const [estado, recarregar] = useBusca((s) => buscarParceladas(mes, s), [mes])

  const cabecalho = (titulo: React.ReactNode, sub?: string) => (
    <Cabecalho
      rotulo={`Compras parceladas · fatura de ${rotuloMes(`${mes}-01`)}`.toUpperCase()}
      titulo={titulo}
      sub={sub}
      acao={<SeletorMes mes={mes} aoMudar={setMes} />}
    />
  )

  if (estado.fase === 'carregando') {
    return (
      <>
        {cabecalho('compras parceladas')}
        <Carregando linhas={6} />
      </>
    )
  }
  if (estado.fase === 'erro') {
    return (
      <>
        {cabecalho('compras parceladas')}
        <Erro mensagem={estado.mensagem} aoTentar={recarregar} />
      </>
    )
  }

  const d = estado.dados
  if (d.compras.length === 0) {
    return (
      <>
        {cabecalho('nenhuma compra parcelada')}
        <Vazio titulo="Nenhuma parcela nas faturas importadas">
          <p>Quando a fatura trouxer "Parcela 2/10", a compra aparece aqui, com o que já foi e o que falta.</p>
          <NavLink to="/importar" className="botao primario">
            importar fatura
          </NavLink>
        </Vazio>
      </>
    )
  }

  // uma legenda so para o grafico e a pizza: a mesma categoria tem a mesma cor e a mesma ordem nos dois
  const legenda = legendaProjecao(d.projecao)
  const compras = ordenarCompras(d.compras)
  const encerrada = (c: (typeof compras)[number]) => c.situacao === 'quitada' || c.situacao === 'cancelada'
  const visiveis = compras.filter((c) => (filtro === 'todas' ? true : filtro === 'quitadas' ? encerrada(c) : !encerrada(c)))
  const repetidas = compras.filter((c) => c.copias > 1 && !encerrada(c))
  const proxima = d.projecao[1]?.total_centavos ?? 0
  const compra = d.compras.find((c) => c.id === aberta)
  const contar = (f: Filtro) =>
    f === 'todas' ? compras.length : compras.filter((c) => (f === 'quitadas' ? encerrada(c) : !encerrada(c))).length

  return (
    <>
      {cabecalho(
        <>
          parcelas levam <em>{fmtBRL(d.no_mes_centavos)}</em> desta fatura
        </>,
        `${d.ativas} ${d.ativas === 1 ? 'compra ativa' : 'compras ativas'} · ainda faltam ${fmtBRL(d.restante_centavos)} nas próximas faturas`,
      )}

      <section className="kpis">
        <Kpi rotulo="Nesta fatura" centavos={d.no_mes_centavos} cor="vermelho" destaque indice={0} />
        <Kpi rotulo="Próxima fatura" centavos={proxima} indice={1} />
        <Kpi rotulo="Ainda falta pagar" centavos={d.restante_centavos} cor="vermelho" indice={2} />
        <Kpi rotulo="Compras ativas" centavos={d.ativas} sufixo="" indice={3} />
      </section>

      {repetidas.length > 0 && (
        <Cartao
          titulo="Parcelas repetidas na fatura"
          className="cartao-aviso"
          indice={1}
          extra={<Pill tom="aviso">{repetidas.length} para conferir</Pill>}
        >
          <p className="dica parc-aviso-texto">
            A mesma parcela aparece mais de uma vez na mesma fatura. Se você comprou uma vez só, é importação
            repetida e o gasto está inflado — abra a compra e apague a cópia.
          </p>
          <ListaCompras compras={repetidas} aoAbrir={setAberta} />
        </Cartao>
      )}

      <div className="grade">
        <Cartao
          titulo="Compras"
          indice={2}
          extra={
            <div className="seletor-visao" role="group" aria-label="mostrar">
              {(['abertas', 'quitadas', 'todas'] as Filtro[]).map((f) => (
                <button key={f} className={filtro === f ? 'ativa' : ''} onClick={() => setFiltro(f)}>
                  {f} ({contar(f)})
                </button>
              ))}
            </div>
          }
        >
          {visiveis.length === 0 ? (
            <p className="dica">Nada aqui neste mês.</p>
          ) : (
            <ListaCompras compras={visiveis} aoAbrir={setAberta} />
          )}
        </Cartao>

        <div className="coluna">
          <Cartao titulo="Quanto as parcelas tiram das próximas faturas" indice={3}>
            <GraficoProjecao projecao={d.projecao} mes={d.mes} legenda={legenda} />
            <LegendaCategorias legenda={legenda} />
            <p className="dica parc-nota">
              Conta só as compras que já apareceram em alguma fatura importada. Clique numa compra para ver as
              parcelas e mudar a categoria.
            </p>
          </Cartao>

          {d.restante_centavos > 0 && (
            <Cartao titulo="Para onde vai o que falta pagar" indice={4}>
              <PizzaRestante compras={d.compras} legenda={legenda} />
              <p className="dica parc-nota">
                As parcelas que ainda vão cair nas próximas faturas, somadas por categoria.
              </p>
            </Cartao>
          )}
        </div>
      </div>

      {compra && <DetalheCompra compra={compra} mes={d.mes} aoFechar={() => setAberta(null)} aoMudar={recarregar} />}
    </>
  )
}
