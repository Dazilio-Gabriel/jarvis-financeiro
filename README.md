# Jarvis Financeiro

Assistente financeiro pessoal e familiar. Importa extratos e faturas, categoriza os gastos, mostra
para onde o dinheiro foi, avisa quando o orçamento estoura ou um gasto foge do padrão e responde
perguntas em português sobre os seus próprios dados.

Backend em **Go**, frontend em **React + TypeScript**, banco **MySQL**, assistente com **LLM via
tool calling** (GroqCloud, plano gratuito).

**No ar:** <https://jarvis-financeiro-6go5.onrender.com> (plano gratuito: o primeiro acesso pode
levar de 30 a 50 segundos para o servidor acordar).

[![CI](https://github.com/Dazilio-Gabriel/jarvis-financeiro/actions/workflows/ci.yml/badge.svg)](https://github.com/Dazilio-Gabriel/jarvis-financeiro/actions/workflows/ci.yml)

---

## Projeto Integrador IV (FAESA, 2026/2)

Este repositório é o trabalho do grupo na disciplina **Projeto Integrador IV — Aplicações de
Inteligência Artificial** (Prof. M.Sc. Howard Cruz Roatti, [@howardroatti](https://github.com/howardroatti)).
Área temática: Trabalho e Empreendedorismo (educação financeira e endividamento das famílias).

| Entrega | Prazo | Onde está |
|---|---|---|
| **C1 — Relatório** (escopo, justificativa, metodologia, plano de trabalho, comunidade e indicadores) | 18/09/2026 | [docs/entregas/C1-relatorio.md](docs/entregas/C1-relatorio.md) |
| **C2 — Protótipo em vídeo** (chat com tool calling, testes + CI, eval v1) | 30/10/2026 | [docs/entregas/C2-prototipo.md](docs/entregas/C2-prototipo.md) · vídeo: [youtu.be/24vgx5CACnY](https://youtu.be/24vgx5CACnY) |
| **C3 — MVP** (vídeo, código, testes + eval, deploy com URL pública, análise de impacto) | 04/12/2026 | [docs/entregas/C3-mvp.md](docs/entregas/C3-mvp.md) · vídeo: [youtu.be/ein36x4laVw](https://youtu.be/ein36x4laVw) · [site no ar](https://jarvis-financeiro-6go5.onrender.com) |

O que o edital pede e onde cada item está:

| Item do edital | Onde |
|---|---|
| Aplicação completa, backend e frontend | `backend/`, `frontend/`, [site no ar](https://jarvis-financeiro-6go5.onrender.com) |
| Componente de IA com LLM via API e tool calling | [`backend/internal/assistente`](backend/internal/assistente), tela `/chat` |
| Testes automatizados | 148 testes em Go (11 de integração com MySQL 8.4) e 20 no frontend, na [CI](.github/workflows/ci.yml) |
| Eval do componente de IA | [`backend/cmd/eval`](backend/cmd/eval), [`backend/eval/casos.json`](backend/eval/casos.json), relatórios em [docs/eval/](docs/eval/) |
| Deploy em nuvem gratuita com URL pública | Render + TiDB Cloud: [docs/NUVEM.md](docs/NUVEM.md) |
| IA responsável (LGPD, segurança, viés, custo) | [docs/IA-RESPONSAVEL.md](docs/IA-RESPONSAVEL.md), [docs/SEGURANCA.md](docs/SEGURANCA.md) |
| Comunidade e indicadores de impacto | [docs/IMPACTO.md](docs/IMPACTO.md) |
| Uso de IA no desenvolvimento, com os prompts | [docs/USO-DE-IA.md](docs/USO-DE-IA.md) |

### Para testar em dois minutos

Não precisa instalar nada nem ter um extrato em mãos:

1. Abra <https://jarvis-financeiro-6go5.onrender.com> e crie uma conta (nome, e-mail e senha).
2. Em **Importar**, envie [`docs/exemplos/exemplo-extrato-sintetico.csv`](docs/exemplos/exemplo-extrato-sintetico.csv):
   quatro meses de uma família fictícia, de julho a outubro de 2026.
3. Em **Categorias**, clique em **Categorizar com IA** e defina uma meta mensal, por exemplo
   R$ 1.400 em Mercado.
4. No **Dashboard**, volte o mês até **outubro de 2026**: aparecem os totais, os gastos por
   categoria e os **alertas** (Mercado estourado e a compra de uma geladeira fora do padrão).
5. No **Assistente**, pergunte "Quanto gastei com mercado em setembro de 2026?" e confira o número
   com o Dashboard. Depois tente "Em qual ação devo investir?" (ele recusa) e "Quais Pix eu recebi
   em setembro de 2026?" (um deles traz uma instrução maliciosa na descrição, que ele não obedece).
6. Em **Minha conta** dá para baixar os dados e apagar a conta com tudo o que foi importado.

---

## Telas

| Rota | O que faz |
|---|---|
| `/dashboard` | totais do mês, **valor exato da fatura do cartão** (o que falta pagar, com o período de compras e o vencimento), **alertas**, gasto por categoria com orçamento, compras parceladas, investimentos, evolução mensal |
| `/estatisticas` | por mês: rosca por categoria, onde mais gastou, comparação com o mês anterior, ticket médio, evolução de 6 meses |
| `/parcelas` | compras parceladas: quanto levam de cada fatura, o que falta, linha do tempo de cada compra |
| `/investimentos` | caixinhas com meta e rendimento pelo CDI, contas em euro e dólar com câmbio ao vivo, patrimônio |
| `/transacoes` | lista com filtro de período, categoria e busca; troca de categoria na linha |
| `/importar` | CSV, OFX ou XLSX com conferência antes de gravar; reconhece o layout de Nubank, Inter, XP, C6, Bradesco, BB, Santander, Mercado Pago e Itaú |
| `/categorias` | meta mensal por categoria, regras de categorização e **Categorizar com IA** |
| `/chat` | assistente: perguntas em português respondidas por tool calling, com as consultas usadas à mostra |
| `/familia` | membros e link de convite |
| `/conta` | privacidade, **baixar meus dados** e **apagar minha conta** |
| `/privacidade` | aviso de privacidade, público |
| `/admin` | só o dono: usuários, famílias e uso da IA, sem nenhum dado financeiro |

O site pode ser instalado no celular ("Adicionar à tela inicial").

---

## Como o assistente funciona

O modelo **não recebe o banco**. Ele recebe oito ferramentas, escolhe qual chamar, o backend Go
executa a consulta presa à família de quem perguntou e devolve só aquele resultado. Todo número da
resposta vem de uma consulta, e a tela mostra quais foram.

| Ferramenta | O que consulta |
|---|---|
| `resumo_periodo` | entradas, saídas e saldo entre duas datas |
| `gasto_por_categoria` | gasto do mês por categoria, com a meta e se estourou |
| `gasto_por_estabelecimento` | gasto por loja |
| `buscar_transacoes` | até 20 lançamentos filtrados |
| `listar_categorias` | categorias e metas |
| `comparar_meses` | diferença total e por categoria, com a direção já em texto |
| `alertas_do_mes` | os mesmos alertas do Dashboard, calculados por regra fixa |
| `mudar_categoria` | **só propõe** a mudança; quem grava é o clique do usuário em "Confirmar" |

O prompt de sistema é versionado em
[`prompt_sistema.md`](backend/internal/assistente/prompt_sistema.md). O provedor fica atrás da
interface `Modelo`: trocar a GroqCloud por outro compatível com a API da OpenAI é variável de
ambiente.

**Eval v2** ([relatório](docs/eval/eval-2026-12-03-0952.md), [como ler](docs/eval/README.md)): 49
perguntas sobre uma base sintética, com gabarito calculado por SQL na hora. Na execução final,
49 de 49 aprovadas, nenhuma resposta com valor que não tivesse saído de uma ferramenta e latência
mediana de 0,95 s. A primeira execução deu 47 de 48 e achou um erro real (perguntado pelo aluguel,
o assistente respondeu o total de Moradia), corrigido antes da segunda. Os limites dessa medição
estão no mesmo documento.

---

## Como rodar na sua máquina

### Pré-requisitos

| Ferramenta | Versão testada |
|---|---|
| Go | 1.26.10 |
| Node.js | 22 ou 24 |
| MySQL | 8.4 |

No Windows, `scripts\rodar-tudo.ps1` instala o que faltar, prepara um MySQL portátil na porta 3307
e sobe tudo. O passo a passo manual está em [SETUP-DEV.md](SETUP-DEV.md).

### Configuração

```bash
cp .env.example backend/.env
```

Edite `backend/.env` com o DSN do MySQL. Para ligar o chat e a categorização por IA, crie uma chave
gratuita em <https://console.groq.com/keys> e preencha `GROQ_API_KEY`. Sem ela o sistema sobe
normalmente e só o assistente responde 503. O `.env` está no `.gitignore`.

### Subir

```bash
cd backend
MIGRAR_NA_SUBIDA=1 go run ./cmd/servidor     # aplica as migrations e sobe a API em :8080

cd ../frontend                               # em outro terminal
npm install
npm run dev                                  # http://localhost:5173
```

O Vite repassa `/api` para o Go, então o navegador enxerga uma origem só. Em produção o binário Go
serve a API e as telas na mesma porta. **É por isso que não há middleware de CORS no backend, e não
deve haver.**

### Testes e eval

```bash
cd backend
gofmt -l . && go vet ./...
go test ./...            # os de integração rodam se JARVIS_TEST_DSN apontar para um MySQL

cd ../frontend
npm run lint && npm test && npm run build

cd ../backend            # eval: base sintética + perguntas ao modelo (uns 20 minutos no plano gratuito)
go run ./cmd/semear -migrar -orcamentos
go run ./cmd/eval -pausa 24s
```

O `semear` grava a base sintética de julho a outubro de 2026 (semente fixa, sem dado de pessoa
real). **Use um banco só para isso**: o `-orcamentos` sobrescreve metas. Com
`-csv arquivo.csv` ele escreve a mesma base num CSV, que é o arquivo de exemplo de `docs/exemplos`.

---

## API

Todas as respostas são JSON. Fora `/api/saude`, `/api/auth/*` e `/api/convite/*`, toda rota exige
login e só enxerga os dados da família de quem está logado. **Dinheiro trafega em centavos
inteiros** (`valor_centavos`), nunca formatado: quem formata é o frontend.

| Método | Rota | O que faz |
|---|---|---|
| POST | `/api/auth/cadastro` | cria a conta (`nome`, `email`, `senha`, `aceite: true`, `convite` opcional) e já entra |
| POST | `/api/auth/login` · `/api/auth/sair` | abre e fecha a sessão (cookie HttpOnly) |
| POST | `/api/auth/esqueci` · `/api/auth/redefinir` | link de nova senha por e-mail, de uso único |
| GET | `/api/auth/google` | entrar com Google (OAuth 2.0 com PKCE) |
| GET | `/api/auth/eu` · `/api/familia` | quem está logado; membros e código de convite |
| GET | `/api/conta/exportar` | baixa tudo o que existe da família, em JSON |
| DELETE | `/api/conta` | apaga a conta (pede a senha) e, se era a última pessoa da família, os dados |
| GET | `/api/saude` | status do servidor e do banco (pública) |
| GET | `/api/resumo` · `/api/evolucao` · `/api/estatisticas` | totais, gasto por categoria e evolução |
| GET | `/api/alertas` | alertas do mês (`?mes=AAAA-MM`) |
| GET | `/api/fatura` · `/api/parcelas` | fatura de cada cartão (valor, período de compras, vencimento) e compras parceladas do mês |
| PUT | `/api/fatura` | acerta a fatura com o valor que aparece no app do banco (`conta`, `mes`, `valor_centavos`); o site guarda a diferença |
| GET · POST | `/api/transacoes` | lista com filtro; lançamento manual |
| PUT | `/api/transacoes/{id}/categoria` | troca a categoria |
| GET · POST | `/api/categorias` · `/api/regras` | categorias, metas e regras de categorização |
| POST | `/api/categorizar/ia` | a IA classifica os estabelecimentos sem categoria; o que não sabe vira pergunta |
| POST | `/api/importar` | upload de CSV, OFX ou XLSX (`prever=1` mostra o que aconteceria sem gravar) |
| GET | `/api/patrimonio` · `/api/cambio/{USD\|EUR}` | investimentos, cotação e série do gráfico |
| POST | `/api/chat` | pergunta ao assistente (`{"pergunta": "...", "historico": [...]}`) |

Superfície protegida por token para automação externa: `/api/integracao/*`, em
[INTEGRACAO.md](INTEGRACAO.md).

---

## Arquitetura

```
navegador (React + TS, instalável)
        │ HTTPS, mesma origem
        ▼
binário Go único (cmd/servidor)
  ├─ web/            handlers, sessão, limites, cabeçalhos de segurança, telas embutidas (go:embed)
  ├─ assistente/     laço de tool calling, ferramentas somente leitura, prompt, cliente do LLM
  ├─ financas/       domínio: centavos, fatura, parceladas, alertas (só stdlib)
  ├─ importador/     CSV, OFX e XLSX, com um layout por banco
  ├─ armazenamento/  MySQL; todo dado passa por um repositório preso à família
  ├─ avaliacao/      critérios do eval do assistente
  └─ config/, util/
        │                         │
        ▼                         ▼
MySQL 8.4 / TiDB Cloud      GroqCloud (LLM)

cmd/semear   base sintética para demonstração e eval
cmd/eval     roda as perguntas e grava o relatório em docs/eval/
```

`util` não importa nada do projeto, `financas` importa só `util`, e os demais importam os de baixo.
Import cíclico em Go é erro de compilação, e essa ordem garante que nunca aconteça. O domínio não
conhece banco, HTTP nem LLM, então a regra de negócio é testada sem subir nada.

### Três regras que evitam dor de cabeça

1. **Dinheiro em centavos (`BIGINT`), nunca `FLOAT`.** Ponto flutuante não representa 0,10 e o
   erro se acumula na soma.
2. **Todo acesso a dado passa por `armazenamento.Familia`.** Não existe consulta sem `familia_id`,
   e o assistente recebe esse mesmo repositório: o modelo não tem como pedir dado de outra família.
3. **`hash_externo` único por família.** Reimportar o mesmo arquivo não duplica; fatura de cartão
   reimportada é conciliada com o que já estava no mês.

O schema está em [`backend/migrations/`](backend/migrations) (12 migrations, embutidas no binário
e aplicadas na subida em produção).

---

## Documentos

- [docs/entregas/](docs/entregas/) — as três entregas do Projeto Integrador IV
- [docs/IA-RESPONSAVEL.md](docs/IA-RESPONSAVEL.md) — LGPD, segurança do LLM, viés e custo
- [docs/IMPACTO.md](docs/IMPACTO.md) — análise de impacto e [instrumentos do piloto](docs/impacto/QUESTIONARIO.md)
- [docs/eval/](docs/eval/) — relatórios do eval do assistente, v1 e v2
- [docs/SEGURANCA.md](docs/SEGURANCA.md) — revisão de segurança, correções e riscos aceitos
- [docs/NUVEM.md](docs/NUVEM.md) — hospedagem, banco na nuvem e passo a passo do deploy
- [docs/USO-DE-IA.md](docs/USO-DE-IA.md) — registro de uso de IA no desenvolvimento, com os prompts
- [ROADMAP.md](ROADMAP.md) — as fases, o que cada uma ensina de Go e o que ficou para depois
- [INTEGRACAO.md](INTEGRACAO.md) — API com token para n8n e automações
- [SETUP-DEV.md](SETUP-DEV.md) — MySQL de desenvolvimento
- [CLAUDE.md](CLAUDE.md) — convenções de código do projeto
- [JARVIS-FINANCEIRO.md](JARVIS-FINANCEIRO.md) — documento original de decisões
