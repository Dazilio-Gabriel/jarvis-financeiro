# Análise de impacto

O edital pede que a solução se conecte a uma comunidade real, com indicadores de impacto e a
forma de medi-los. O [relatório C1](entregas/C1-relatorio.md) (seção 6) definiu a comunidade e dez
indicadores, de I1 a I10. Este documento diz, para cada um, **o que foi medido, como, e o que não
foi**.

## Resumo honesto

- **O piloto com 5 a 10 famílias, previsto para novembro, não aconteceu.** Em 03/12/2026 o banco de
  produção tem três contas: a do mantenedor, uma de teste e a de uma segunda pessoa, que criou a
  conta em 30/10, importou 24 lançamentos e acessou pela última vez em 04/11. O uso contínuo, com faturas reais de
  cartão desde 30/10/2026, é de uma família só, a do mantenedor.
- **O que foi medido** é o que não depende do piloto: qualidade do assistente (eval), tempo de
  resposta e cobertura da categorização automática numa fatura real.
- **O que não foi medido**: usabilidade (SUS), percepção de controle antes e depois, assinaturas
  esquecidas encontradas e intenção de continuar usando. Os
  [instrumentos](impacto/QUESTIONARIO.md) estão prontos; faltou aplicar.
- Por isso este documento **não afirma que o Jarvis reduz endividamento** nem que melhora o
  controle financeiro de famílias. Ele mostra que a ferramenta funciona, com que qualidade, e por
  que é plausível que ajude o público descrito.

---

## 1. A comunidade e o problema

Famílias trabalhadoras da Grande Vitória com renda de até 10 salários mínimos, que concentram os
gastos em cartão de crédito e Pix, têm mais de uma pessoa gastando da mesma renda e não mantêm
controle sistemático do orçamento.

| Dado público (levantado na C1, com as fontes na seção 11 do relatório) | Valor |
|---|---|
| Famílias brasileiras com dívidas (ago/2026, CNC/PEIC) | 82% |
| Famílias capixabas com dívidas (jul/2026, Fecomércio-ES) | 88% |
| Famílias capixabas endividadas com dívida no cartão de crédito | 93,8% (até 10 SM) |
| Capixabas inadimplentes | 31,5%, cerca de 1,28 milhão de pessoas |
| Brasileiros que associam educação financeira ao controle do orçamento doméstico (FEBRABAN) | 47% |

Dois pontos orientaram o que foi construído. O cartão de crédito é a origem dominante da dívida,
então a ferramenta precisa acertar a **fatura**: parcelas, estornos, o mês em que a compra pesa. E
quase metade das pessoas entende educação financeira como controle do dia a dia, então a
ferramenta **organiza e avisa**, e não ensina a investir.

---

## 2. Indicadores

| # | Indicador | Meta | Resultado | Situação |
|---|---|---|---|---|
| I1 | Famílias participantes do piloto | 5 a 10 | 1 família em uso contínuo (a do mantenedor); uma segunda experimentou por 5 dias; sem piloto estruturado | ❌ meta não atingida |
| I2 | Cobertura da categorização automática (regras + IA) | ≥ 85% | 79,5% na primeira passada sobre faturas reais (66 de 83 compras, em 30/10/2026); as outras 17 viraram pergunta ao usuário | 🟨 medido uma vez, abaixo da meta |
| I3 | Taxa de correção manual de categoria | ≤ 15% | não medido: o sistema não registra quando a categoria foi trocada à mão | ❌ falta instrumentar |
| I4 | Exatidão das respostas numéricas do assistente | ≥ 90% | 100% na execução final do eval v2 (27 de 27); 96% na primeira (25 de 26) | ✅ acima da meta, em base sintética |
| I5 | Taxa de alucinação | ≤ 5% | 0% nas duas execuções do eval v2 (nenhuma de 97 respostas trouxe valor que uma ferramenta não tivesse devolvido) | ✅ dentro da meta, em base sintética |
| I6 | Tempo para obter uma resposta | < 30 s | mediana de 0,95 s; 95% das respostas em até 1,55 s; a mais lenta, 2,64 s | 🟨 medido no sistema; falta a comparação com a planilha |
| I7 | Assinaturas ou gastos recorrentes esquecidos encontrados | ≥ 1 em 60% das famílias | não medido | ❌ depende do questionário |
| I8 | Percepção de controle financeiro (1 a 5) | aumento ≥ 1 ponto | não medido | ❌ depende do questionário antes e depois |
| I9 | Usabilidade (SUS) | ≥ 70 | não medido | ❌ depende do questionário |
| I10 | Intenção de continuar usando | ≥ 60% "sim" | não medido | ❌ depende do questionário |

### Como cada número foi obtido

**I2.** Em 30/10/2026, na primeira categorização por IA das faturas reais do mantenedor, 66 de 83
compras foram classificadas sem intervenção. As 17 restantes eram nomes de pessoas (Pix),
intermediadores de pagamento sem a loja e IOF, casos em que o correto é mesmo perguntar. Desde
então entraram regras por loja conhecida e a pergunta compra por compra para lojas que vendem de
tudo, mas a medição não foi repetida de forma controlada. O número vale para uma família e um
banco.

**I4 e I5.** Do [eval v2](eval/README.md): 49 perguntas sobre uma base sintética, com o gabarito
calculado por SQL no momento da execução. A alucinação segue a definição da C1 (número que não
pode ser derivado das ferramentas chamadas): toda resposta é varrida, e cada valor em reais
precisa estar em alguma saída de ferramenta. A base é sintética, de uma família fictícia; é uma
medida do assistente, não de uso real.

A primeira execução teve um erro que vale mais do que o número: perguntado quanto foi o aluguel, o
assistente respondeu com o total da categoria Moradia. O valor era verdadeiro e saiu de uma
ferramenta, então não conta como alucinação, mas é uma resposta errada para o usuário. Foi
corrigido e a segunda execução passou em tudo. Para uma família de verdade, esse tipo de erro
(valor certo para a pergunta errada) é o mais difícil de perceber.

**I6.** Latência medida no eval, do envio da pergunta à resposta completa. Vale um aviso: o
servidor gratuito dorme após 15 minutos sem acesso, e o primeiro carregamento do site depois disso
leva de 30 a 50 segundos. Para quem abre o site uma vez por dia, esse é o tempo que se sente. A
comparação com a mesma tarefa feita em planilha, com 3 participantes, não foi feita.

---

## 3. O que o uso real mostrou

Com uma família só, isto é relato, não medição. Serve para mostrar que a ferramenta encontra
coisas que a pessoa não via, que é a hipótese central do projeto. Tudo abaixo está registrado, com
data, em [USO-DE-IA.md](USO-DE-IA.md).

- **Parcelas em dobro.** Ao importar a fatura futura e depois a fatura aberta do mesmo mês, o
  banco muda a data de cada parcela, e todas entravam duas vezes. O usuário percebeu que "todas as
  compras parceladas estão em dobro"; o sistema passou a conciliar a fatura e removeu 18 linhas
  repetidas. Uma planilha alimentada à mão teria o mesmo erro, sem ninguém para avisar.
- **Fatura igual à do banco.** Depois da conciliação, a fatura de dezembro calculada pelo sistema
  ficou a R$ 0,05 da que o aplicativo do banco mostra. Bater com o banco é o que faz a pessoa
  confiar no resto.
- **Pagamento de fatura contado como renda.** Antes da correção, o pagamento da fatura e os
  estornos entravam como "entrada" e inflavam a renda do mês. O erro só apareceu porque havia dado
  real.
- **Loja que vende de tudo.** Compras no Mercado Livre caíam em "Mercado". Hoje cada compra em
  marketplace é perguntada.
- **"Os valores não estão batendo."** Em 03/12 o usuário reclamou que a fatura do site não era a
  do aplicativo, e desconfiou dos pagamentos antecipados. Eram duas coisas. Uma importação antiga
  tinha gravado parte de novembro com outro nome de cartão, com estornos em dobro, e isso
  contaminava o saldo levado para dezembro. E o número em destaque na tela era "você gastou", que
  não cai quando a fatura é paga. A base foi limpa e reimportada, e o Dashboard passou a mostrar
  no topo o valor exato da fatura, com o período de compras (do dia 8 ao dia 7) e um campo para
  acertar com o valor do aplicativo. O defeito mostra o limite de uma ferramenta que depende de
  importação manual: ela só sabe do pagamento quando alguém traz o arquivo novo.
- **O que o usuário pediu em seguida:** ver as compras parceladas e quanto ainda falta pagar, e
  ver o mês pela data da compra ou pela fatura. Os dois pedidos são sobre o cartão de crédito, o
  mesmo ponto que os dados da PEIC apontam como origem da dívida.

---

## 4. Impacto potencial na comunidade

Esta seção é análise, não resultado. Liga o que o sistema faz ao problema medido na seção 1.

| Problema da comunidade | O que o Jarvis oferece | O que falta para afirmar impacto |
|---|---|---|
| A dívida nasce no cartão, e a fatura é difícil de ler (parcelas, estornos, mês de fechamento) | Fatura conciliada com a do banco, tela de parceladas com o que ainda falta pagar, projeção das próximas faturas | Medir se as famílias passam a saber o valor da próxima fatura antes de ela fechar (pergunta C3 do questionário) |
| O orçamento estoura sem aviso | Meta por categoria, alerta aos 80% e no estouro, alerta de gasto fora do padrão | Medir se o alerta muda o comportamento no mês seguinte |
| Planilha manual é abandonada em semanas | Importação do arquivo que o banco já exporta, categorização por regras e IA | Medir quantas famílias continuam importando depois de um mês (I10) |
| Aplicativos pedem a senha do banco | Nenhuma credencial bancária; só o arquivo exportado pelo próprio usuário | — |
| "Dá para comprar isso este mês?" não tem resposta num gráfico | Perguntas em português, com o número vindo do banco de dados | Medir a confiança nas respostas (pergunta 9 do questionário) |

**Barreiras que o projeto não remove.** Exportar o extrato exige achar a opção no aplicativo do
banco, o que já afasta parte do público; a tela de importação tem um guia por banco, mas isso não
foi testado com pessoas de fora. O sistema foi afinado para um banco (Nubank), e os layouts de
Inter e XP foram escritos a partir do formato público, sem arquivo real. Quem não tem cartão nem
conta digital fica de fora.

---

## 5. Ameaças à validade

- **Uma família, e é a de quem desenvolveu.** O usuário conhece o sistema, tolera defeitos e
  conserta o que incomoda. Nada daqui se generaliza.
- **A única pessoa de fora parou em cinco dias, e não se sabe por quê.** É o dado mais próximo do
  indicador I10 que existe, aponta na direção contrária da meta e não foi investigado.
- **Sem medida antes e depois e sem grupo de comparação.** Mesmo com mais famílias, o desenho
  previsto mede percepção, não endividamento.
- **Eval em base sintética.** Descrições de extrato reais são mais sujas do que as geradas. O
  teste de categorização com fatura real (I2) foi pior do que a base sintética sugeriria.
- **Um modelo, um provedor, um dia.** O resultado do eval é de uma execução; modelos mudam, e a
  Groq já tirou do catálogo o modelo usado no começo do projeto.

---

## 6. O que fazer para medir de verdade

1. Aplicar o [questionário inicial](impacto/QUESTIONARIO.md) a pelo menos 5 famílias e o final
   depois de duas semanas de uso. Isso responde a I1, I7, I8, I9 e I10.
2. Registrar no banco quando uma categoria é trocada à mão (sem guardar a descrição), para I3.
3. Repetir a medição de I2 a cada importação, somando o que entrou categorizado por regra, por
   loja conhecida e por IA.
4. Fazer a tarefa cronometrada de I6 com 3 pessoas: a mesma pergunta pelo método atual delas e
   pelo assistente.
