package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/financas"
	"github.com/Dazilio-Gabriel/jarvis-financeiro/internal/importador"
)

// a base do eval tem que ser a mesma em toda execucao: e ela que torna v1 e v2 comparaveis
func TestGerarEDeterministico(t *testing.T) {
	laUma, laOutr := gerar(map[string]int64{}), gerar(map[string]int64{})
	if len(laUma) != len(laOutr) || len(laUma) < 150 {
		t.Fatalf("tamanhos %d e %d", len(laUma), len(laOutr))
	}
	for i := range laUma {
		if laUma[i].Data != laOutr[i].Data || laUma[i].Descricao != laOutr[i].Descricao || laUma[i].Valor != laOutr[i].Valor {
			t.Fatalf("linha %d mudou entre duas geracoes: %+v / %+v", i, laUma[i], laOutr[i])
		}
	}
}

// o CSV de exemplo (docs/exemplos) e para o professor importar pela tela: tem que entrar inteiro,
// pelo mesmo importador que o site usa, com os mesmos valores da base do eval
func TestCSVDeExemploEntraNoImportadorDoSite(t *testing.T) {
	lcArqu := filepath.Join(t.TempDir(), "base.csv")
	laOrig := gerar(map[string]int64{})
	if err := gravarCSV(lcArqu, laOrig); err != nil {
		t.Fatal(err)
	}
	laDado, err := os.ReadFile(lcArqu)
	if err != nil {
		t.Fatal(err)
	}

	loArq := importador.NovoArquivo("base.csv", laDado, "", "", importador.Auto)
	laTran, err := loArq.Importar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(loArq.Erros) != 0 {
		t.Fatalf("linhas recusadas: %v", loArq.Erros)
	}
	if len(laTran) != len(laOrig) {
		t.Fatalf("importou %d de %d lancamentos", len(laTran), len(laOrig))
	}
	if loArq.Detectado != importador.Conta {
		t.Errorf("com salario e gasto no mesmo arquivo e extrato de conta, detectou %q", loArq.Detectado)
	}

	var lnOrig, lnImpo, lnEntr financas.Centavos
	for _, loTran := range laOrig {
		lnOrig += loTran.Valor
	}
	for _, loTran := range laTran {
		lnImpo += loTran.Valor
		if loTran.Tipo == financas.Credito {
			lnEntr += loTran.Valor
		}
	}
	if lnOrig != lnImpo {
		t.Errorf("a soma mudou na ida e volta pelo CSV: %d -> %d", lnOrig, lnImpo)
	}
	if lnEntr == 0 {
		t.Error("os salarios entraram como gasto")
	}
}
