import { useEffect, useRef, useState } from 'react'
import type { Alerta, CompraParcelada } from './api'

const brl = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })
const num = new Intl.NumberFormat('pt-BR', { minimumFractionDigits: 2 })

export const fmtBRL = (centavos: number) => brl.format(centavos / 100)

const curtoMil = new Intl.NumberFormat('pt-BR', {
  style: 'currency',
  currency: 'BRL',
  notation: 'compact',
  maximumFractionDigits: 1,
})
const curtoInteiro = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL', maximumFractionDigits: 0 })
/** R$ 1,4 mil / R$ 812: rotulo de grafico com muitas colunas */
export const fmtCurto = (centavos: number) =>
  (Math.abs(centavos) >= 100000 ? curtoMil : curtoInteiro).format(centavos / 100)
export const fmtNum = (centavos: number) => num.format(centavos / 100)

export const fmtData = (iso: string) => {
  const [a, m, d] = iso.split('-')
  return `${d}/${m}/${a}`
}

export const fmtDataCurta = (iso: string) => {
  const [, m, d] = iso.split('-')
  return `${d}/${m}`
}

/** Primeiro e ultimo dia do mes corrente, em ISO. */
export function mesCorrente() {
  const hoje = new Date()
  const iso = (d: Date) => d.toISOString().slice(0, 10)
  return {
    de: iso(new Date(hoje.getFullYear(), hoje.getMonth(), 1)),
    ate: iso(new Date(hoje.getFullYear(), hoje.getMonth() + 1, 0)),
  }
}

export const NOMES_MES = [
  'janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho',
  'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro',
]

/** "2026-11" -> "nov/26" */
export function mesCurto(mes: string) {
  const [a, m] = mes.split('-')
  return `${NOMES_MES[Number(m) - 1].slice(0, 3)}/${a.slice(2)}`
}

export function rotuloMes(iso: string) {
  const [ano, mes] = iso.split('-')
  return `${NOMES_MES[Number(mes) - 1]} de ${ano}`
}

/**
 * Anima um numero de 0 ate o alvo.
 * requestAnimationFrame em vez de setInterval: acompanha o refresh da tela e
 * pausa sozinho quando a aba fica em segundo plano.
 */
export function useContador(alvo: number, duracao = 900) {
  const [valor, setValor] = useState(0)
  const anterior = useRef(0)

  useEffect(() => {
    const inicio = performance.now()
    const partida = anterior.current
    let frame = 0

    const passo = (agora: number) => {
      const t = Math.min((agora - inicio) / duracao, 1)
      // easing: rapido no comeco, freando no fim
      const suave = 1 - Math.pow(1 - t, 3)
      setValor(Math.round(partida + (alvo - partida) * suave))
      if (t < 1) frame = requestAnimationFrame(passo)
      else anterior.current = alvo
    }

    frame = requestAnimationFrame(passo)
    return () => cancelAnimationFrame(frame)
  }, [alvo, duracao])

  return valor
}

/** Estado de carregamento de uma chamada a API. */
export type Estado<T> =
  | { fase: 'carregando' }
  | { fase: 'ok'; dados: T }
  | { fase: 'erro'; mensagem: string }

/** Roda a busca na montagem e cancela se o componente sair antes da resposta. */
export function useBusca<T>(
  buscar: (sinal: AbortSignal) => Promise<T>,
  deps: unknown[] = [],
): [Estado<T>, () => void] {
  const [estado, setEstado] = useState<Estado<T>>({ fase: 'carregando' })
  const [gatilho, setGatilho] = useState(0)

  useEffect(() => {
    const controle = new AbortController()
    let vivo = true

    buscar(controle.signal)
      .then((dados) => vivo && setEstado({ fase: 'ok', dados }))
      .catch((e: unknown) => {
        if (e instanceof DOMException && e.name === 'AbortError') return
        if (vivo) {
          setEstado({
            fase: 'erro',
            mensagem: e instanceof Error ? e.message : 'erro desconhecido',
          })
        }
      })

    return () => {
      vivo = false
      controle.abort()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, gatilho])

  return [estado, () => setGatilho((g) => g + 1)]
}

/** Mes no formato AAAA-MM. */
export function mesAtual() {
  const hoje = new Date()
  return `${hoje.getFullYear()}-${String(hoje.getMonth() + 1).padStart(2, '0')}`
}

/** Dia em que o cartao fecha (Nubank com vencimento no dia 15). O servidor usa o mesmo numero. */
export const DIA_FECHAMENTO = 8

/**
 * AAAA-MM da fatura que recebe as compras de hoje: ate o dia 7 e a do proprio mes; do dia 8 em
 * diante, a do mes seguinte. E o "mes atual" de quem acompanha o cartao pela fatura.
 */
export function mesFaturaAberta(hoje = new Date()) {
  const mes = `${hoje.getFullYear()}-${String(hoje.getMonth() + 1).padStart(2, '0')}`
  return hoje.getDate() >= DIA_FECHAMENTO ? somarMes(mes, 1) : mes
}

/** "08/11 a 07/12": o periodo de compras de uma fatura, a partir das datas ISO que a API manda. */
export const periodoFatura = (f: { periodo_de: string; periodo_ate: string }) =>
  `${fmtDataCurta(f.periodo_de)} a ${fmtDataCurta(f.periodo_ate)}`

/** Soma (ou subtrai) meses a um AAAA-MM. */
export function somarMes(mes: string, n: number) {
  const [a, m] = mes.split('-').map(Number)
  const d = new Date(a, m - 1 + n, 1)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

/** Primeiro e ultimo dia de um AAAA-MM, em ISO: o backend trata como mes de referencia. */
export function limitesMes(mes: string) {
  const [a, m] = mes.split('-').map(Number)
  const fim = new Date(a, m, 0).getDate()
  return { de: `${mes}-01`, ate: `${mes}-${String(fim).padStart(2, '0')}` }
}

/** "Nubank_2026-11-15.csv" -> "2026-11": o Nubank poe o vencimento da fatura no nome. */
export function mesDoArquivo(nome: string) {
  const m = /(\d{4})-(\d{2})-\d{2}/.exec(nome)
  return m ? `${m[1]}-${m[2]}` : ''
}

/** Link para as transacoes de uma categoria num mes (categoria null = "Sem categoria"). */
export function linkCategoria(categoriaID: number | null, mes: string) {
  return `/transacoes?categoria=${categoriaID ?? 'sem'}&mes=${mes}`
}

const moedas: Record<string, Intl.NumberFormat> = {}

/** Valor em centavos na moeda certa: R$ 1.234,56 · US$ 1.234,56 · € 1.234,56 */
export function fmtMoeda(centavos: number, moeda: string) {
  moedas[moeda] ??= new Intl.NumberFormat('pt-BR', { style: 'currency', currency: moeda })
  return moedas[moeda].format(centavos / 100)
}

/** "1.234,56" ou "1234.5" -> 123456 centavos; null se nao for numero */
export function lerValor(texto: string): number | null {
  const limpo = texto.replace(/[^\d,.-]/g, '')
  const normal = limpo.includes(',') ? limpo.replace(/\./g, '').replace(',', '.') : limpo
  const n = Math.round(parseFloat(normal) * 100)
  return Number.isNaN(n) ? null : n
}

/** "1 alerta" / "3 alertas, 2 graves": o texto do sino e do cabecalho do cartao. */
export function resumoAlertas(alertas: Pick<Alerta, 'gravidade'>[]) {
  if (alertas.length === 0) return 'nenhum alerta'
  const graves = alertas.filter((a) => a.gravidade === 'alta').length
  const total = alertas.length === 1 ? '1 alerta' : `${alertas.length} alertas`
  if (graves === 0) return total
  return `${total}, ${graves === 1 ? '1 grave' : `${graves} graves`}`
}

/** Ativas primeiro (a que mais pesa na fatura em cima), depois as que ainda vao comecar e as quitadas. */
export function ordenarCompras(compras: CompraParcelada[]) {
  const peso = { ativa: 0, futura: 1, quitada: 2, cancelada: 3 }
  return [...compras].sort(
    (a, b) =>
      peso[a.situacao] - peso[b.situacao] ||
      b.no_mes_centavos - a.no_mes_centavos ||
      b.restante_centavos - a.restante_centavos,
  )
}
