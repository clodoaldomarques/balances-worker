-- Schema usado pela balances-api e pela balances-worker no ambiente Docker.
CREATE TABLE IF NOT EXISTS accounts(
    account_id varchar(36) primary key,
    org_id varchar(100) not null,
    program_id bigint not null,
    limits json not null,
    balances json not null,
    created_at timestamp default current_timestamp,
    updated_at timestamp default current_timestamp,
    status varchar(100) not null default 'active',
    version bigint not null default 1
);

CREATE TABLE IF NOT EXISTS entries(
    correlation_id varchar(36) not null primary key,
    processing_code varchar(100) not null,
    account_id varchar(36) not null,
    org_id varchar(100) not null,
    impacts json not null,
    created_at timestamp default current_timestamp
);

CREATE TABLE IF NOT EXISTS daily_balances (
    date date not null,
    account_id varchar(36) not null,
    org_id varchar(100) not null,
    balances json not null,
    version bigint not null default 1,
    primary key (date, account_id, org_id)
);

-- Conta de exemplo, coerente com o seed da balances-api.
INSERT IGNORE INTO accounts (account_id, org_id, program_id, limits, balances, created_at, updated_at, status, version)
VALUES (
    '00000000-0000-4000-8000-000000000001',
    'org-1',
    1,
    JSON_OBJECT('max_limit', 1000, 'total_limit', 500, 'overdraft_limit', 100),
    JSON_OBJECT('available', 250.75, 'savings', 100, 'blocked', 0),
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP,
    'active',
    1
);
