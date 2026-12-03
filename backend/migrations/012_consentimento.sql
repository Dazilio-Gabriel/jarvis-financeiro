-- LGPD: o consentimento do titular (art. 7o, I) passa a ficar registrado com data e hora.
-- Conta criada antes desta migration fica com NULL: nao da para inventar um aceite que nao houve.
ALTER TABLE usuarios ADD COLUMN consentiu_em DATETIME NULL;
