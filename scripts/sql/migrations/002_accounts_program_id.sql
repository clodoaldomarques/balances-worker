-- Toda conta pertence a um programa.
-- Linhas anteriores à migration recebem program_id=1.
ALTER TABLE accounts
    ADD COLUMN program_id bigint NOT NULL DEFAULT 1 AFTER org_id;

ALTER TABLE accounts
    ALTER COLUMN program_id DROP DEFAULT;
