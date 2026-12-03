-- Saldo que o cartao ja trazia antes da primeira fatura importada (centavos de uma fatura antiga,
-- por exemplo). Sem ele a fatura do site fica diferente da do app pelo que ficou para tras.
-- A pessoa informa o valor que ve no app e o site guarda aqui a diferenca.
CREATE TABLE IF NOT EXISTS faturas_ajuste (
    familia_id             BIGINT UNSIGNED NOT NULL,
    conta                  VARCHAR(80)     NOT NULL,
    saldo_inicial_centavos BIGINT          NOT NULL DEFAULT 0,
    atualizado_em          DATETIME        NOT NULL,

    PRIMARY KEY (familia_id, conta)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
