#!/usr/bin/env bash
#
# Guarda arquitetural da spec 005-hexagonal-adapters.
#
# Falha quando:
#   - internal/core/** importa adapters, infra legada, SDK de cloud, Echo, config ou SQL;
#   - construtores de adapters/caso de uso sao chamados fora da raiz de composicao (cmd/)
#     e dos proprios adapters.
#
# Uso: make arch-check

set -uo pipefail

cd "$(dirname "$0")/.."

violations=0

report() {
	printf 'arch-check: %s\n' "$1" >&2
	violations=1
}

check_import() {
	local label="$1"
	local pattern="$2"
	shift 2
	local match

	for path in "$@"; do
		[ -e "$path" ] || continue
		while IFS= read -r match; do
			[ -z "$match" ] && continue
			report "$label: $match"
		done < <(grep -R -n -E --include='*.go' "$pattern" "$path" 2>/dev/null || true)
	done
}

# Caminhos do core no layout final (005) e no layout historico (Fase 0).
core_paths=(internal/core internal/worker/domain internal/worker/application)

check_import 'core importa adapters' '"[^"]*/internal/adapters[^"]*"' "${core_paths[@]}"
check_import 'core importa infra legada' '"[^"]*/internal/(infra|worker/infra)[^"]*"' "${core_paths[@]}"
check_import 'core importa cloud SDK' '("github.com/aws/[^"]*"|"[^"]*core-sdk/pkg/aws[^"]*")' "${core_paths[@]}"
check_import 'core importa Echo' '"github.com/labstack/echo/v4[^"]*"' "${core_paths[@]}"
check_import 'core importa config' '"github.com/clodoaldomarques/balances-worker/config"' "${core_paths[@]}"
check_import 'core importa SQL/driver' '("database/sql"|"github.com/go-sql-driver/mysql")' "${core_paths[@]}"

while IFS= read -r file; do
	while IFS= read -r match; do
		[ -z "$match" ] && continue
		report "composicao fora de cmd/: $match"
	done < <(grep -n -E \
		'(config\.New\(|application\.NewService\(|mysql\.Connect\(|mysql\.NewRepository\(|mysqldb\.NewRepository\(|sqs\.New\(|server\.New\(|daily\.New\(|consumer\.New\()' \
		"$file" 2>/dev/null || true)
done < <(find . -type f -name '*.go' \
	-not -path './cmd/*' \
	-not -path './config/*' \
	-not -path './internal/adapters/*' \
	-not -path './internal/worker/infra/*' \
	-not -path './.git/*')

if [ "$violations" -ne 0 ]; then
	exit 1
fi

printf 'arch-check: ok\n'
