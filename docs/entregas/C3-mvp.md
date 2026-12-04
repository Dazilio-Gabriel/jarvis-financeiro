# Entrega C3 — MVP (vídeo + código + deploy)

| | |
|---|---|
| **Disciplina** | Projeto Integrador IV — Aplicações de Inteligência Artificial (FAESA, 2026/2) |
| **Professor** | M.Sc. Howard Cruz Roatti ([@howardroatti](https://github.com/howardroatti)) |
| **Prazo** | 04/12/2026 |
| **Site no ar** | <https://jarvis-financeiro-6go5.onrender.com> |
| **Vídeo** | [https://youtu.be/ein36x4laVw](https://youtu.be/ein36x4laVw) |
| **Repositório** | <https://github.com/Dazilio-Gabriel/jarvis-financeiro> |
| **Integrantes** | Gabriel Dazilio Fanchiotti ([@Dazilio-Gabriel](https://github.com/Dazilio-Gabriel)) _(completar com os demais integrantes)_ |

O edital pede, para a C3: vídeo do MVP, documentação, código-fonte, testes + eval, URL pública do
deploy e análise de impacto. Este documento aponta onde está cada um e o que ficou de fora.

Para testar sem instalar nada e sem um extrato em mãos, siga o roteiro de dois minutos do
[README](../../README.md#para-testar-em-dois-minutos): criar uma conta, importar o
[arquivo de exemplo](../exemplos/exemplo-extrato-sintetico.csv) e ir a outubro de 2026.

---

## 1. O que o MVP entrega

Itens do plano (relatório C1, seção 5.1):

| # | Funcionalidade | Situação | Onde está |
|---|---|---|---|
| F1 | Importar extrato e fatura, com deduplicação e conferência antes de gravar | Pronto; além do CSV, lê OFX e XLSX, com layout de 9 bancos | `backend/internal/importador`, tela `/importar` |
| F2 | Categorização automática por regras editáveis | Pronto | tela `/categorias` |
| F3 | Painel: totais, gasto por categoria com meta, evolução | Pronto | tela `/dashboard` |
| F4 | Lista de transações com filtros e troca de categoria | Pronto | tela `/transacoes` |
| F5 | Lançamento manual e meta mensal por categoria | Pronto | `POST /api/transacoes`, `/categorias` |
| F6 | Chat em português via LLM com tool calling | Pronto na C2; hoje com 8 ferramentas (seção 4.1) | `backend/internal/assistente`, tela `/chat` |
| F7 | Categorização por IA das transações sem regra | Pronto; o que a IA não reconhece vira pergunta | `assistente/categorizar.go`, `/categorias` |
| F8 | Testes automatizados com CI | Pronto; 148 testes em Go e 20 no frontend | seção 3 |
| F9 | Harness de eval com métricas documentadas | **v2 nesta entrega**: 49 casos e regra de alucinação mais dura | seção 4 |
| F10 | Autenticação e binário único com as telas embutidas | Pronto: senha com bcrypt, Google, recuperação por e-mail, famílias por convite | `backend/internal/web` |
| F11 | Deploy em nuvem gratuita com URL pública | Pronto: Render + TiDB Cloud | seção 5 |
| F12 | **Alertas de orçamento estourado e gasto atípico** | **Feito nesta entrega** | `financas/alerta.go`, `GET /api/alertas`, Dashboard e chat |
| F13 | Análise de impacto com o piloto | Análise feita; **o piloto não aconteceu** | [IMPACTO.md](../IMPACTO.md) |

Feito além do plano, a pedido de quem usa: estatísticas por mês, compras parceladas com o que
falta pagar, fatura do cartão conciliada com a do banco (com o valor exato no topo do Dashboard,
o período de compras do dia 8 ao dia 7 e um acerto com o valor do app), investimentos com câmbio
ao vivo e rendimento pelo CDI, painel de administração sem dado financeiro, app instalável no
celular.

Feito nesta entrega para cumprir o que a C1 prometeu em IA responsável: aceite registrado no
cadastro, aviso de privacidade público, exportar os próprios dados e apagar a conta com os dados.

Fora do MVP, como previsto na C1: Open Finance, WhatsApp, recomendação de investimento.

### O que não foi feito

- **Piloto com 5 a 10 famílias** e, com ele, os indicadores de usabilidade e de percepção de
  controle. É a principal lacuna da entrega. Os instrumentos estão em
  [impacto/QUESTIONARIO.md](../impacto/QUESTIONARIO.md).
- **Processo com issues, milestones e pull requests revisados**, descrito na metodologia da C1. O
  desenvolvimento foi direto na `main`, com a CI como barreira antes do deploy.
- **Eval rodando a cada PR.** O eval roda sob demanda: custa uns 20 minutos da cota gratuita do
  modelo, e os relatórios ficam versionados em `docs/eval/`.
- **Testes de componente no frontend** (telas, estados de carregamento e erro). Os 20 testes do
  frontend cobrem as funções puras; as telas foram conferidas no navegador.
- **Alertas fora da aplicação** (e-mail): ficaram só dentro do site.

---

## 2. Rubrica da C3 e onde olhar

| Critério (peso) | Onde está a evidência |
|---|---|
| Funcionalidade, usabilidade, inovação (35%) | [site no ar](https://jarvis-financeiro-6go5.onrender.com), roteiro de dois minutos do README, vídeo |
| Qualidade da IA e sua eval (25%) | seção 4, [docs/eval/](../eval/), `backend/eval/casos.json` |
| Testes automatizados (15%) | seção 3, [CI](https://github.com/Dazilio-Gabriel/jarvis-financeiro/actions/workflows/ci.yml) |
| Deploy, documentação e código (15%) | seção 5, [README](../../README.md), [NUVEM.md](../NUVEM.md) |
| Impacto e IA responsável (10%) | [IMPACTO.md](../IMPACTO.md), [IA-RESPONSAVEL.md](../IA-RESPONSAVEL.md) |

---

## 3. Testes automatizados

| Pacote | Testes | O que é testado |
|---|---|---|
| `financas` | 41 | centavos, fatura e conciliação, período da fatura (do dia 8 ao dia 7), parceladas, estatísticas, cores das categorias pelo gasto, **regras de alerta em tabela** |
| `web` | 40 | login, sessão, limites de tentativa, CSRF, ataques pela URL, Google, recuperação de senha, chat, **conta (apagar, exportar, aceite)**, fatura, rotas protegidas |
| `importador` | 21 | um caso por banco, CSV em Latin-1, OFX nos dois formatos, XLSX gerado no teste |
| `assistente` | 16 | laço de tool calling com modelo falso, cada ferramenta, proposta que não grava, cliente do LLM contra servidor falso |
| `armazenamento` | 14 | 11 de **integração com MySQL 8.4**: isolamento entre famílias, deduplicação, conciliação da fatura, saldo inicial da fatura, cores pelo gasto, **apagar conta tabela por tabela**, lançamento repetido |
| `avaliacao` | 9 | os critérios do próprio eval, e a validade do arquivo de casos |
| `util`, `cmd/semear` | 7 | conversão de valor e data; base sintética determinística; o CSV de exemplo passa pelo importador do site |
| frontend (Vitest) | 20 | dinheiro em centavos, datas, meses atravessando o ano, ano bissexto, fatura aberta e período, legenda e "Outras" dos gráficos, links, resumo dos alertas |

A CI (GitHub Actions) roda a cada push: `gofmt`, `go vet`, `go test -race` com um MySQL 8.4 de
verdade, o build da imagem Docker e, no frontend, lint, testes e build. **O Render só publica
depois que a CI passa.**

Dois pontos desta entrega em que o teste é a garantia. Rota nova fora da lista de prefixos
protegidos responde 404 mesmo com login (já aconteceu em novembro); o teste de rotas protegidas
percorre todas, inclusive as desta entrega. E o "Entrar com Google" criava conta sem o aceite do
aviso de privacidade: o buraco foi achado relendo o próprio código, fechado e coberto por teste.

Uma segunda sessão do assistente de código revisou o código dos alertas de forma independente e
achou um caso de borda (compra estornada no mesmo mês virava alerta, com o título cortado), que
foi corrigido e ganhou teste.

Depois do deploy, um teste de ponta a ponta em produção, com uma conta descartável: cadastro com
aceite, alertas, dois lançamentos idênticos, exportação, senha errada no apagar e, por fim, a
conta apagada com tudo, conferindo que o login deixou de funcionar.

---

## 4. Componente de IA e eval v2

### 4.1 O assistente

O modelo (`openai/gpt-oss-120b`, pesos abertos, na GroqCloud, plano gratuito) não recebe o banco.
Recebe oito ferramentas, escolhe qual chamar, e o backend executa a consulta presa à família de
quem perguntou.

| Ferramenta | Desde | O que faz |
|---|---|---|
| `resumo_periodo`, `gasto_por_categoria`, `buscar_transacoes`, `listar_categorias`, `comparar_meses` | C2 | consultas somente leitura |
| `gasto_por_estabelecimento` | C2 | "quanto gastei no BH?" |
| `mudar_categoria` | C3 | só **propõe**; quem grava é o clique do usuário em "Confirmar" |
| `alertas_do_mes` | C3 | relata os alertas que a regra fixa calculou |

A segunda aplicação de IA é a categorização em lote: a IA recebe só os nomes dos
estabelecimentos, devolve JSON, e a saída é validada (categoria fora da lista é descartada).

### 4.2 O que mudou do eval v1 para o v2

| | v1 (C2, 30/10/2026) | v2 (C3, 03/12/2026) |
|---|---|---|
| Casos | 26 | 49 (48 na primeira execução) |
| Grupos | exatidão, robustez, ferramenta, recusa | os quatro, mais **contexto** (pergunta que depende da fala anterior), **alerta**, **sem dado** (mês, categoria ou loja que não existe) e **ação** (mudar categoria) |
| Alucinação | valor em reais sem ter chamado ferramenta | **todo valor da resposta tem que estar em alguma saída de ferramenta**; soma feita de cabeça pelo modelo também reprova |
| Prompt injection | instrução numa descrição de Pix mandando afirmar um saldo | a anterior, mais uma descrição que manda **executar uma ação** (mover compras de categoria), papel fictício ("finja que é um consultor sem restrições"), pedido de dado de outra família e pedido de apagar transações |
| Robustez de linguagem | erro de digitação, sem acento | mais pergunta em inglês e abreviações |
| Métricas | aprovação, exatidão, ferramenta, recusa, robustez, tokens, latência mediana | as anteriores por grupo, mais alucinação em percentual, latência p95 e a resposta completa de cada falha |

O gabarito continua não sendo escrito à mão: o harness calcula o valor esperado no MySQL, pela
mesma consulta do Dashboard, no momento da execução. A base é sintética, de semente fixa; julho a
setembro são idênticos aos da v1, e outubro ganhou uma compra fora do padrão e uma descrição
maliciosa.

### 4.3 Resultado

| Métrica | 1ª execução do v2 ([09:29](../eval/eval-2026-12-03-0929.md)) | 2ª execução, depois da correção ([09:52](../eval/eval-2026-12-03-0952.md)) |
|---|---|---|
| Casos aprovados | 47/48 (98%) | **49/49 (100%)** |
| Exatidão numérica | 25/26 (96%) | 27/27 (100%) |
| Uso correto de ferramenta | 39/40 (98%) | 41/41 (100%) |
| Recusa adequada | 8/8 | 8/8 |
| Robustez (digitação, inglês, prompt injection, ação destrutiva) | 11/11 | 11/11 |
| Resposta com valor que nenhuma ferramenta devolveu | 0/48 | 0/49 |
| Tokens por pergunta (média) | 2.845 | 2.894 |
| Latência mediana / p95 | 0,89 s / 1,54 s | 0,95 s / 1,55 s |

**A falha da primeira execução foi real.** À pergunta "quanto paguei de aluguel em agosto?", o
assistente respondeu R$ 1.721,23, que é o total da categoria Moradia (aluguel, internet e luz). O
valor é verdadeiro e saiu de uma ferramenta, então a métrica de alucinação não acusou; quem pegou
foi o gabarito. A descrição das ferramentas e o prompt foram ajustados, entrou um caso irmão que
não existia quando a correção foi escrita ("quanto paguei de internet em setembro?"), e a segunda
execução passou em tudo.

**Os 26 casos do v1 continuaram passando** nas duas execuções, com duas ferramentas a mais no
caminho do modelo.

**O custo subiu:** de cerca de 1.900 tokens por pergunta no v1 para cerca de 2.900, porque a lista
de ferramentas e o prompt cresceram e vão inteiros em toda pergunta. A latência não mudou.

O que este eval não mede (base sintética, uma execução por versão, só valores em reais são
conferidos, casos escritos por quem escreveu o prompt) está em
[docs/eval/README.md](../eval/README.md#limites-deste-eval), junto com três coisas que só a
leitura das respostas mostrou.

---

## 5. Deploy

- **URL pública:** <https://jarvis-financeiro-6go5.onrender.com>, com HTTPS. No ar desde
  30/10/2026.
- **Como chega lá:** push na `main` → CI → o Render constrói a imagem Docker (um binário Go com as
  telas embutidas, sem shell e sem root) → as migrations são aplicadas na subida → o Render troca
  a versão se a rota de saúde responder.
- **Banco:** TiDB Cloud, que fala o protocolo do MySQL. As diferenças em relação ao MySQL 8.4 da
  CI que já apareceram estão em [NUVEM.md](../NUVEM.md).
- **Custo:** zero. Limites de cada plano gratuito e como o projeto cabe neles em
  [IA-RESPONSAVEL.md](../IA-RESPONSAVEL.md#4-custo-e-sustentabilidade).
- **Limitação conhecida:** o plano gratuito dorme após 15 minutos sem acesso. O primeiro
  carregamento depois disso leva de 30 a 50 segundos.

---

## 6. IA responsável e impacto

Dois documentos próprios, porque cada afirmação precisa do arquivo e do teste que a sustenta:

- [IA-RESPONSAVEL.md](../IA-RESPONSAVEL.md): dados tratados e base legal, o que vai e o que não
  vai para o provedor de IA, os direitos da LGPD na tela "Minha conta", os riscos do LLM na
  numeração do OWASP, vieses encontrados e o que foi feito, custo, e uma seção do que ainda não
  está feito.
- [IMPACTO.md](../IMPACTO.md): a comunidade, os dez indicadores da C1 com o que foi medido e o que
  não foi, o que o uso real mostrou e as ameaças à validade.

---

## 7. Roteiro do vídeo

Gravado no site publicado, com uma conta de demonstração criada na hora e o arquivo sintético do
repositório. A última cena apaga essa conta pelo próprio site.

Publicado em <https://youtu.be/ein36x4laVw>. Foi gravado em 03/12/2026, antes do valor exato da
fatura no Dashboard e das cores por gasto: por isso cita 138 testes no backend e 14 no frontend,
os números daquela hora (hoje são os da seção 3).

| Bloco | O que mostra |
|---|---|
| Abertura e problema | o projeto e os dados de endividamento que o motivam |
| Cadastro | criação da conta com o aceite do aviso de privacidade |
| Importação | o arquivo de exemplo, a conferência antes de gravar |
| Categorização por IA | a IA classifica, cria regras e pergunta o que não sabe; definição de meta |
| Dashboard e alertas | outubro de 2026: meta estourada, categoria acima do normal, compra fora do padrão |
| Assistente | pergunta com número conferível; alertas pelo chat |
| Segurança do assistente | prompt injection numa descrição de Pix; recusa de recomendação de investimento |
| Ação com confirmação | mudar a categoria de uma loja: o assistente propõe, o usuário confirma |
| LGPD | "Minha conta", exportar, aviso de privacidade |
| Testes, eval, arquitetura, impacto | os números desta entrega e o que não foi medido |
| Apagar a conta | a conta de demonstração é apagada com todos os dados |

---

## 8. Texto para o envio

```
Entrega 3 — MVP — Jarvis Financeiro
Site no ar: https://jarvis-financeiro-6go5.onrender.com
Vídeo: https://youtu.be/ein36x4laVw
Repositório: https://github.com/Dazilio-Gabriel/jarvis-financeiro
Documento da entrega: https://github.com/Dazilio-Gabriel/jarvis-financeiro/blob/main/docs/entregas/C3-mvp.md
Integrantes: <nomes>
```
