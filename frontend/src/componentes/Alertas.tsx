import { useEffect, useState } from 'react'
import { NavLink } from 'react-router-dom'
import { buscarAlertas, type Alerta, type TipoAlerta } from '../api'
import { linkCategoria, mesAtual, resumoAlertas, useBusca } from '../util'
import { Cartao, Pill } from './Base'
import Icone from './Icone'

const ICONE: Record<TipoAlerta, string> = {
  orcamento_estourado: 'triangulo',
  orcamento_perto: 'medidor',
  categoria_acima_do_normal: 'tendencia',
  compra_atipica: 'lupa',
}

/** Avisos do mes no Dashboard. Sem alerta, o cartao nem aparece: tela limpa e o melhor "tudo certo". */
export function CartaoAlertas({ mes, visao, indice = 0 }: { mes: string; visao: string; indice?: number }) {
  const [alertas] = useBusca((s) => buscarAlertas(mes, s), [mes, visao])
  if (alertas.fase !== 'ok' || alertas.dados.alertas.length === 0) return null

  const lista = alertas.dados.alertas
  const graves = lista.some((a) => a.gravidade === 'alta')

  return (
    <Cartao
      titulo="Alertas do mês"
      indice={indice}
      className="alertas"
      extra={<Pill tom={graves ? 'alerta' : 'aviso'}>{resumoAlertas(lista)}</Pill>}
    >
      <ul className="alertas-lista">
        {lista.map((a, i) => (
          <li key={`${a.tipo}-${a.categoria_id}-${a.descricao ?? ''}-${i}`}>
            <ItemAlerta alerta={a} mes={mes} />
          </li>
        ))}
      </ul>
      <p className="dica alertas-nota">
        Regra fixa, sem IA: meta da categoria, média dos últimos 3 meses e compra muito acima do costume. As metas
        ficam em <NavLink to="/categorias">Categorias</NavLink>.
      </p>
    </Cartao>
  )
}

function ItemAlerta({ alerta, mes }: { alerta: Alerta; mes: string }) {
  return (
    <NavLink
      to={linkCategoria(alerta.categoria_id, mes)}
      className={`alerta-item ${alerta.gravidade}`}
      title={`ver as compras de ${alerta.categoria}`}
    >
      <span className="alerta-icone">
        <Icone nome={ICONE[alerta.tipo] ?? 'triangulo'} />
      </span>
      <span className="alerta-corpo">
        <strong>{alerta.titulo}</strong>
        <span>{alerta.texto}</span>
      </span>
    </NavLink>
  )
}

/** Sino do topo: os alertas do mes corrente, visiveis de qualquer tela. */
export function SinoAlertas() {
  // a visao (compra | fatura) muda o que conta no mes: o sino acompanha a escolha
  const [visao, setVisao] = useState(0)
  useEffect(() => {
    const mudou = () => setVisao((v) => v + 1)
    window.addEventListener('jarvis:visao-mes', mudou)
    return () => window.removeEventListener('jarvis:visao-mes', mudou)
  }, [])

  const [alertas] = useBusca((s) => buscarAlertas(mesAtual(), s), [visao])
  const lista = alertas.fase === 'ok' ? alertas.dados.alertas : []
  const graves = lista.some((a) => a.gravidade === 'alta')
  const rotulo = `${resumoAlertas(lista)} neste mês`

  return (
    <NavLink to="/dashboard" className="btn-icone sino" aria-label={rotulo} title={rotulo}>
      <Icone nome="sino" />
      {lista.length > 0 && <span className={graves ? 'sino-conta grave' : 'sino-conta'}>{lista.length}</span>}
    </NavLink>
  )
}
