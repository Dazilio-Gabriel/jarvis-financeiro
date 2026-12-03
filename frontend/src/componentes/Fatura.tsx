import { useState } from 'react'
import { acertarFatura, type FaturaCartao, type FaturaMes } from '../api'
import { Cartao, Pill } from './Base'
import { fmtBRL, fmtDataCurta, fmtNum, lerValor, mesCurto, periodoFatura, rotuloMes } from '../util'

const SITUACAO = { aberta: 'aberta', fechada: 'fechada', futura: 'futura' } as const

/**
 * Caixa do topo do Dashboard com o valor exato da fatura: o que falta pagar, ja descontados os
 * pagamentos antecipados. E o numero do app do banco, diferente do "voce gastou", que nao cai
 * quando a fatura e paga.
 */
export function KpiFatura({ fatura, indice = 0 }: { fatura: FaturaMes; indice?: number }) {
  if (fatura.cartoes.length === 0) return null
  const total = fatura.cartoes.reduce((soma, f) => soma + f.valor_centavos, 0)
  const situacao = fatura.cartoes[0].situacao

  return (
    <div className="kpi destaque kpi-fatura surgir" style={{ '--i': indice } as React.CSSProperties}>
      <span className="kpi-rotulo">
        Fatura do cartão <Pill tom={situacao === 'aberta' ? 'aviso' : situacao === 'futura' ? '' : 'ok'}>{SITUACAO[situacao]}</Pill>
      </span>
      <strong className="kpi-valor">{fmtBRL(total)}</strong>
      <span className="kpi-nota">
        compras de {periodoFatura(fatura)} · vence {fmtDataCurta(fatura.vence_em)}
      </span>
    </div>
  )
}

/**
 * A fatura do cartao no mes, na mesma conta do app do banco:
 * saldo da anterior + compras - estornos - pagamentos.
 */
export default function CartaoFatura({
  fatura,
  aoAcertar,
  indice = 0,
}: {
  fatura: FaturaMes
  aoAcertar: () => void
  indice?: number
}) {
  return (
    <>
      {fatura.cartoes.map((f) => {
        const futura = f.situacao === 'futura'
        return (
          <Cartao
            key={f.conta}
            titulo={`Fatura de ${rotuloMes(`${fatura.mes}-01`)} · ${f.conta}`}
            indice={indice}
            className="cartao-fatura"
            extra={<Pill tom={f.situacao === 'aberta' ? 'aviso' : futura ? '' : 'ok'}>{SITUACAO[f.situacao]}</Pill>}
          >
            <div className="fatura">
              <div className="fatura-valor">
                <span className="rotulo fraco">{futura ? 'Já lançado nela' : 'Valor da fatura'}</span>
                <strong className="kpi-valor">{fmtBRL(f.valor_centavos)}</strong>
                <em>
                  compras de {periodoFatura(fatura)}
                  <br />
                  fecha {fmtDataCurta(fatura.fecha_em)} · vence {fmtDataCurta(fatura.vence_em)}
                </em>
              </div>
              <ul className="fatura-conta">
                {!futura && (
                  <li>
                    <span>Sobrou da fatura anterior</span>
                    <span className="num">{fmtBRL(f.saldo_anterior_centavos)}</span>
                  </li>
                )}
                <li>
                  <span>Compras</span>
                  <span className="num">+ {fmtBRL(f.compras_centavos)}</span>
                </li>
                {f.estornos_centavos > 0 && (
                  <li>
                    <span>Estornos</span>
                    <span className="num verde">− {fmtBRL(f.estornos_centavos)}</span>
                  </li>
                )}
                {f.pagamentos_centavos > 0 && (
                  <li>
                    <span>Pagamentos já feitos</span>
                    <span className="num verde">− {fmtBRL(f.pagamentos_centavos)}</span>
                  </li>
                )}
                <li className="fatura-total">
                  <span>{futura ? 'Total até agora' : 'Fatura'}</span>
                  <span className="num">{fmtBRL(f.valor_centavos)}</span>
                </li>
              </ul>
            </div>
            {futura ? (
              <p className="dica fatura-nota">Só parcelas e Pix agendados, por enquanto.</p>
            ) : (
              <Acerto cartao={f} mes={fatura.mes} aoAcertar={aoAcertar} />
            )}
          </Cartao>
        )
      })}
    </>
  )
}

/**
 * O site soma o que foi importado; o que o cartao ja devia antes do primeiro arquivo ele nao tem
 * como saber. Aqui a pessoa digita o valor do app e o site guarda a diferenca.
 */
function Acerto({ cartao, mes, aoAcertar }: { cartao: FaturaCartao; mes: string; aoAcertar: () => void }) {
  const [aberto, setAberto] = useState(false)
  const [texto, setTexto] = useState('')
  const [erro, setErro] = useState('')
  const [salvando, setSalvando] = useState(false)

  async function salvar(e: React.FormEvent) {
    e.preventDefault()
    const centavos = lerValor(texto)
    if (centavos === null) {
      setErro('digite o valor como aparece no app, por exemplo 3.776,13')
      return
    }
    setErro('')
    setSalvando(true)
    try {
      await acertarFatura(cartao.conta, mes, centavos)
      setAberto(false)
      setTexto('')
      aoAcertar()
    } catch (err: unknown) {
      setErro(err instanceof Error ? err.message : 'não foi possível salvar')
    } finally {
      setSalvando(false)
    }
  }

  return (
    <div className="fatura-nota">
      <p className="dica">
        Conta feita desde a fatura de {mesCurto(cartao.desde)}, a primeira importada
        {cartao.saldo_inicial_centavos !== 0 &&
          `, com ${fmtBRL(cartao.saldo_inicial_centavos)} que o cartão já trazia de antes`}
        . Depois de pagar ou comprar, importe de novo a fatura do mês: o arquivo substitui o que estava no site.{' '}
        {!aberto && (
          <button type="button" className="link" onClick={() => setAberto(true)}>
            O app mostra outro valor?
          </button>
        )}
      </p>
      {aberto && (
        <form className="fatura-acerto" onSubmit={salvar}>
          <label className="campo">
            <span>Valor desta fatura no app do banco</span>
            <input
              value={texto}
              onChange={(e) => setTexto(e.target.value)}
              placeholder={fmtNum(cartao.valor_centavos)}
              inputMode="decimal"
              autoFocus
            />
          </label>
          <button className="botao primario" disabled={salvando || !texto.trim()}>
            {salvando ? 'salvando…' : 'acertar'}
          </button>
          <button type="button" className="botao" disabled={salvando} onClick={() => setAberto(false)}>
            cancelar
          </button>
          {erro && <p className="entrar-erro">{erro}</p>}
          <p className="dica">
            O site guarda a diferença como saldo de antes da primeira fatura importada, e ela vale para todos os meses.
            Use só depois de importar a fatura atualizada: se faltar um pagamento no arquivo, a diferença é ele.
          </p>
        </form>
      )}
    </div>
  )
}
