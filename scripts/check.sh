#!/usr/bin/env bash
# Runs the checks CI runs, side by side, and prints one line for each. The
# output of a check is shown only if it fails. Needs Go, Rust and Python 3.
set -u
cd "$(dirname "$0")/.." || exit 2
out=$(mktemp -d) || exit 2
trap 'rm -rf "$out"' EXIT
manifest=rust/Cargo.toml

check() {
	local name=$1
	shift
	if "$@" >"$out/$name.log" 2>&1; then
		echo "ok    $name"
	else
		echo "FAIL  $name"
		touch "$out/$name.failed"
	fi
}

go_format() {
	local files
	files=$(gofmt -l .) && [ -z "$files" ] || { echo "run gofmt -w on: $files"; return 1; }
}

parity() {
	local exe
	exe=$(go env GOEXE)
	go build -o "$out/boxmaid-go$exe" ./cmd/boxmaid &&
		cargo build --locked --manifest-path "$manifest" &&
		python3 scripts/check-parity.py --go "$out/boxmaid-go$exe" --rust "${CARGO_TARGET_DIR:-rust/target}/debug/boxmaid$exe"
}

check go-format go_format &
check go-vet go vet ./... ./tui/... &
check go-test go test -race ./... ./tui/... &
check artwork go run ./internal/artwork -check &
check rust-format cargo fmt --manifest-path "$manifest" --check &
check rust-clippy cargo clippy --locked --manifest-path "$manifest" --all-targets --all-features -- -D warnings &
check rust-test cargo test --locked --manifest-path "$manifest" --all-features &
check parity parity &
wait

status=0
for failed in "$out"/*.failed; do
	[ -e "$failed" ] || continue
	status=1
	name=$(basename "$failed" .failed)
	printf '\n--- %s\n' "$name"
	cat "$out/$name.log"
done
exit $status
