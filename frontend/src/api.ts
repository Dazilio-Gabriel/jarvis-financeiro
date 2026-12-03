// Tudo que fala com o backend Go passa por aqui.

export type Saude = { status: string; banco: string }

export type Categoria = {
  id: number
  nome: string
  cor: string
  orcamento_centavos: number | null
}

export type Transacao = {
  id: number
  data: string
  descricao: string
  valor_centavos: number
  tipo: 'debito' | 'credito'
  categoria_id: number | null
  conta: string
  pessoa: string
  fonte: string
  natureza?: '' | 'pagamento' | 'estorno' // pagamento de fatura nao e gasto nem renda; estorno abate gasto
}

export type ResumoCategoria = {
  categoria_id: number | null
  nome: string
  cor: string
  total_centavos: number
  orcamento_centavos: number | null
  quantidade: number
}

export type Resumo = {
  de: string
  ate: string
  entradas_centavos: number
  saidas_centavos: number
  saldo_centavos: number
  transacoes: number
  por_categoria: ResumoCategoria[]
}

export type Mes = { mes: string; total_centavos: number; quantidade: number }

export type Regra = {
  id: number
  padrao: string
  categoria_id: number
  prioridade: number
}

export type Importacao = {
  id: number
  arquivo: string
  fonte: string
  conta: string
  total_linhas: number
  importadas: number
  duplicadas: number
  com_erro: number
  criado_em: string
}

export type ResultadoImport = {
  previa?: boolean
  arquivo: string
  formato: 'csv' | 'xlsx' | 'ofx'
  banco: string // vazio quando o layout e generico
  layout: string // "Inter · extrato da conta"
  conta: string // a informada ou a que veio do banco reconhecido
  tipo: string
  mes_fatura?: string
  total_linhas: number
  importadas?: number
  duplicadas?: number
  removidas?: number
  validas?: number
  /** fatura que ja estava no site: o arquivo vira a fatura do mes (o que sobra sai) */
  conciliacao?: { iguais: number; novas: number; sobram: Transacao[] }
  com_erro: number
  categorizadas: number
  erros: string[]
  transacoes?: Transacao[]
}

export class ErroAPI extends Error {
  readonly status: number

  constructor(status: number, mensagem: string) {
    super(mensagem)
    this.name = 'ErroAPI'
    this.status = status
  }
}

// fetch NAO lanca erro em 404 ou 500 — sem o if abaixo, resposta de erro
// seguiria adiante como se fosse dado valido
export type VisaoMes = 'compra' | 'fatura'

/** "compra": o mes e o da compra; "fatura": o mes em que a fatura e paga. Fica no navegador. */
export function visaoMes(): VisaoMes {
  try {
    return localStorage.getItem('jarvis:visao-mes') === 'fatura' ? 'fatura' : 'compra'
  } catch {
    return 'compra'
  }
}

export function definirVisaoMes(v: VisaoMes) {
  try {
    localStorage.setItem('jarvis:visao-mes', v)
  } catch {
    // navegador sem storage: a escolha vale so ate recarregar
  }
  window.dispatchEvent(new Event('jarvis:visao-mes'))
}

async function pedir<T>(caminho: string, init?: RequestInit): Promise<T> {
  const res = await fetch(caminho, {
    ...init,
    headers: { Accept: 'application/json', 'X-Visao-Mes': visaoMes(), ...(init?.headers ?? {}) },
  })

  // sessao expirou ou nao existe: o App escuta e volta para a tela de login
  if (res.status === 401 && !caminho.startsWith('/api/auth/')) {
    window.dispatchEvent(new Event('jarvis:sessao-expirou'))
  }

  if (!res.ok) {
    let detalhe = `${res.status}`
    try {
      const corpo = (await res.json()) as { erro?: string }
      if (corpo.erro) detalhe = corpo.erro
    } catch {
      // resposta sem JSON: fica so o status
    }
    throw new ErroAPI(res.status, detalhe)
  }

  return (await res.json()) as T
}

export const buscarSaude = (sinal?: AbortSignal) => pedir<Saude>('/api/saude', { signal: sinal })

// A cor de categoria chega como o hex da paleta no tema claro (o que o banco grava) e vira a
// variavel CSS do slot, que tem tom proprio no tema escuro. Cor fora da paleta passa como veio.
const SLOT_DA_COR: Record<string, string> = {
  '#2a78d6': 'var(--cat-1)',
  '#e2552d': 'var(--cat-2)',
  '#1baf7a': 'var(--cat-3)',
  '#eda100': 'var(--cat-4)',
  '#e87ba4': 'var(--cat-5)',
  '#008300': 'var(--cat-6)',
  '#6250d6': 'var(--cat-7)',
  '#0f9bb0': 'var(--cat-8)',
  '#b36b3a': 'var(--cat-9)',
  '#c05ab0': 'var(--cat-10)',
  '#6d8f1c': 'var(--cat-11)',
  '#e34948': 'var(--cat-12)',
  '#a1978f': 'var(--cat-outros)',
  '#7d8b98': 'var(--cat-entrada)',
  '#c9c1b9': 'var(--cat-sem)',
}

export const corDoTema = (hex: string) => SLOT_DA_COR[hex.toLowerCase()] ?? hex

/** Troca todo campo "cor" da resposta (em qualquer nivel) pela variavel do tema. */
function comCoresDoTema<T>(valor: T): T {
  if (Array.isArray(valor)) return valor.map(comCoresDoTema) as T
  if (valor && typeof valor === 'object') {
    return Object.fromEntries(
      Object.entries(valor).map(([k, v]) => [k, k === 'cor' && typeof v === 'string' ? corDoTema(v) : comCoresDoTema(v)]),
    ) as T
  }
  return valor
}

export const buscarResumo = (sinal?: AbortSignal, de?: string, ate?: string) => {
  const q = new URLSearchParams()
  if (de) q.set('de', de)
  if (ate) q.set('ate', ate)
  const sufixo = q.toString() ? `?${q}` : ''
  return pedir<Resumo>(`/api/resumo${sufixo}`, { signal: sinal }).then(comCoresDoTema)
}

export const buscarEvolucao = (sinal?: AbortSignal, meses = 6) =>
  pedir<{ meses: Mes[] }>(`/api/evolucao?meses=${meses}`, { signal: sinal })

export const buscarCategorias = (sinal?: AbortSignal) =>
  pedir<{ categorias: Categoria[] }>('/api/categorias', { signal: sinal }).then(comCoresDoTema)

export type FiltroTransacoes = {
  de?: string
  ate?: string
  categoria?: number
  sem_categoria?: number
  busca?: string
  tipo?: string
  limite?: number
  offset?: number
}

export const buscarTransacoes = (filtro: FiltroTransacoes = {}, sinal?: AbortSignal) => {
  const q = new URLSearchParams()
  for (const [chave, valor] of Object.entries(filtro)) {
    if (valor !== undefined && valor !== '' && valor !== null) q.set(chave, String(valor))
  }
  const sufixo = q.toString() ? `?${q}` : ''
  return pedir<{ transacoes: Transacao[]; total: number }>(`/api/transacoes${sufixo}`, {
    signal: sinal,
  })
}

export const buscarRegras = (sinal?: AbortSignal) =>
  pedir<{ regras: Regra[] }>('/api/regras', { signal: sinal })

export const criarRegra = (padrao: string, categoria_id: number, prioridade = 10) =>
  pedir<Regra>('/api/regras', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ padrao, categoria_id, prioridade }),
  })

export const salvarOrcamento = (id: number, orcamento_centavos: number | null) =>
  pedir<{ ok: boolean }>(`/api/categorias/${id}/orcamento`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ orcamento_centavos }),
  })

export const categorizar = (id: number, categoria_id: number | null) =>
  pedir<{ ok: boolean }>(`/api/transacoes/${id}/categoria`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ categoria_id }),
  })

export const buscarImportacoes = (sinal?: AbortSignal) =>
  pedir<{ importacoes: Importacao[] }>('/api/importacoes', { signal: sinal })

export const importarCSV = (
  arquivo: File,
  opcoes: { conta?: string; pessoa?: string; tipo?: string; prever?: boolean; mesFatura?: string },
) => {
  const form = new FormData()
  form.append('arquivo', arquivo)
  if (opcoes.conta) form.append('conta', opcoes.conta)
  if (opcoes.pessoa) form.append('pessoa', opcoes.pessoa)
  if (opcoes.tipo) form.append('tipo', opcoes.tipo)
  if (opcoes.prever) form.append('prever', '1')
  if (opcoes.mesFatura) form.append('mes_fatura', opcoes.mesFatura)

  // sem Content-Type: o browser precisa gerar o boundary do multipart sozinho
  return pedir<ResultadoImport>('/api/importar', { method: 'POST', body: form })
}

export type Turno = { papel: 'usuario' | 'assistente'; conteudo: string }

export type RespostaChat = {
  resposta: string
  ferramentas: string[]
  acoes?: Proposta[]
  tokens: number
  ms: number
}

export const perguntar = (pergunta: string, historico: Turno[]) =>
  pedir<RespostaChat>('/api/chat', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ pergunta, historico }),
  })

export type Estatisticas = {
  mes: string
  saidas_centavos: number
  entradas_centavos: number
  saidas_mes_anterior: number
  transacoes: number
  categorias: {
    categoria_id: number | null
    nome: string
    cor: string
    total_centavos: number
    quantidade: number
    ticket_medio_centavos: number
    mes_anterior_centavos: number
    orcamento_centavos: number | null
  }[]
  estabelecimentos: { nome: string; categoria: string; cor: string; total_centavos: number; quantidade: number }[]
  evolucao: { mes: string; total_centavos: number; categorias: { nome: string; cor: string; total_centavos: number }[] }[]
}

export const buscarEstatisticas = (mes: string, sinal?: AbortSignal) =>
  pedir<Estatisticas>(`/api/estatisticas?mes=${mes}`, { signal: sinal }).then(comCoresDoTema)

export type TipoAlerta = 'orcamento_estourado' | 'orcamento_perto' | 'categoria_acima_do_normal' | 'compra_atipica'

/** Aviso do mes, calculado no servidor por regra fixa (sem IA). valor e o gasto que disparou;
 *  referencia, aquilo com que foi comparado (meta, media dos meses anteriores ou mediana). */
export type Alerta = {
  tipo: TipoAlerta
  gravidade: 'alta' | 'media'
  categoria_id: number | null
  categoria: string
  titulo: string
  texto: string
  valor_centavos: number
  referencia_centavos: number
  descricao?: string // so na compra atipica
  data?: string
}

export const buscarAlertas = (mes: string, sinal?: AbortSignal) =>
  pedir<{ mes: string; alertas: Alerta[] }>(`/api/alertas?mes=${mes}`, { signal: sinal })

/** Uma linha de fatura de uma compra parcelada. */
export type ParcelaImportada = {
  id: number
  numero: number
  mes: string // AAAA-MM da fatura
  data: string
  valor_centavos: number
  descricao: string
}

/** Todas as parcelas de uma compra juntas. numero, pagas, no_mes e restante sao do mes pedido. */
export type CompraParcelada = {
  id: number
  estabelecimento: string
  descricao: string
  categoria_id: number | null
  categoria: string
  cor: string
  total: number
  valor_centavos: number // uma parcela
  copias: number // >1: a mesma parcela aparece repetida na fatura
  inicio: string
  termina: string
  numero: number // parcela que cai na fatura do mes (<1 ainda nao comecou, >total ja acabou)
  pagas: number
  no_mes_centavos: number
  restante_centavos: number
  valor_total_centavos: number
  situacao: 'ativa' | 'futura' | 'quitada' | 'cancelada'
  cancelada: string // AAAA-MM do estorno da compra inteira; "" = nao foi cancelada
  parcelas: ParcelaImportada[]
}

export type Parceladas = {
  mes: string
  compras: CompraParcelada[]
  no_mes_centavos: number
  restante_centavos: number
  ativas: number
  repetidas: number
  projecao: { mes: string; total_centavos: number; categorias: { nome: string; cor: string; total_centavos: number }[] }[]
}

export const buscarParceladas = (mes: string, sinal?: AbortSignal) =>
  pedir<Parceladas>(`/api/parcelas?mes=${mes}`, { signal: sinal }).then(comCoresDoTema)

/** A fatura de cada cartao no mes, na conta do app do banco. */
export type FaturaCartao = {
  conta: string
  saldo_anterior_centavos: number // ja inclui o saldo inicial
  saldo_inicial_centavos: number // o que o cartao devia antes da primeira fatura importada
  compras_centavos: number
  estornos_centavos: number
  pagamentos_centavos: number
  valor_centavos: number
  desde: string // primeira fatura importada
  situacao: 'fechada' | 'aberta' | 'futura' // futura ainda nao abriu: sem saldo anterior
}

/** A fatura que vence no mes: o que foi comprado de periodo_de a periodo_ate (do dia 8 ao dia 7). */
export type FaturaMes = {
  mes: string
  periodo_de: string
  periodo_ate: string
  fecha_em: string
  vence_em: string
  fatura_aberta: string // AAAA-MM da fatura que recebe as compras de hoje
  cartoes: FaturaCartao[]
}

export const buscarFatura = (mes: string, sinal?: AbortSignal) =>
  pedir<FaturaMes>(`/api/fatura?mes=${mes}`, { signal: sinal })

/** Informa o valor da fatura que aparece no app do banco; o site guarda a diferenca e passa a bater. */
export const acertarFatura = (conta: string, mes: string, valor_centavos: number) =>
  pedir<FaturaMes>('/api/fatura', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ conta, mes, valor_centavos }),
  })

/** Muda a categoria de todas as parcelas da compra (as proximas faturas herdam). */
export const categorizarCompra = (id: number, categoria_id: number | null) =>
  pedir<{ parcelas: number }>(`/api/parcelas/${id}/categoria`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ categoria_id }),
  })

/** Apaga as parcelas repetidas da compra; reimportar a fatura nao traz de volta. */
export const apagarRepetidas = (id: number) =>
  pedir<{ removidas: number }>(`/api/parcelas/${id}/repetidas`, { method: 'DELETE' })

export type Usuario = {
  id: number
  nome: string
  email: string
  familia: string
  convite?: string
  admin?: boolean
  consentiu_em?: string // quando aceitou o aviso de privacidade; ausente em conta antiga
  tem_senha: boolean // false = conta criada pelo Google
}

export type Familia = {
  nome: string
  convite: string
  membros: { id: number; nome: string; email: string }[]
}

const postarJSON = <T,>(caminho: string, corpo: unknown) =>
  pedir<T>(caminho, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(corpo),
  })

export const buscarEu = (sinal?: AbortSignal) => pedir<Usuario>('/api/auth/eu', { signal: sinal })

export const entrar = (email: string, senha: string) => postarJSON<Usuario>('/api/auth/login', { email, senha })

/** aceite: a pessoa marcou que leu o aviso de privacidade; sem ele o servidor recusa o cadastro. */
export const cadastrar = (dados: { nome: string; email: string; senha: string; convite?: string; aceite: boolean }) =>
  postarJSON<Usuario>('/api/auth/cadastro', dados)

/** Link do arquivo com tudo o que o sistema guarda da familia (download direto pelo navegador). */
export const URL_EXPORTAR_DADOS = '/api/conta/exportar'

/** Apaga a conta e, se era a ultima pessoa da familia, todos os dados. Conta com senha confirma
 *  com a senha; conta do Google, digitando o proprio e-mail. */
export const apagarConta = (confirma: { senha?: string; confirmacao?: string }) =>
  pedir<{ ok: boolean; familia_apagada: boolean }>('/api/conta', {
    method: 'DELETE',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(confirma),
  })

export const sair = () => postarJSON<{ ok: boolean }>('/api/auth/sair', {})

export const buscarFamilia = (sinal?: AbortSignal) => pedir<Familia>('/api/familia', { signal: sinal })

export const consultarConvite = (codigo: string, sinal?: AbortSignal) =>
  pedir<{ familia: string }>(`/api/convite/${encodeURIComponent(codigo)}`, { signal: sinal })

export const gerarNovoConvite = () => postarJSON<{ convite: string }>('/api/familia/convite', {})

export const buscarConfigAuth = (sinal?: AbortSignal) =>
  pedir<{ google: boolean; email: boolean }>('/api/auth/config', { signal: sinal })

/** Manda o link de nova senha. A resposta e a mesma exista ou nao a conta. */
export const esqueciSenha = (email: string) => postarJSON<{ ok: boolean }>('/api/auth/esqueci', { email })

/** Troca a senha com o token do link; ja devolve o usuario logado. */
export const redefinirSenha = (token: string, senha: string) =>
  postarJSON<Usuario>('/api/auth/redefinir', { token, senha })

export type PontoDia = { dia: string; valor: number }

export type PainelAdmin = {
  usuarios: number
  familias: number
  com_google: number
  novos_7: number
  novos_30: number
  ativos_7: number
  transacoes: number
  importacoes_30: number
  perguntas_hoje: number
  tokens_hoje: number
  perguntas_30: number
  tokens_30: number
  cadastros_por_dia: PontoDia[]
  perguntas_por_dia: PontoDia[]
  chat_ligado: boolean
  google_ligado: boolean
  lista: {
    nome: string
    email: string
    familia: string
    criado_em: string
    ultimo_acesso: string
    google: boolean
    perguntas_30: number
  }[]
}

export const buscarPainelAdmin = (sinal?: AbortSignal) => pedir<PainelAdmin>('/api/admin/painel', { signal: sinal })

/** marketplace: uma compra so (Mercado Livre vende de tudo), com a data e as parcelas */
export type Pendencia = {
  chave: string
  estabelecimento: string
  compras: number
  total_centavos: number
  exemplo: string
  marketplace: boolean
  data?: string
  parcelas?: number
}

export type ResultadoCategorizacao = {
  categorizadas: number
  regras_criadas: number
  por_categoria: Record<string, number>
  pendencias: Pendencia[]
}

export const categorizarComIA = () => postarJSON<ResultadoCategorizacao>('/api/categorizar/ia', {})

export const buscarPendencias = (sinal?: AbortSignal) =>
  pedir<{ pendencias: Pendencia[] }>('/api/categorizar/pendentes', { signal: sinal }).then(comCoresDoTema)

export const responderPendencia = (chave: string, categoria_id: number) =>
  postarJSON<{ categorizadas: number }>('/api/categorizar/estabelecimento', { chave, categoria_id })

/** Da as cores mais distintas para as categorias com mais gasto; devolve quantas mudaram. */
export const reorganizarCores = () => postarJSON<{ alteradas: number }>('/api/categorias/cores', {})

export const criarCategoria = (nome: string, cor: string) =>
  postarJSON<{ id: number; nome: string; cor: string }>('/api/categorias', { nome, cor }).then(comCoresDoTema)

export const apagarRegra = (id: number) =>
  pedir<{ ok: boolean }>(`/api/regras/${id}`, { method: 'DELETE' })

export type Proposta = {
  estabelecimentos: string[]
  categoria: string
  categoria_nova: boolean
  compras: number
}

export const moverCategoria = (estabelecimentos: string[], categoria: string) =>
  postarJSON<{ categorizadas: number }>('/api/categorizar/mover', { estabelecimentos, categoria })

export type Moeda = 'BRL' | 'USD' | 'EUR'

export type Ativo = {
  id: number
  nome: string
  tipo: 'caixinha' | 'conta' | 'investimento' | 'outro'
  moeda: Moeda
  saldo_centavos: number
  reais_centavos: number | null
  meta_centavos: number // 0 = sem meta
  rende_cdi: number // % do CDI; 0 = nao rende
  rende_mes_centavos: number | null // estimativa do mes; null sem CDI
  atualizado_em: string
}

export type Patrimonio = {
  ativos: Ativo[]
  total_centavos: number
  total_completo: boolean
  por_moeda: Partial<Record<Moeda, { saldo_centavos: number; reais_centavos: number }>>
  por_tipo: Record<string, number>
  cotacoes: Partial<Record<'USD' | 'EUR', number>> // reais por unidade x10000
  cotacao_em: string
  cdi: { taxa: number; dia: string } | null // taxa: % a.a. x100 (13,65% -> 1365)
  rende_mes_centavos: number
  evolucao: { mes: string; total_centavos: number }[]
}

export const buscarPatrimonio = (sinal?: AbortSignal) => pedir<Patrimonio>('/api/patrimonio', { signal: sinal })

export const criarAtivo = (a: {
  nome: string
  tipo: string
  moeda: Moeda
  saldo_centavos: number
  meta_centavos?: number
  rende_cdi?: number
}) => postarJSON<{ id: number }>('/api/ativos', a)

export const configurarAtivo = (id: number, c: { nome: string; meta_centavos: number; rende_cdi: number }) =>
  pedir<{ ok: boolean }>(`/api/ativos/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(c),
  })

/** valor positivo guarda, negativo resgata; devolve o saldo novo */
export const movimentarAtivo = (id: number, valor_centavos: number) =>
  postarJSON<{ saldo_centavos: number }>(`/api/ativos/${id}/movimento`, { valor_centavos })

export const atualizarSaldoAtivo = (id: number, saldo_centavos: number) =>
  pedir<{ ok: boolean }>(`/api/ativos/${id}/saldo`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ saldo_centavos }),
  })

export const apagarAtivo = (id: number) => pedir<{ ok: boolean }>(`/api/ativos/${id}`, { method: 'DELETE' })

export type PeriodoCambio = '1d' | '5d' | '1m' | '6m' | '1a' | '5a' | 'max'

/** Valores em reais por unidade x10000 (6,1615 -> 61615); tempos em segundos unix. */
export type Cambio = {
  moeda: 'USD' | 'EUR'
  periodo: PeriodoCambio
  agora: { valor: number; variacao: number; maxima: number; minima: number; em: number } | null
  pontos: [number, number][]
  fonte: string
}

export const buscarCambio = (moeda: 'USD' | 'EUR', periodo: PeriodoCambio, sinal?: AbortSignal) =>
  pedir<Cambio>(`/api/cambio/${moeda}?periodo=${periodo}`, { signal: sinal })
