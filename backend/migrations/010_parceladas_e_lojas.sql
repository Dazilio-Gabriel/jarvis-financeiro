-- Compras parceladas e lojas conhecidas.
--
-- 1) Parcela repetida que a pessoa apaga na tela de parceladas: o hash fica guardado aqui e o
--    InserirLote pula a linha, senao reimportar o mesmo arquivo traria a repetida de volta.
CREATE TABLE IF NOT EXISTS transacoes_removidas (
    familia_id   BIGINT UNSIGNED NOT NULL,
    hash_externo CHAR(64)        NOT NULL,
    removida_em  TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (familia_id, hash_externo)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- 2) "MERCADO*MERCADOLIVRE" era cortado em "MERCADO" e a IA classificava como supermercado.
--    O que caiu em Mercado volta para sem categoria: a tela pergunta compra por compra.
UPDATE transacoes t
JOIN categorias c ON c.id = t.categoria_id
SET t.categoria_id = NULL
WHERE c.nome = 'Mercado'
  AND (t.descricao LIKE '%mercadolivre%' OR t.descricao LIKE '%mercado livre%' OR t.descricao LIKE '%mercadolibre%');

-- A regra "mercado" nasceu do mesmo corte. Apontando para Mercado ela ainda serve (supermercado);
-- apontando para outra categoria, mandaria todo supermercado novo para la.
DELETE r FROM regras_categoria r
JOIN categorias c ON c.id = r.categoria_id
WHERE r.padrao = 'mercado' AND c.nome <> 'Mercado';

-- 3) Lojas de jogos vao para Jogos, nas familias que tem essa categoria. So mexe no que estava sem
--    categoria ou nas genericas (Lazer, Outros): escolha da pessoa por outra categoria fica.
--    Mesma lista de financas.aLojasConhecidas.
UPDATE transacoes t
JOIN categorias j ON j.familia_id = t.familia_id AND j.nome = 'Jogos'
LEFT JOIN categorias c ON c.id = t.categoria_id
SET t.categoria_id = j.id
WHERE t.tipo = 'debito'
  AND (t.categoria_id IS NULL OR c.nome IN ('Lazer', 'Outros'))
  AND (t.descricao LIKE '%steam%' OR t.descricao LIKE '%kabum%' OR t.descricao LIKE '%nuuvem%'
    OR t.descricao LIKE '%playstation%' OR t.descricao LIKE '%xbox%' OR t.descricao LIKE '%nintendo%'
    OR t.descricao LIKE '%epic games%' OR t.descricao LIKE '%epicgames%' OR t.descricao LIKE '%riot games%'
    OR t.descricao LIKE '%riotgames%' OR t.descricao LIKE '%blizzard%' OR t.descricao LIKE '%battle.net%'
    OR t.descricao LIKE '%battlenet%' OR t.descricao LIKE '%ubisoft%' OR t.descricao LIKE '%g2a%'
    OR t.descricao LIKE '%eneba%' OR t.descricao LIKE '%green man%' OR t.descricao LIKE '%greenman%'
    OR t.descricao LIKE '%gog.com%' OR t.descricao LIKE '%pichau%' OR t.descricao LIKE '%terabyte%');

UPDATE regras_categoria r
JOIN categorias c ON c.id = r.categoria_id
JOIN categorias j ON j.familia_id = r.familia_id AND j.nome = 'Jogos'
SET r.categoria_id = j.id
WHERE c.nome IN ('Lazer', 'Outros')
  AND (r.padrao LIKE '%steam%' OR r.padrao LIKE '%kabum%' OR r.padrao LIKE '%nuuvem%'
    OR r.padrao LIKE '%playstation%' OR r.padrao LIKE '%xbox%' OR r.padrao LIKE '%nintendo%'
    OR r.padrao LIKE '%epic games%' OR r.padrao LIKE '%epicgames%' OR r.padrao LIKE '%riot games%'
    OR r.padrao LIKE '%riotgames%' OR r.padrao LIKE '%blizzard%' OR r.padrao LIKE '%battle.net%'
    OR r.padrao LIKE '%battlenet%' OR r.padrao LIKE '%ubisoft%' OR r.padrao LIKE '%g2a%'
    OR r.padrao LIKE '%eneba%' OR r.padrao LIKE '%green man%' OR r.padrao LIKE '%greenman%'
    OR r.padrao LIKE '%gog.com%' OR r.padrao LIKE '%pichau%' OR r.padrao LIKE '%terabyte%');
