-- Migra a tabela entries existente para o contrato atual:
-- tracking_id -> correlation_id e adiciona processing_code.
-- Linhas anteriores à migration recebem processing_code='LEGACY'.
ALTER TABLE entries
    RENAME COLUMN tracking_id TO correlation_id,
    ADD COLUMN processing_code varchar(100) NOT NULL DEFAULT 'LEGACY' AFTER correlation_id;

ALTER TABLE entries
    ALTER COLUMN processing_code DROP DEFAULT;
