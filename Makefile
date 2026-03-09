hx_info_color := \033[0;32m
hx_no_color := \033[0m

hx_linting := .linting
hx_golangci_lint_ver := 2.9.0

.DEFAULT_GOAL := lint

${hx_linting}:
	mkdir -p ${hx_linting}

install-golangci-lint: ${hx_linting}
	@echo -e "$(hx_info_color)==> $@ $(hx_no_color)"
	@if [ -f "${hx_linting}/golangci-lint" ] && "${hx_linting}/golangci-lint" --version >/dev/null 2>&1; then \
		echo "golangci-lint is already installed"; \
	else \
		echo "golangci-lint not found or not executable, installing v${hx_golangci_lint_ver}..."; \
		rm -f "${hx_linting}/golangci-lint"; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b ${hx_linting} v${hx_golangci_lint_ver} || { echo "Failed to install golangci-lint"; exit 1; }; \
		echo "Installed golangci-lint, version: $$("${hx_linting}/golangci-lint" --version 2>&1)" || { echo "Failed to verify golangci-lint version"; exit 1; }; \
	fi

deps: install-golangci-lint
	@echo -e "$(hx_info_color)==> $@ $(hx_no_color)"

hx_linting := .linting

lint: deps
	@${hx_linting}/golangci-lint config path
	@${hx_linting}/golangci-lint config verify
	@${hx_linting}/golangci-lint run --config ${PWD}/.golangci.yaml

test:
	@echo -e "$(hx_info_color)==> $@ $(hx_no_color)"
	@go test ./... -race -count=1 -v