import { useState } from 'react'
import { apagarConta, URL_EXPORTAR_DADOS, type Usuario } from '../api'
import { Cabecalho, Cartao } from '../componentes/Base'
import { VERSAO_AVISO } from './Privacidade'

const dataHora = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'long', timeStyle: 'short' })

/** Minha conta: os direitos da LGPD num lugar so (ver, levar embora e apagar os proprios dados). */
export default function Conta({ usuario, aoApagar }: { usuario: Usuario; aoApagar: () => void }) {
  return (
    <>
      <Cabecalho
        rotulo="Conta · privacidade e dados"
        titulo={<em>{usuario.nome}</em>}
        sub={`${usuario.email} · ${usuario.familia}`}
      />

      <Cartao titulo="Privacidade" indice={0}>
        <p className="conta-texto">
          O Jarvis guarda seu nome e e-mail, os lançamentos que você importa ou digita, suas metas, regras e
          investimentos cadastrados. Não guarda senha de banco, número de cartão nem o arquivo importado.
        </p>
        <p className="conta-texto">
          {usuario.consentiu_em
            ? `Você aceitou o aviso de privacidade em ${dataHora.format(new Date(usuario.consentiu_em))}.`
            : 'Sua conta é anterior ao aviso de privacidade; vale a leitura.'}{' '}
          <a href="/privacidade" target="_blank" rel="noreferrer">
            Ler o aviso (versão de {VERSAO_AVISO})
          </a>
        </p>
      </Cartao>

      <Cartao titulo="Exportar meus dados" indice={1}>
        <p className="conta-texto">
          Baixa um arquivo JSON com tudo o que está guardado da sua família: lançamentos, categorias, metas, regras,
          investimentos e membros. Serve para conferir o que temos ou para levar para outro sistema.
        </p>
        {/* link e nao fetch: o navegador salva o arquivo sozinho e manda o cookie da sessao */}
        <a className="botao primario conta-acao" href={URL_EXPORTAR_DADOS} download>
          baixar meus dados
        </a>
      </Cartao>

      <ApagarConta usuario={usuario} aoApagar={aoApagar} />
    </>
  )
}

function ApagarConta({ usuario, aoApagar }: { usuario: Usuario; aoApagar: () => void }) {
  const [aberto, setAberto] = useState(false)
  const [valor, setValor] = useState('')
  const [erro, setErro] = useState('')
  const [enviando, setEnviando] = useState(false)

  // a conta do dono guarda a familia 1 e o painel: o servidor tambem recusa
  if (usuario.admin) {
    return (
      <Cartao titulo="Apagar minha conta" indice={2}>
        <p className="conta-texto">
          Esta é a conta de administração do sistema e não pode ser apagada por aqui.
        </p>
      </Cartao>
    )
  }

  async function enviar(e: React.FormEvent) {
    e.preventDefault()
    setErro('')
    setEnviando(true)
    try {
      await apagarConta(usuario.tem_senha ? { senha: valor } : { confirmacao: valor })
      aoApagar()
    } catch (err: unknown) {
      setErro(err instanceof Error ? err.message : 'não foi possível apagar a conta')
      setEnviando(false)
    }
  }

  return (
    <Cartao titulo="Apagar minha conta" indice={2} className="conta-perigo">
      <p className="conta-texto">
        Apaga a sua conta e revoga o consentimento. Se você é a única pessoa da família, <b>todos os lançamentos,
        categorias, metas, regras e investimentos são apagados junto</b>. Se outra pessoa ainda usa a mesma família, os
        dados continuam com ela. <b>Não tem como desfazer</b>: exporte antes se quiser guardar uma cópia.
      </p>

      {!aberto ? (
        <button className="botao perigo conta-acao" onClick={() => setAberto(true)}>
          quero apagar minha conta
        </button>
      ) : (
        <form onSubmit={enviar} className="conta-form">
          <label className="campo">
            <span>{usuario.tem_senha ? 'Sua senha, para confirmar' : `Digite ${usuario.email} para confirmar`}</span>
            <input
              type={usuario.tem_senha ? 'password' : 'email'}
              value={valor}
              onChange={(e) => setValor(e.target.value)}
              autoComplete={usuario.tem_senha ? 'current-password' : 'off'}
              required
              autoFocus
            />
          </label>
          {erro && <p className="entrar-erro">{erro}</p>}
          <div className="conta-botoes">
            <button className="botao perigo" disabled={enviando || !valor}>
              {enviando ? 'apagando…' : 'apagar para sempre'}
            </button>
            <button
              type="button"
              className="botao"
              disabled={enviando}
              onClick={() => {
                setAberto(false)
                setValor('')
                setErro('')
              }}
            >
              cancelar
            </button>
          </div>
        </form>
      )}
    </Cartao>
  )
}
