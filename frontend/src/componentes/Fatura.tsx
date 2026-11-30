import { buscarFatura } from '../api'
import { Cartao, Pill } from './Base'
import { fmtBRL, mesCurto, rotuloMes, useBusca } from '../util'

const SITUACAO = { aberta: 'aberta', fechada: 'fechada', futura: 'futura' } as const

/**
 * A fatura do cartao no mes, na mesma conta do app do banco:
 * saldo da anterior + compras - estornos - pagamentos.
 */
export default function CartaoFatura({ mes, indice = 0 }: { mes: string; indice?: number }) {
  const [estado] = useBusca((s) => buscarFatura(mes, s), [mes])
  if (estado.fase !== 'ok') return null

  return (
    <>
      {estado.dados.cartoes.map((f) => {
        const futura = f.situacao === 'futura'
        return (
          <Cartao
            key={f.conta}
            titulo={`Fatura de ${rotuloMes(`${mes}-01`)} · ${f.conta}`}
            indice={indice}
            className="cartao-fatura"
            extra={<Pill tom={f.situacao === 'aberta' ? 'aviso' : futura ? '' : 'ok'}>{SITUACAO[f.situacao]}</Pill>}
          >
            <div className="fatura">
              <div className="fatura-valor">
                <span className="rotulo fraco">{futura ? 'Já lançado nela' : 'Valor da fatura'}</span>
                <strong className="kpi-valor">{fmtBRL(f.valor_centavos)}</strong>
                <em>
                  {futura
                    ? 'só parcelas e Pix agendados, por enquanto'
                    : f.situacao === 'aberta'
                      ? 'o que o app mostra hoje'
                      : 'o total da fatura no app'}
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
            {!futura && (
              <p className="dica fatura-nota">
                Conta feita desde a fatura de {mesCurto(f.desde)}, a primeira importada. Se não bater com o app,
                importe de novo a fatura do mês: o arquivo substitui o que estava no site.
              </p>
            )}
          </Cartao>
        )
      })}
    </>
  )
}
