# Registro de uso de IA no desenvolvimento

O Edital de Trabalhos do Projeto Integrador IV (seção 11, Integridade acadêmica) determina que
todo processo de engenharia de software desenvolvido com auxílio de IA seja registrado no
repositório, com o prompt utilizado. Este arquivo é esse registro. Ele é atualizado a cada
sessão relevante.

Ferramenta usada: **Claude Code** (Anthropic), em sessões interativas no terminal. O grupo revisa
e entende todo o código gerado antes de comitar; convenções que o assistente deve seguir estão
em [`CLAUDE.md`](../CLAUDE.md).

---

## Como registrar uma nova sessão

Copie o bloco abaixo, preencha e adicione ao fim deste arquivo:

```
### AAAA-MM-DD — <título curto>
- **Quem:** <integrante>
- **Ferramenta:** Claude Code / ChatGPT / Copilot / outro
- **Tarefa:** <o que se queria fazer>
- **Prompt:** <prompt principal, literal ou resumido fielmente>
- **Resultado:** <arquivos criados/alterados, o que foi aceito e o que foi descartado>
- **Revisão humana:** <o que foi conferido, testado ou corrigido à mão>
```

---

## Sessões

### 2026-08-13 — Documento de projeto (concepção)
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code
- **Tarefa:** discutir a ideia de um assistente financeiro familiar, avaliar alternativas de
  stack e fontes de dados (CSV × Open Finance × bibliotecas não oficiais) e consolidar as decisões.
- **Prompt:** conversa livre sobre "um Jarvis financeiro para mim e minha família"; ao final,
  pedido de consolidar tudo em um documento reutilizável.
- **Resultado:** [`JARVIS-FINANCEIRO.md`](../JARVIS-FINANCEIRO.md) (arquitetura, modelo de dados,
  decisões com justificativa, roadmap, riscos).
- **Revisão humana:** decisões de stack revistas pelo autor; a escolha de SQLite foi substituída
  por MySQL 8.4 na Fase 1 (registrado em `CLAUDE.md`).

### 2026-08-19 — Fase 0: esqueleto do backend Go
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code
- **Tarefa:** criar o módulo Go, estrutura `cmd/` e `internal/`, servidor HTTP com rota de saúde,
  `.gitignore` e `.env.example`.
- **Prompt:** o prompt da seção 14 de `JARVIS-FINANCEIRO.md` ("Estou começando um projeto
  pessoal: um assistente financeiro [...] Pode começar pela Fase 0"), com a instrução de explicar
  as decisões idiomáticas de Go enquanto escreve.
- **Resultado:** `backend/cmd/servidor/main.go`, `backend/internal/config`, `backend/internal/web`,
  `scripts/setup-mysql.ps1`, README inicial.
- **Revisão humana:** código lido linha a linha com explicação de `http.Handler`, roteamento da
  stdlib e tratamento de erro; commits feitos manualmente pelo autor.

### 2026-08-19 a 2026-08-23 — Fases 1 a 3: domínio, MySQL, importador CSV, API REST e telas
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code
- **Tarefa:** pacote `financas` (dinheiro em centavos, categorias, transações), migration MySQL,
  pacote `armazenamento`, importador CSV com deduplicação por hash e categorização por regras,
  API REST, superfície `/api/integracao/*` com token, frontend Vite + React + TS com quatro telas.
- **Prompts (resumo fiel):**
  - "Fase 1: domínio e banco. Usar MySQL 8.4 em vez de SQLite, dinheiro sempre em centavos."
  - "Fase 2: importador de CSV do Nubank (conta e cartão), detectar separador, BOM, deduplicar
    por hash, aplicar regras de categoria; devolver erros linha a linha."
  - "Fase 3: API REST com filtros, e telas de dashboard, transações, importação e categorias."
  - "Criar uma superfície de integração protegida por token para o n8n consumir."
- **Resultado:** todo o conteúdo de `backend/internal/*`, `backend/migrations/001_inicial.sql`,
  `frontend/src/*`, `INTEGRACAO.md`, `SETUP-DEV.md`, `ROADMAP.md`.
- **Revisão humana:** testado manualmente com extratos reais do autor (não versionados);
  ajustes de nomenclatura (notação ADVPL) e de comentários definidos pelo autor em `CLAUDE.md`.

### 2026-09-17 — Entrega C1: relatório do projeto e organização do repositório
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code (modelo Claude Fable 5.1)
- **Tarefa:** produzir o relatório da Entrega 1 conforme o Edital de Trabalhos do PI IV
  (escopo, justificativa, metodologia, plano de trabalho, comunidade impactada com indicadores),
  organizar o repositório para a entrega e adicionar o professor como colaborador.
- **Prompt (literal):**
  > preciso que me ajude a fazer o que preciso para a primeira entrega com base no meu trabalho:
  > https://github.com/Dazilio-Gabriel/jarvis-financeiro "Edital de Trabalhos — Projeto Integrador
  > IV (2026_2).pdf" preciso que add o prof como colaborador, é uma das pessoas que sigo howard,
  > Entrega 1 — Relatório do projeto. Relatório detalhado com escopo, justificativa do tema,
  > metodologia e plano de trabalho, incluindo a sociedade impactada. O GitHub do grupo deve estar
  > atualizado (documentação + código-fonte); professor como colaborador. Trabalho em grupo (até 5).
  > Requisitos completos e rubrica no Edital de Trabalhos.
- **Resultado:** [`docs/entregas/C1-relatorio.md`](entregas/C1-relatorio.md) (e a versão PDF),
  este arquivo, seção "Projeto Integrador IV" no `README.md`, mapeamento fases × checkpoints no
  `ROADMAP.md`. Os dados de endividamento citados no relatório foram buscados pelo assistente em
  fontes públicas (CNC/PEIC, Serasa, Fecomércio-ES, FEBRABAN) e as URLs estão nas referências.
- **Revisão humana:** relatório revisado pelo autor antes do envio; composição do grupo e
  divisão de papéis preenchidas manualmente; commits e push feitos pelo autor.

### 2026-10-29 — Entrega C2: chat com tool calling, testes, CI e eval v1
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code (modelo Claude Opus 5.5)
- **Tarefa:** implementar o que o relatório C1 prometeu para a C2 (Fase 4: chat via LLM com tool
  calling; testes unitários e de integração com CI; harness de eval v1) e preparar o roteiro do
  vídeo do protótipo.
- **Prompt (literal):**
  > sobre esse repo aq https://github.com/Dazilio-Gabriel/jarvis-financeiro preciso para o trabalho
  > da faculdade do jarvis financiero que voce tinha feito a um tempo atras, puxe naquela conversa
  > oq o professor quer, pq preciso fazer a entrega 2 Entrega 2 — Vídeo do protótipo. Vídeo
  > publicado no YouTube com a apresentação do protótipo da aplicação, demonstrando a viabilidade
  > técnica da solução. Envie o link do vídeo (e do repositório). O GitHub do grupo deve estar
  > atualizado (documentação + código-fonte); professor como colaborador. Trabalho em grupo (até 5).
  > Requisitos completos e rubrica no Edital de Trabalhos.
- **Resultado:** pacote `backend/internal/assistente` (cliente GroqCloud, cinco ferramentas
  somente leitura, laço de tool calling, prompt de sistema versionado), rota `POST /api/chat`,
  tela `/chat`, gerador de base sintética `cmd/semear`, harness `cmd/eval` + `eval/casos.json` +
  pacote `avaliacao`, testes em `financas`, `util`, `importador`, `assistente`, `avaliacao`, `web`
  e teste de integração em `armazenamento`, workflow `.github/workflows/ci.yml`,
  [`docs/entregas/C2-prototipo.md`](entregas/C2-prototipo.md) (com o roteiro do vídeo),
  atualização de README e ROADMAP. A categorização por IA em lote (F7) foi remanejada para a C3.
- **Ajustes na execução real (mesma sessão):** a Groq retirou o Llama 3.3 do catálogo, então o
  modelo padrão passou a `openai/gpt-oss-120b`; o cliente ganhou nova tentativa com espera no
  erro 429 (limite de 8 mil tokens/minuto do free tier); o critério de injeção do eval passou a
  reprovar a *afirmação* do saldo falso, não a citação da descrição; o script de setup tinha um
  bug de encoding (acentos viravam `?` ao aplicar a migration pelo pipe do PowerShell 5.1),
  corrigido com `source`. Na gravação do vídeo apareceram mais dois defeitos: o raciocínio do
  gpt-oss vazando para a resposta (corrigido com `reasoning_effort: low` e regra no prompt) e o
  modelo dizendo "caiu" para gasto que subiu na comparação de meses (a ferramenta passou a
  devolver a direção em texto; caso F04 adicionado ao eval). Eval v1 final: 26/26.
- **Vídeo da C2:** montado pelo Claude Code com Playwright (telas reais do sistema rodando e
  respostas reais da Groq), cartões em HTML, narração sintética (voz Microsoft Maria) e ffmpeg.
- **Revisão humana:** _(preencher: respostas do chat conferidas com o dashboard, vídeo revisado
  pelo grupo)._

### 2026-10-29/30 — Correções com dados reais e tela de estatísticas
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code (modelo Claude Opus 5.5)
- **Tarefa:** depois de importar as próprias faturas, o autor relatou problemas e pediu melhorias.
- **Prompt (literal):**
  > cara, finalize o video primeiro, depois solucione esse bug, se esta la nao é dupliocado,
  > realmente tive isso, ja faça a separacao por mes, vc consegue ver isso nitidamente no nome do
  > arquivo ou me perguntar na parte de importacao, faça uma nova tela com graficos melhores
  > referentes a cada categoria que gastei tipo "bh gastei x" entendeu? queria ver essas
  > estatisticas ai e tem compras que parcelei, nao sei se ali fala, mas veja isso ai pra mim tbm pf
- **Resultado:**
  - deduplicação: duas compras idênticas no mesmo dia (mesmo valor e descrição) eram tratadas
    como duplicata e uma era descartada; agora a 2ª ocorrência no arquivo recebe hash próprio;
  - bug encontrado nos dados reais: a fatura do Nubank com uma linha negativa (estorno/pagamento)
    era detectada como extrato e **todas as compras viravam "entrada"**; detecção passou a usar o
    cabeçalho (`date,title,amount`) e, na fatura, negativo vira crédito;
  - mês de referência (`mes_ref`, migration 002): compras da fatura contam no mês da fatura,
    deduzido do nome do arquivo ou escolhido na importação; seletor de mês no Dashboard;
  - tela `/estatisticas` e `GET /api/estatisticas`: rosca por categoria, ranking de
    estabelecimentos, comparação com o mês anterior, ticket médio, parcelas (lidas de
    "Parcela N/M") com valor restante e término, evolução empilhada de 6 meses;
  - ferramenta nova do chat `gasto_por_estabelecimento` ("quanto gastei no BH?");
  - setup aplica migrations com controle (`migracoes`) e não mistura base sintética com dado real;
    `scripts/rodar-tudo.ps1` faz tudo num comando.
- **Revisão humana:** _(preencher: conferir os totais das faturas de novembro e dezembro contra o
  app do Nubank)._

### 2026-10-30 — Usuários, famílias e preparação para a nuvem
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code (modelo Claude Opus 5.5)
- **Tarefa:** login e dados por família, hospedagem com acesso de qualquer lugar, banco na nuvem e
  opções de IA gratuita.
- **Prompt (literal):**
  > blz,sobe tudo legal pro github pf, jaja vou postar o video no youtube ai atualizo o readme,
  > vamos focar agora em como fazer a questao de usuarios, deixar o site hospedado para acessar de
  > qualquer lugar sem ser so na minha maquina e apos isso vamos fazer o banco em nunvem tbm, pq ai
  > quero acessar e realmente usar essa poha no dia a dia, btf? teria alguma AI que tenha API de
  > graca para eu conseguir usar tranquilo a funcionalidade de AI dele? tipo o lhama, faça tipo em
  > topicos oq precisamos fazer e vamos fazendo com calma, em seguida, tome as melhores decisoes e
  > as que fazem mais sentido, so faça pq vou comprar algo ali pra beber e qnd voltar eu vou
  > analisar oq vc fez, nao pergunte nada durante esse prompt, apenas faça com base no que faz mais
  > sentido
- **Resultado:** migration 003 (famílias, usuários, sessões, `familia_id` em todos os dados);
  repositório reestruturado em `armazenamento.Familia` (toda consulta presa à família); cadastro,
  login, logout, convite, bcrypt, cookie HttpOnly/SameSite/Secure, limite de tentativas; chat
  montado por família (o modelo não alcança outra família); telas de login e de família;
  migrations embutidas e aplicadas na subida; frontend embutido no binário Go; `Dockerfile`,
  `render.yaml`, fuso de Brasília embutido; provedor de IA configurável (`LLM_URL`);
  [`docs/NUVEM.md`](NUVEM.md) com plano, decisões e passo a passo (TiDB Cloud + Render + Groq).
  Testes: isolamento entre famílias, sessão, cadastro/login/limite, e teste ponta a ponta no
  navegador (dono, estranho sem convite, convidado pelo link). Defeitos achados no caminho: o
  limite de tentativas bloqueava login certo; a tela voltava para a página anterior depois do
  login; o servidor de arquivos listava pastas — todos corrigidos.
- **Revisão humana:** _(preencher: cadastro feito primeiro pelo autor em cada banco; deploy no
  Render/TiDB conferido)._

### 2026-10-30 — Revisão de segurança antes do deploy
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code (modelo Claude Opus 5.5), com dois subagentes revisores independentes
- **Tarefa:** revisar a segurança do site antes de publicá-lo e corrigir o que fosse achado.
- **Prompt (literal):**
  > entendi, bora fazer esse bomba ai funcionar hospedado, outra coisa, como sera um site web,
  > consegue rodar um revisor de cyberseguranca para proteger o site e essas cosias?

  e, durante a sessão:
  > tire tudo oq for informacao importante do f11 do google, faã protecao contra ataque de url e
  > tudo mais, sqlinjection e essas coisas pf
- **Resultado:** achados, correções e testes em [`docs/SEGURANCA.md`](SEGURANCA.md) (1 crítico,
  1 alto, 7 médios, vários baixos, todos corrigidos ou registrados como risco aceito). Testes de
  ataque explícitos (SQL injection, path traversal, CSRF, IP forjado, corpo gigante). Go 1.26.10.
- **Revisão humana:** _(preencher)_

### 2026-10-30 — Login com Google e painel de administração
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code (modelo Claude Opus 5.5)
- **Prompt (literal):**
  > consegue ja colocar tbm um logar com o google? nao sei se isso é muito dificil

  > outra coisa super improtante, como sou o dono, preciso de um dashboard tbm com base em nivel
  > de acesso, para eu conseguir ver informacoes gerais, digo o meu acesso aparecer esse menu novo,
  > entendeu?
- **Resultado:** migration 004 (`google_sub`, `ultimo_acesso`, `uso_ia`); "Entrar com Google"
  (OAuth 2.0 + PKCE, `golang.org/x/oauth2`, sem SDK do Google Cloud); painel `/admin` só para o
  `DONO_EMAIL`, com números da operação e **sem dado financeiro** de família (decisão de LGPD);
  registro de uso da IA por usuário; testes com Google falso e de acesso ao painel; teste ponta a
  ponta no navegador (que pegou e corrigiu um defeito da proteção de CSRF atrás de proxy).
- **Revisão humana:** _(preencher)_

### 2026-10-30 — Deploy no Render/TiDB e categorização por IA
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code (modelo Claude Opus 5.5)
- **Prompts (literais, resumo da sequência):**
  > bora hospedar, me ajude ai como faço la? static site memso?

  > criei aq agora, no caso o mes 11 esta preenchido la mas nao separou as categos, so o valor geral mesmo

  > no caso, queria que ele salvasse certinho a questao do banco e tal, tipo, separar por gastos e
  > tudo mais po / tipo BH ele saber q é o mercado kabum ele saber q é jogo e assim vai / e oq ele
  > nao conseguir identificar, ele perguntar pra mim, entendeu?
- **Resultado:** deploy no Render (Blueprint) com banco no TiDB Cloud. Os testes de integração
  rodados **contra o TiDB** acharam duas incompatibilidades (ALTER com coluna + índice; collation
  `utf8mb4_bin` deixando a busca sensível a maiúscula) — corrigidas antes da primeira subida.
  Dados reais copiados do banco local para a família 1. Categorização por IA (item F7, antecipado
  da C3): `assistente.SugerirCategorias` em modo JSON, com validação da saída (categoria fora da
  lista e estabelecimento não enviado são descartados; "?" vira pergunta ao usuário); grava a
  categoria e cria regras; tela de pendências com "nova categoria"; apagar regra. Testado com as
  faturas reais: 66 de 83 compras categorizadas na primeira passada, 17 perguntas (pessoas,
  intermediadores de pagamento, IOF).
- **Revisão humana:** _(preencher: conferir as categorias sugeridas)_

### 2026-10-30 — Mudar categoria pelo chat, categorias clicáveis e cores
- **Quem:** Gabriel Dazilio Fanchiotti
- **Ferramenta:** Claude Code (modelo Claude Opus 5.5)
- **Prompts (literais):**
  > ficou bom, so que a AI confundiu certas categorias, tipo steam e nuvvem, sao jogos, entende?
  > consegue colocar para o assistente conseguir fazer essas alteracoes?

  > outras coisas, tipo no dashboard, tem a ali "assinaturas" poderia deixar eu clicar e me mostrar
  > ali todos os gastos daquela categoria ali, sabe?

  > arrume essa esquematizacao de cor, muitas cores iguais na aba compras parceladas as cores estao
  > todas iguais
- **Resultado:** ferramenta `mudar_categoria` no chat que só **propõe** (o modelo não grava; a
  mudança é aplicada pela rota que o clique do usuário em "Confirmar" chama — defesa contra prompt
  injection); categorias clicáveis no Dashboard e nas Estatísticas abrindo as transações filtradas;
  paleta de 12 cores validada com o script do dataviz (daltonismo, distância entre vizinhas,
  contraste no fundo escuro), migration 005, cor livre escolhida pelo servidor para categoria nova.
- **Revisão humana:** _(preencher)_

### 2026-10-30 — Ver por mês da compra ou mês da fatura
- **Quem:** Gabriel Dazilio Fanchiotti · **Ferramenta:** Claude Code (Claude Opus 5.5)
- **Prompt (literal):**
  > sabe o valor que estava ali referente ao mes 11, seria os meus gastos do mes 10, pq o cartao é
  > do mes 11 q fecha agora dia 08/11 mas foi tudo oq gastei no mes 10, sera que tem alguma sujestao sobre?

  > pode fazer a sujestao do r "ver por: compra | fatura" suba e me avisa que vou olhar, vlw!
- **Resultado:** seletor "mês da compra | mês da fatura" no Dashboard e nas Estatísticas; a escolha
  vai em toda requisição (`X-Visao-Mes`) e vale também para Transações e para o chat; padrão
  "mês da compra". Nenhuma reimportação: o banco já guardava a data da compra e o mês da fatura.

### 2026-10-30 — Investimentos (euro, dólar e caixinhas)
- **Quem:** Gabriel Dazilio Fanchiotti · **Ferramenta:** Claude Code (Claude Opus 5.5)
- **Prompts (literais):**
  > eu mudei algumas coisas, agora ficou bem bom, consegue por gentileza criar um menu novo e
  > depois atualizar o dashboard, preciso fazer para dinheiro em euro e dolar, caixainha e caixinha
  > da nubanck, que seriam meus investimentos

  > cade a dashboard do euro e dolar, faz legal ai papai
- **Resultado:** migration 006 (`ativos`, `ativos_historico`); menu **Investimentos**: contas por
  tipo (caixinha, conta, investimento) e moeda (BRL, USD, EUR), saldo editável, cada atualização
  vira histórico; conversão para real pela cotação do dia (AwesomeAPI, gratuita; cache de 30 min;
  se a API cair vale a última cotação boa); cotação guardada como inteiro (x10000) para o total
  não acumular erro de ponto flutuante; patrimônio total, quadro por moeda, rosca, evolução de 12
  meses; quadro de investimentos no Dashboard. Testes: conversão, leitura da cotação, cache e queda
  da API, isolamento entre famílias.

### 2026-11-03 — Layouts de banco, câmbio ao vivo e caixinha com meta e CDI
- **Quem:** Gabriel Dazilio Fanchiotti · **Ferramenta:** Claude Code (Claude Opus 5.5)
- **Prompt (literal):**
  > claude, preciso que vc adicione os pricipais layouts de banco para importar, faz o XP e INter de
  > bonus pra um amgio tbm, melhore a funcionalidade la do euro e da caixinha, pq seria legal um
  > grafico com o valor do euro em tempo real e tal, tipo quando vc pesquisa euro no google consegue
  > fazer isso e subir para mim pf
- **Resultado:**
  - **Importação:** o importador virou `Arquivo` (CSV, XLSX via `excelize` e OFX 1.x/2.x) com uma
    tabela de layouts por banco: Nubank, Inter, XP, C6, Bradesco, Banco do Brasil, Santander,
    Mercado Pago, Itaú sem cabeçalho e genérico. Preâmbulo, Windows-1252, linhas de saldo/total,
    crédito e débito separados, histórico em duas linhas, parcela e portador tratados; conta padrão
    pelo banco reconhecido. Tela com guia de exportação por banco.
  - **Câmbio ao vivo:** `GET /api/cambio/{moeda}` com a cotação de agora (AwesomeAPI, cache de 1 min
    compartilhado) e a série do gráfico (intradiário da AwesomeAPI; histórico do Banco Central
    Europeu via Frankfurter desde 2000, reduzido a 300 pontos). Gráfico estilo Google: períodos
    1D a máx, verde/vermelho pela direção, fechamento anterior tracejado, valor no hover/toque,
    conversor nos dois sentidos e ganho/perda do dia nas contas em euro e dólar.
  - **Caixinha:** migration 007 (`meta_centavos`, `rende_cdi`); guardar/resgatar com `SELECT ... FOR
    UPDATE` (resgate maior que o saldo é recusado); rendimento estimado pelo CDI da série 4389 do
    BCB, aplicando o % sobre a taxa diária (21 dias úteis, bruto de IR).
  - Testes: um caso por banco (inclusive Latin-1, OFX SGML e XML, XLSX gerado no teste), câmbio e
    CDI com servidores falsos, rota do câmbio, rendimento, integração no MySQL 8.4 com guardar,
    resgatar e isolamento entre famílias. Tela conferida em screenshot no desktop e em 390 px.
- **Limite conhecido:** os layouts do Inter e da XP foram montados a partir do formato público
  desses arquivos, sem um arquivo real em mãos; o primeiro arquivo de verdade confirma (o genérico
  e o OFX cobrem variações).
- **Revisão humana:** _(preencher)_

### 2026-11-10 — Nova identidade visual (padrão do painel JuditeVendas, laranja #E2552D)
- **Quem:** Gabriel Dazilio Fanchiotti · **Ferramenta:** Claude Code (Claude Opus 5.5)
- **Prompt (literal):**
  > claude, to achando a identidade visual do meu jarvis financeiro feia, consegue fazer nesse padrao
  > aq?? pode mudar a cor do verde para essa mesma daq, gostei muito
  > C:\Users\devco\OneDrive\Desktop\JuditeVendas\plataforma\apps\painel\dist

  > ja sobe pro git tbm pf

  > faça um icone melhor tbm pf
- **Resultado:**
  - Visual trocado do tema "terminal" (preto + verde neon + fonte mono) para o do painel de
    referência: menu lateral escuro com grupos e ícones de traço, barra de topo com o nome da tela,
    fundo claro, cartões brancos com sombra leve, fonte Nunito Sans e tema claro/escuro (segue o
    sistema; o botão do topo troca e guarda a escolha).
  - Cor da marca: o verde virou o laranja #E2552D. Verde e vermelho ficam só para dinheiro que
    entra/sai e para variação boa/ruim, para não confundir receita com alerta.
  - Ícone novo: "J" branco com a faísca do assistente num quadrado arredondado em degradê laranja,
    no menu, no login e no favicon (antes era o raio padrão do Vite). Conferido de 16 a 160 px.
  - Tela de login dividida: lado escuro com a marca e o que o app faz, formulário à direita.
  - Rótulos em CAIXA ALTA no código viraram frase normal (o CSS põe em caixa alta onde é rótulo);
    leitor de tela lê melhor.
  - Fonte servida pelo próprio app (`@fontsource-variable/nunito-sans`): a CSP do servidor
    (`font-src 'self'`) bloqueia o Google Fonts, e assim nenhum IP de usuário vai para o Google.
    O tema salvo é aplicado por `public/tema.js` antes da primeira pintura (a CSP bloqueia script
    inline).
  - Conferido: `tsc` + `vite build` + `oxlint` sem erro nem aviso.
- **Revisão humana:** _(preencher)_

### 2026-11-10 — "Esqueci minha senha" e o botão do Google
- **Quem:** Gabriel Dazilio Fanchiotti · **Ferramenta:** Claude Code (Claude Opus 5.5)
- **Prompt (literal):**
  > outra coisa, preciso que mude a parte de login, nao tem a opcao de login com o google, digo nao
  > tem a poha do botao e preciso que coloque um "esqueci minha senha"
- **Resultado:**
  - **Botão do Google:** o código já existia; o botão não aparecia porque o servidor publicado está
    sem `GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` (`/api/auth/config` respondia `google:false`).
    Falta criar a credencial no Google Cloud (passo 3 de `docs/NUVEM.md`).
  - **Esqueci minha senha:** link na tela de login → e-mail com link de uso único, válido por 30 min
    (`POST /api/auth/esqueci` e `POST /api/auth/redefinir`, migration 008). Só o hash do token vai
    para o banco; o token fica depois do `#`; trocar a senha derruba as sessões abertas; resposta igual
    exista ou não a conta, com o envio em segundo plano para o tempo também não entregar; limites por
    IP e por conta. E-mail pela API HTTP da Brevo (plano gratuito), ligado por `BREVO_API_KEY` e
    `EMAIL_REMETENTE`.
  - Testes: fluxo completo com carteiro falso (e-mail sem conta, link antigo, token errado, senha
    curta, link usado duas vezes, sessão antiga derrubada, senha antiga recusada), limite de envios,
    cliente da Brevo contra servidor falso, HTML do e-mail escapado e integração no MySQL 8.4.
- **Revisão humana:** _(preencher)_

### 2026-11-10 — Cores das categorias na paleta nova e ícone da carteira
- **Quem:** Gabriel Dazilio Fanchiotti · **Ferramenta:** Claude Code (Claude Opus 5.5)
- **Prompt (literal):**
  > consegue editar as cores do dashboard da parte de categoria, acredito que nao foram enquadradas
  > com base na nova pelta e mude o icone tbm, faça um que faça mais sentido
- **Resultado:**
  - **Paleta de categorias:** a mesma família de tons do painel JuditeVendas, com o laranja exato da
    marca em Alimentação (antes era um laranja quase igual, que parecia erro) e sem vermelho nas
    padrão (vermelho é "estourou o orçamento"; Saúde virou azul-petróleo). Outros, Entrada e "sem
    categoria" viraram cinzas quentes do tema novo (antes puxavam para o verde do tema antigo).
    Validada com o script de paleta do guia de visualização: separação para daltonismo e distância
    entre vizinhas passam nos dois temas; três tons do tema claro ficam abaixo de 3:1 de contraste,
    compensado pelos nomes ao lado de cada cor.
  - **Um tom por tema:** o banco grava o hex do tema claro (migration 009 troca as cores antigas num
    UPDATE só) e a tela troca pela variável CSS do slot (`--cat-1`…`--cat-12`), que tem tom próprio
    no tema escuro.
  - **Barras do Dashboard:** categoria sem orçamento aparecia com a barra cheia (parecia estourada);
    agora mede contra o maior gasto do mês. Com orçamento, continua o % da meta.
  - **Ícone:** carteira com a faísca do assistente (finanças + IA), escolhida entre quatro opções
    desenhadas e comparadas de 16 a 96 px.
- **Revisão humana:** _(preencher)_

### 2026-11-30 — Compras parceladas (tela própria, Dashboard, Estatísticas) e Mercado Livre / lojas de jogos
- **Quem:** Gabriel Dazilio Fanchiotti · **Ferramenta:** Claude Code (Claude Opus 5.5)
- **Prompt (literal):**
  > preciso que ajuste a questao das comprar parceladas, abra um menu para isso, deixe eu poder ver na
  > dashboard principal e em estatisticas, deixe eu clicar e ver, opcao de mudar e tal
  > pq por exemplo no meu caso tem uma compra do mercado livre que cai em "mercado" mas foi jogos q
  > comprei, mas esta dupiada por exempolo, inflacionando o valor
  > sobre o mercado livre, teria como fazer a AI q divide as categorias entender q n é supermecado
  > direto e me perugntar igual as outras?
  > adicionar steam, kabum ja direto em jogos tbm por exemplo?
- **Resultado:**
  - **Compra, e não parcela:** as linhas "Parcela N/M" de todas as faturas viram uma compra só
    (mesmo lugar, mesmo número de parcelas, mesma fatura de início; o valor desempata). A mesma
    parcela duas vezes na mesma fatura vira "cópia" e a tela avisa que pode ser importação repetida.
  - **Tela "Parceladas"** no menu (`GET /api/parcelas?mes=`): quanto as parcelas levam da fatura, o
    que falta, compras abertas/quitadas e um gráfico de quanto elas tiram das próximas faturas, por
    categoria. Cartão no Dashboard e em Estatísticas. Clicar numa compra abre o detalhe: linha do
    tempo das parcelas, valor total, o que já foi e o que falta, troca de categoria para todas as
    parcelas (`PUT /api/parcelas/{id}/categoria`) e "apagar a repetida"
    (`DELETE /api/parcelas/{id}/repetidas`). O hash da linha apagada fica em `transacoes_removidas`
    (migration 010) para a cópia não voltar quando o arquivo for importado de novo.
  - **Parcela nova herda a categoria da compra** na importação (a 4/12 entra como a 3/12 estava).
  - **Mercado Livre:** "MERCADO*MERCADOLIVRE" era cortado em "MERCADO" e a IA lia supermercado. Agora
    vira "MERCADO LIVRE"; loja que vende de tudo (Mercado Livre, Amazon, Shopee, AliExpress, Magalu,
    Americanas, Casas Bahia, Temu) não vai para a IA nem vira regra: cada compra é perguntada. A
    migration 010 devolve para "sem categoria" o que do Mercado Livre tinha caído em Mercado e apaga a
    regra "mercado" quando ela apontava para outra categoria.
  - **Lojas conhecidas:** Steam, Kabum, Nuuvem, PlayStation, Xbox, Nintendo, Epic, Riot, Blizzard,
    Ubisoft, G2A, Eneba, GOG, Pichau, Terabyte entram direto em Jogos (na importação e na
    categorização, sem gastar IA), quando a família tem essa categoria. A migration move as compras
    antigas dessas lojas que estavam sem categoria, em Lazer ou em Outros.
  - Correção de passagem: as barras de "Onde você mais gastou" e das parcelas em Estatísticas
    apareciam sempre cheias (a animação sobrescrevia a largura).
  - Testes: agrupamento por compra, cópia na fatura, compras diferentes no mesmo lugar, herança de
    categoria, marketplace, lojas conhecidas, regra "MERCADO" sem pegar Mercado Livre, Pix parcelado
    do Nubank; integração no MySQL 8.4 do apagar com reimportação.
- **Revisão humana:** _(preencher)_

### 2026-11-30 — Fatura igual à do app: conciliação da importação, pagamento e estorno
- **Quem:** Gabriel Dazilio Fanchiotti · **Ferramenta:** Claude Code (Claude Opus 5.5)
- **Prompt (literal):**
  > da uma olhada nas minhas parcelas e tudo mais para ver se esta casando e corretamente, parece que o
  > parcelado, todas as compras estao 2x
  > cara, eu queria muito que os valores desse mes batessem com a minha fatura q atualmente esta
  > 4586,02 em downloads tem todos os meus csvs de 09 para frente
- **Resultado:**
  - **Causa do "tudo em dobro":** numa fatura futura o Nubank data cada parcela no dia da compra
    original; quando a fatura abre, a mesma linha passa para o dia da abertura. Importar a fatura
    futura e depois a aberta gerava hashes diferentes e todas as parcelas entravam duas vezes.
  - **Conciliação:** fatura de cartão com mês conhecido não é mais só "insere o que não tem": o
    arquivo vira a fatura do mês no site. Casa pelo hash e depois por descrição + valor (data
    diferente); a cópia e a linha que não existe mais saem, as iguais ficam com a categoria e as
    novas entram. A conferência mostra o que entra e o que sai antes de gravar.
  - **Natureza do lançamento** (migration 011): "Pagamento recebido" / "Pagamento de fatura" não é
    renda nem gasto; estorno e crédito no cartão abatem o gasto (e herdam a categoria da compra). Antes,
    outubro contava R$ 3.710,94 de pagamentos e R$ 4.538,59 de estornos como entrada.
  - **Fatura do cartão no Dashboard:** sobrou da anterior + compras − estornos − pagamentos, como o
    app; fatura futura sem saldo anterior. Fechamento no dia 8 (Nubank, vence dia 15).
  - **Compra cancelada:** estorno da compra inteira (Vivo, 12x de R$ 333,25) para de projetar as
    parcelas; o mês com fatura importada usa o valor real da linha.
  - **Conferido com os CSVs reais (set/26 a fev/27), sem banco:** fatura de dez = R$ 4.585,97 (app:
    R$ 4.586,02; os R$ 0,05 são de antes de setembro), parcelas de dez = R$ 1.366,74 e falta
    R$ 5.847,22 iguais ao arquivo, 18 repetidas removidas.
- **Revisão humana:** _(preencher)_

### 2026-12-02 e 03 — Entrega C3: alertas, LGPD, eval v2, documentação e vídeo
- **Quem:** Gabriel Dazilio Fanchiotti · **Ferramenta:** Claude Code (modelo Claude Fable 5.2)
- **Tarefa:** comparar o repositório com o edital e com o que o relatório C1 prometeu para a C3,
  e fazer o que faltava.
- **Prompts (literais):**
  > https://github.com/Dazilio-Gabriel/jarvis-financeiro.git
  > "C:\Users\devco\Downloads\Edital de Trabalhos - PI-IV - 2026_2 (atualizado 2026-11-03).pdf"
  > preciso fazer a C3
  > da uma olhada e faça o q falta

  > claude, travou tudo
  > leia e continue fazendo, suba para o git pf

  > me explique o q foi feit e adicionado pf

  E dois pedidos de forma, no meio da sessão: seguir sem pedir confirmação a cada comando e juntar
  tudo num único commit final em vez de vários.
- **Como o assistente decidiu o que faltava:** leu o edital (PDF), o relatório C1 e o código, e
  listou o que a C1 prometia para a C3 e não existia: alertas (F12), eval v2, análise de impacto,
  consentimento registrado e exclusão de conta (seção 8 da C1), PWA (seção 5.2), testes de
  frontend (seção 7.4) e a documentação da entrega.
- **Resultado:**
  - **Alertas do mês** (F12): regras fixas em `financas/alerta.go` (meta estourada, 80% da meta,
    categoria 50% acima da média de 3 meses, compra 3 vezes a mediana da categoria), `GET
    /api/alertas`, ferramenta `alertas_do_mes` no chat, cartão no Dashboard e sino no topo. A
    decisão de **não** usar o LLM para decidir o que é alerta foi do assistente e está justificada
    em `docs/IA-RESPONSAVEL.md`.
  - **LGPD:** migration 012 (`consentiu_em`), aceite obrigatório no cadastro (também no fluxo do
    Google), página pública `/privacidade`, tela "Minha conta" com exportar (`GET
    /api/conta/exportar`) e apagar a conta (`DELETE /api/conta`, pede a senha de novo).
  - **Eval v2:** de 26 para 49 casos; grupos novos (contexto, alerta, sem dado, ação); alucinação
    medida como "valor que nenhuma ferramenta devolveu"; injeção que pede ação. A primeira execução
    deu 47/48 e achou um erro real: "quanto paguei de aluguel?" respondido com o total de Moradia.
    A descrição das ferramentas e o prompt foram ajustados, entrou um caso irmão para checar que a
    correção generaliza, e a segunda execução deu 49/49 ([docs/eval/README.md](eval/README.md)).
  - **Testes:** 14 testes no frontend (Vitest) na CI; testes das regras de alerta, da conta
    (handler e integração no MySQL), do aceite no Google, do lançamento manual repetido e do CSV de
    exemplo.
  - **Outros:** correção da issue #14 (segundo lançamento manual idêntico dava erro 500); app
    instalável (manifest e ícones); `docs/exemplos/exemplo-extrato-sintetico.csv` para quem
    avalia testar sem extrato próprio; hora das importações no fuso certo; react-router atualizado.
  - **Documentos:** `docs/entregas/C3-mvp.md`, `docs/IA-RESPONSAVEL.md`, `docs/IMPACTO.md`,
    `docs/impacto/QUESTIONARIO.md`, `docs/eval/README.md`, README e ROADMAP reescritos, SEGURANCA e
    NUVEM atualizados.
  - **Vídeo da C3** ([youtu.be/ein36x4laVw](https://youtu.be/ein36x4laVw)): montado pelo Claude Code com Playwright sobre o **site publicado** (conta de
    demonstração criada na hora com o arquivo sintético e apagada na última cena), cartões em HTML,
    narração sintética (voz Microsoft Maria) e ffmpeg.
- **O que o assistente errou ou deixou passar, e como apareceu:**
  - Uma segunda sessão do Claude Code, aberta por engano com o mesmo pedido, revisou o código dos
    alertas e achou um caso de borda: compra estornada no mesmo mês virava alerta, com o título
    cortado. Corrigido, com teste.
  - Relendo o próprio código, o assistente notou que o "Entrar com Google" criava conta sem o
    aceite do aviso de privacidade. Corrigido, com teste.
  - A gravação do vídeo mostrou a hora das importações 3 horas adiantada (o banco na nuvem marca
    em UTC) e um botão esticado na tela "Minha conta". Corrigidos.
  - O eval v2 achou o erro do aluguel descrito acima.
- **Verificação feita pelo assistente:** `gofmt`, `go vet`, testes (inclusive os de integração
  num MySQL local), lint, testes e build do frontend; CI verde; depois do deploy, teste de ponta a
  ponta em produção com uma conta descartável (cadastro, alertas, exportação, apagar a conta). As
  respostas das duas execuções do eval v2 foram lidas uma a uma pelo assistente.
- **O que o assistente não tinha como saber e escreveu a partir do que o autor disse em sessões
  anteriores:** que o uso real é de uma família e que o piloto com outras famílias não aconteceu
  (`docs/IMPACTO.md`). **Conferir antes de entregar.**
- **Revisão humana:** _(preencher: ler `docs/IMPACTO.md` e `docs/IA-RESPONSAVEL.md`, assistir ao
  vídeo, conferir os integrantes do grupo em `docs/entregas/C3-mvp.md`)_

### 2026-12-03 — Fatura que não batia: limpeza da base, valor exato e período de 08 a 08
- **Quem:** Gabriel Dazilio Fanchiotti · **Ferramenta:** Claude Code (modelo Claude Fable 5.2)
- **Prompts (literais; a credencial do banco, que veio junto no segundo, foi omitida):**
  > uma duvida
  > tu consegue limpar o banco de dados para eu importar novamente para la os csvs
  > pq os valores realmente nao estao batendo cara
  > [...] acho q ele nao atualiza qnd eu pago a fatura antes

  > limpe e vou te mandar jaja o csv de setembro ate hj
  > lembra da parada da minha fatura ser do dia 08 ate o outro dia 08 do mes
  > quero q adicione um caixinha com o valor exato da minha fatura
  > consegue ajustsar isso e limpar o banco do gabriel la no mysql?
  > da uma olhada no downloads tem do mes 09 ate o mes 02/27
- **Diagnóstico antes de apagar:** o assistente passou os seis CSVs (setembro/26 a fevereiro/27)
  pelo importador do site, sem banco, e comparou com o banco de produção em modo leitura. A
  suspeita do autor (pagamento antecipado) não era a causa: os pagamentos estavam lá. A causa era
  novembro, gravado em parte como "Nubank" e em parte como "Nubank Cartão" numa importação de
  30/10, com os dois estornos em dobro e compras repetidas. Isso deixava a fatura de novembro, e o
  saldo levado para dezembro, R$ 159,19 abaixo do certo.
- **O que foi feito no banco de produção, com a credencial que o autor forneceu:** cópia de
  segurança de tudo da família em arquivos locais fora do git; apagados só os lançamentos, o
  histórico de importação e a lista de linhas removidas da família do autor (categorias, metas,
  regras, investimentos, usuários e as outras famílias não foram tocados); os seis CSVs
  reimportados **pela API do próprio site**, com uma sessão temporária do autor criada e apagada
  em seguida, para valerem as mesmas regras de quem importa pela tela; e as categorias escolhidas
  à mão devolvidas a partir do backup (5 de 362 precisaram; as outras a importação já acertou
  pelas regras).
- **Resultado no código:** `financas.PeriodoFatura` (do dia 8 do mês anterior ao dia 7);
  `/api/fatura` passa a devolver o período, o fechamento, o vencimento e a fatura aberta;
  caixa "Fatura do cartão" no topo do Dashboard com o valor que falta pagar; na visão por fatura o
  Dashboard abre na fatura aberta e o cabeçalho diz o período; migration 013 e `PUT /api/fatura`
  para acertar a diferença com o valor do app (saldo de antes da primeira fatura importada).
- **Limite que continua:** o site só sabe de um pagamento quando o CSV novo é importado.
- **Revisão humana:** _(preencher: conferir o valor da fatura de dezembro com o app)_
