package armazenamento

import (
	"context"
	"errors"
	"testing"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
)

// Issue #14: o segundo lancamento manual identico batia no indice unico e virava erro 500
func TestIntegracaoLancamentoManualIdentico(t *testing.T) {
	loFami := abrirTeste(t).Familia(1)
	ctx := context.Background()

	novo := func() *financas.Transacao {
		return &financas.Transacao{Data: dia(20), Descricao: "CAFE DA ESQUINA", Valor: -348, Tipo: financas.Debito, Fonte: "teste"}
	}

	// pessoa digitando: dois cafes iguais no mesmo dia sao dois gastos
	loPrim, loSegu := novo(), novo()
	if err := loFami.InserirRepetindo(ctx, loPrim); err != nil {
		t.Fatal(err)
	}
	if err := loFami.InserirRepetindo(ctx, loSegu); err != nil {
		t.Fatalf("segundo cafe identico: %v", err)
	}
	if loPrim.ID == loSegu.ID || loPrim.HashExterno == loSegu.HashExterno {
		t.Errorf("os dois cafes viraram o mesmo lancamento: %d/%d", loPrim.ID, loSegu.ID)
	}
	loResu, err := loFami.Resumo(ctx, dia(20), dia(20))
	if err != nil {
		t.Fatal(err)
	}
	if loResu.Saidas != 696 {
		t.Errorf("saidas do dia = %d, esperado os dois cafes (696)", loResu.Saidas)
	}

	// o primeiro tem o mesmo hash que a importacao gera: o extrato do banco nao traz o cafe de novo
	loImpo := novo()
	loImpo.GerarHash()
	if loImpo.HashExterno != loPrim.HashExterno {
		t.Error("o lancamento manual tem que deduplicar com a linha do extrato")
	}

	// automacao: a mesma chamada repetida e recusada com erro proprio, que a API traduz em 409
	if err := loFami.Inserir(ctx, novo()); !errors.Is(err, ErrTransacaoRepetida) {
		t.Errorf("repetida pela integracao: %v", err)
	}
}
