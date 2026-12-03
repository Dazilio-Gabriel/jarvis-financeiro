import { useEffect } from 'react'

/** Data da ultima mudanca no texto. Mudou o que o sistema guarda ou para quem manda: muda aqui. */
export const VERSAO_AVISO = '02/12/2026'

/**
 * Aviso de privacidade (LGPD). Pagina publica: quem ainda nao tem conta precisa conseguir ler
 * antes de aceitar. O texto descreve o que o codigo faz hoje; nao prometer aqui o que nao existe.
 */
export default function Privacidade() {
  useEffect(() => {
    document.title = 'Aviso de privacidade · Jarvis Financeiro'
  }, [])

  return (
    <div className="privacidade">
      <article className="cartao privacidade-texto">
        <a className="marca" href="/">
          <img src="/favicon.svg" alt="" width="36" height="36" />
          <span>
            <b>Jarvis</b>
            <small>Financeiro</small>
          </span>
        </a>

        <span className="rotulo">Lei 13.709/2018 (LGPD) · versão de {VERSAO_AVISO}</span>
        <h1>Aviso de privacidade</h1>
        <p>
          O Jarvis Financeiro é um trabalho acadêmico do Projeto Integrador IV da FAESA, sem fins comerciais. Ele
          organiza os gastos da sua família a partir dos extratos que você importa. Este aviso diz, sem juridiquês, o
          que fica guardado, para que serve, para onde vai e como você apaga tudo.
        </p>

        <h2>O que guardamos</h2>
        <ul>
          <li>
            <b>Conta:</b> nome, e-mail, a data em que você aceitou este aviso e a data do último acesso. A senha nunca
            é guardada: fica só um embaralhamento dela (bcrypt), que não pode ser desfeito.
          </li>
          <li>
            <b>Lançamentos:</b> de cada linha do extrato ou da fatura, a data, a descrição, o valor, a categoria, o
            nome que você deu à conta ou ao cartão e a pessoa que gastou.
          </li>
          <li>
            <b>O que você cadastra:</b> metas por categoria, regras de categorização, caixinhas e contas com os saldos
            que você informar.
          </li>
          <li>
            <b>Uso do assistente:</b> quantas perguntas você fez por dia e quantos tokens elas consumiram. O texto das
            conversas não é guardado no servidor.
          </li>
        </ul>

        <h2>O que não guardamos</h2>
        <ul>
          <li>Senha do banco, número de cartão, agência ou conta. O sistema nunca pede e não se conecta ao seu banco.</li>
          <li>
            O arquivo que você importa. Ele é lido na hora e descartado; ficam só os lançamentos tirados dele.
          </li>
          <li>Cookies de propaganda ou de rastreamento. Há um único cookie, o que mantém você logado.</li>
        </ul>

        <h2>Para que usamos e com que base legal</h2>
        <p>
          Só para mostrar os seus gastos a você e à sua família e para responder às suas perguntas. A base legal é o
          seu <b>consentimento</b> (art. 7º, I, da LGPD), dado ao criar a conta. Você pode revogá-lo quando quiser,
          apagando a conta.
        </p>

        <h2>Quem mais vê os seus dados</h2>
        <ul>
          <li>
            <b>Sua família no sistema.</b> Quem entra com o seu código de convite vê e edita os mesmos lançamentos.
            Outras famílias não veem nada seu.
          </li>
          <li>
            <b>O provedor de inteligência artificial (GroqCloud).</b> Quando você pergunta algo ao assistente, vão a
            pergunta e o resultado das consultas necessárias para responder: totais e, no máximo, 20 lançamentos por
            consulta, com data, descrição e valor. Na categorização por IA vão só os nomes dos estabelecimentos. Seu
            nome e seu e-mail nunca são enviados, e a base inteira também não.
          </li>
          <li>
            <b>Hospedagem.</b> O site roda na Render e o banco de dados fica na TiDB Cloud, ambos em servidores nos
            Estados Unidos. É uma transferência internacional de dados, feita com o seu consentimento (art. 33, VIII).
          </li>
          <li>
            <b>E-mail (Brevo).</b> Só se você pedir o link de nova senha: seu nome e e-mail vão para o serviço que
            entrega a mensagem.
          </li>
          <li>
            <b>Google.</b> Só se você escolher entrar com o Google: recebemos de lá seu nome, seu e-mail e o
            identificador da conta.
          </li>
          <li>
            <b>O administrador do sistema.</b> O painel de administração mostra nome, e-mail, datas e contagem de uso,
            e nenhum dado financeiro. Como em qualquer sistema, quem administra o banco de dados tem acesso técnico a
            ele para manutenção.
          </li>
        </ul>
        <p>Nenhum dado é vendido nem usado para propaganda.</p>

        <h2>Por quanto tempo</h2>
        <p>
          Enquanto a conta existir. Ao apagar a conta, seus dados saem do banco na hora. Se outra pessoa ainda usa a
          mesma família, os lançamentos continuam com ela, porque também são dela.
        </p>

        <h2>Seus direitos, e onde exercer cada um</h2>
        <ul>
          <li>
            <b>Ver e levar os dados embora:</b> em Minha conta, o botão Exportar baixa um arquivo com tudo o que está
            guardado.
          </li>
          <li>
            <b>Corrigir:</b> categorias, metas, regras e saldos são editáveis nas próprias telas.
          </li>
          <li>
            <b>Apagar e revogar o consentimento:</b> em Minha conta, Apagar minha conta.
          </li>
          <li>
            <b>Tirar dúvidas ou reclamar:</b> abra um chamado em{' '}
            <a href="https://github.com/Dazilio-Gabriel/jarvis-financeiro/issues" target="_blank" rel="noreferrer">
              github.com/Dazilio-Gabriel/jarvis-financeiro
            </a>
            . Você também pode procurar a Autoridade Nacional de Proteção de Dados (ANPD).
          </li>
        </ul>

        <h2>Sobre o assistente</h2>
        <p>
          O assistente usa um modelo de linguagem e pode errar. Todo valor que ele informa vem de uma consulta ao seu
          banco, e a resposta mostra quais consultas foram feitas, para você conferir. Ele descreve os seus gastos; não
          recomenda investimento, empréstimo nem produto financeiro, e não substitui orientação profissional. Os
          alertas de orçamento e de gasto fora do padrão são calculados por regra fixa, sem inteligência artificial.
        </p>

        <p className="dica">
          Projeto acadêmico: o serviço pode ficar fora do ar ou ser encerrado ao fim da disciplina. Exporte seus dados
          se quiser guardá-los.
        </p>
        <a className="botao" href="/">
          voltar
        </a>
      </article>
    </div>
  )
}
