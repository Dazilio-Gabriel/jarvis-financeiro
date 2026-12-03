import { describe, expect, it } from 'vitest'
import { corDoTema, type CompraParcelada } from './api'
import {
  fmtBRL,
  fmtCurto,
  fmtData,
  fmtDataCurta,
  corNeutra,
  fmtMoeda,
  legendaCategorias,
  lerValor,
  naLegenda,
  limitesMes,
  linkCategoria,
  mesCurto,
  mesDoArquivo,
  mesFaturaAberta,
  ordenarCompras,
  periodoFatura,
  resumoAlertas,
  rotuloMes,
  somarMes,
} from './util'

// o Intl separa "R$" do numero com espaco nao-quebravel; na comparacao vira espaco comum
const limpo = (texto: string) => texto.replace(/\s/g, ' ')

describe('dinheiro', () => {
  it('formata centavos em reais, sem passar por float na tela', () => {
    expect(limpo(fmtBRL(123456))).toBe('R$ 1.234,56')
    expect(limpo(fmtBRL(5))).toBe('R$ 0,05')
    expect(limpo(fmtBRL(0))).toBe('R$ 0,00')
    // a posicao do sinal de menos muda entre versoes do ICU: confere o sinal e o valor
    expect(fmtBRL(-4590)).toMatch(/^-/)
    expect(fmtBRL(-4590)).toContain('45,90')
  })

  // nos rotulos compactos e nas outras moedas o texto exato depende do ICU do Node:
  // os testes conferem o que importa para quem le (numero, unidade e simbolo)
  it('encurta o rotulo de grafico so a partir de mil reais', () => {
    expect(fmtCurto(140000)).toMatch(/1,4\smil/)
    expect(limpo(fmtCurto(81200))).toBe('R$ 812')
    expect(fmtCurto(99999)).not.toContain('mil')
  })

  it('formata dolar e euro com o simbolo certo', () => {
    expect(fmtMoeda(123456, 'USD')).toMatch(/\$\s?1\.234,56/)
    expect(fmtMoeda(123456, 'EUR')).toMatch(/€\s?1\.234,56/)
    expect(limpo(fmtMoeda(123456, 'BRL'))).toBe('R$ 1.234,56')
  })

  it('le o valor digitado nos dois formatos e devolve centavos inteiros', () => {
    expect(lerValor('1.234,56')).toBe(123456)
    expect(lerValor('R$ 45,90')).toBe(4590)
    expect(lerValor('1234.5')).toBe(123450)
    expect(lerValor('-12,30')).toBe(-1230)
    // 0.29 * 100 da 28.999999999999996: sem arredondar viraria 28 centavos
    expect(lerValor('0,29')).toBe(29)
    expect(lerValor('abc')).toBeNull()
    expect(lerValor('')).toBeNull()
  })
})

describe('datas e meses', () => {
  it('mostra a data ISO no formato brasileiro', () => {
    expect(fmtData('2026-11-05')).toBe('05/11/2026')
    expect(fmtDataCurta('2026-11-05')).toBe('05/11')
  })

  it('nomeia o mes', () => {
    expect(mesCurto('2026-11')).toBe('nov/26')
    expect(rotuloMes('2026-03-01')).toBe('março de 2026')
  })

  it('soma e subtrai meses atravessando o ano', () => {
    expect(somarMes('2026-12', 1)).toBe('2027-01')
    expect(somarMes('2026-01', -1)).toBe('2025-12')
    expect(somarMes('2026-03', -14)).toBe('2025-01')
    expect(somarMes('2026-07', 0)).toBe('2026-07')
  })

  it('acha o ultimo dia do mes, inclusive em ano bissexto', () => {
    expect(limitesMes('2026-02')).toEqual({ de: '2026-02-01', ate: '2026-02-28' })
    expect(limitesMes('2028-02')).toEqual({ de: '2028-02-01', ate: '2028-02-29' })
    expect(limitesMes('2026-12')).toEqual({ de: '2026-12-01', ate: '2026-12-31' })
    expect(limitesMes('2026-04').ate).toBe('2026-04-30')
  })

  it('acha a fatura aberta: ate o dia 7 e a do mes, do dia 8 em diante a do mes seguinte', () => {
    expect(mesFaturaAberta(new Date(2026, 11, 3))).toBe('2026-12')
    expect(mesFaturaAberta(new Date(2026, 11, 7))).toBe('2026-12')
    expect(mesFaturaAberta(new Date(2026, 11, 8))).toBe('2027-01')
    expect(mesFaturaAberta(new Date(2026, 11, 31))).toBe('2027-01')
    expect(mesFaturaAberta(new Date(2027, 0, 1))).toBe('2027-01')
  })

  it('escreve o periodo de compras da fatura', () => {
    expect(periodoFatura({ periodo_de: '2026-11-08', periodo_ate: '2026-12-07' })).toBe('08/11 a 07/12')
  })

  it('tira o mes da fatura do nome do arquivo do Nubank', () => {
    expect(mesDoArquivo('Nubank_2026-11-15.csv')).toBe('2026-11')
    expect(mesDoArquivo('extrato.csv')).toBe('')
  })
})

describe('links e cores', () => {
  it('monta o link das transacoes da categoria; sem categoria vira "sem"', () => {
    expect(linkCategoria(7, '2026-10')).toBe('/transacoes?categoria=7&mes=2026-10')
    expect(linkCategoria(null, '2026-10')).toBe('/transacoes?categoria=sem&mes=2026-10')
  })

  it('troca a cor gravada no banco pela variavel do tema; cor fora da paleta passa como veio', () => {
    expect(corDoTema('#2a78d6')).toBe('var(--cat-1)')
    expect(corDoTema('#E2552D')).toBe('var(--cat-2)')
    expect(corDoTema('#123456')).toBe('#123456')
  })
})

describe('compras parceladas', () => {
  const compra = (id: number, situacao: CompraParcelada['situacao'], noMes: number, restante = 0) =>
    ({ id, situacao, no_mes_centavos: noMes, restante_centavos: restante }) as CompraParcelada

  it('poe as ativas primeiro, a que mais pesa na fatura em cima', () => {
    const compras = [
      compra(1, 'quitada', 0),
      compra(2, 'ativa', 5000),
      compra(3, 'futura', 0, 90000),
      compra(4, 'ativa', 30000),
      compra(5, 'cancelada', 0),
    ]
    expect(ordenarCompras(compras).map((c) => c.id)).toEqual([4, 2, 3, 1, 5])
  })

  it('desempata pelo que ainda falta pagar e nao mexe na lista original', () => {
    const compras = [compra(1, 'ativa', 1000, 2000), compra(2, 'ativa', 1000, 9000)]
    expect(ordenarCompras(compras).map((c) => c.id)).toEqual([2, 1])
    expect(compras.map((c) => c.id)).toEqual([1, 2])
  })
})

describe('legenda de categorias (grafico e pizza das parceladas)', () => {
  const f = (nome: string, cor: string, valor: number) => ({ nome, cor, valor })
  const meses = [
    [f('Jogos', 'var(--cat-1)', 90000), f('Lazer', 'var(--cat-4)', 20000), f('Outros', 'var(--cat-outros)', 5000)],
    [f('Jogos', 'var(--cat-1)', 90000), f('Moradia', 'var(--cat-2)', 9966), f('IPTU', 'var(--cat-7)', 3000)],
    [f('Divida', 'var(--cat-3)', 21785), f('Saude', 'var(--cat-10)', 1000), f('Sem categoria', 'var(--cat-sem)', 700)],
  ]

  it('pega as que mais pesam, do maior para o menor, e junta o resto e as cinzas em Outras', () => {
    const legenda = legendaCategorias(meses.flat(), 4)
    expect(legenda.map((x) => x.nome)).toEqual(['Jogos', 'Divida', 'Lazer', 'Moradia', 'Outras'])
    // Outras = IPTU + Saude + Outros + Sem categoria
    expect(legenda[4]).toEqual({ nome: 'Outras', cor: 'var(--cat-outros)', valor: 3000 + 1000 + 5000 + 700 })
    expect(legenda[0].valor).toBe(180000)
  })

  it('sem resto, nao inventa a fatia Outras', () => {
    expect(legendaCategorias([f('Jogos', 'var(--cat-1)', 100)]).map((x) => x.nome)).toEqual(['Jogos'])
    expect(legendaCategorias([])).toEqual([])
  })

  it('arruma cada mes na ordem da legenda, com as mesmas cores, e soma o que sobra em Outras', () => {
    const legenda = legendaCategorias(meses.flat(), 4)
    expect(naLegenda(meses[1], legenda)).toEqual([
      f('Jogos', 'var(--cat-1)', 90000),
      f('Moradia', 'var(--cat-2)', 9966),
      f('Outras', 'var(--cat-outros)', 3000),
    ])
    // categoria ausente no mes nao vira segmento de valor zero
    expect(naLegenda(meses[2], legenda).map((x) => x.nome)).toEqual(['Divida', 'Outras'])
  })

  it('reconhece as cores cinza', () => {
    expect(corNeutra('var(--cat-outros)')).toBe(true)
    expect(corNeutra('var(--cat-sem)')).toBe(true)
    expect(corNeutra('var(--cat-1)')).toBe(false)
    expect(corNeutra('var(--cat-10)')).toBe(false)
  })
})

describe('alertas', () => {
  it('resume a lista para o sino e para o cartao', () => {
    expect(resumoAlertas([])).toBe('nenhum alerta')
    expect(resumoAlertas([{ gravidade: 'media' }])).toBe('1 alerta')
    expect(resumoAlertas([{ gravidade: 'alta' }])).toBe('1 alerta, 1 grave')
    expect(resumoAlertas([{ gravidade: 'alta' }, { gravidade: 'media' }, { gravidade: 'alta' }])).toBe(
      '3 alertas, 2 graves',
    )
    expect(resumoAlertas([{ gravidade: 'media' }, { gravidade: 'media' }])).toBe('2 alertas')
  })
})
