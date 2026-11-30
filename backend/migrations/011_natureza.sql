-- Natureza do lancamento: o que nao e gasto nem renda.
--   pagamento: "Pagamento recebido" na fatura, "Pagamento de fatura" na conta. Contar como renda
--              (ou, na conta, como gasto de novo) inflava entradas e saidas.
--   estorno:   credito no cartao (estorno, Credito/Deposito de Confianca). Abate o gasto do mes.
-- A importacao grava a natureza; aqui so o que ja estava no banco, pela descricao.
ALTER TABLE transacoes ADD COLUMN natureza VARCHAR(12) NOT NULL DEFAULT '' AFTER tipo;

UPDATE transacoes SET natureza = 'pagamento'
WHERE descricao LIKE 'Pagamento recebido%' OR descricao LIKE 'Pagamento de fatura%'
   OR descricao LIKE 'Pagamento da fatura%';

UPDATE transacoes SET natureza = 'estorno'
WHERE tipo = 'credito' AND natureza = ''
  AND (descricao LIKE 'Estorno%' OR descricao LIKE 'Crédito de Confiança%'
    OR descricao LIKE 'Depósito de Confiança%' OR descricao LIKE 'Crédito de "%');
