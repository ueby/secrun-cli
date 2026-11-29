# Changelog

## [0.3.0](https://github.com/ueby/secrun-cli/compare/v0.2.1...v0.3.0) (2026-11-29)

### Features

* **cli:** banner ASCII na ajuda e identidade visual do repositório ([#16](https://github.com/ueby/secrun-cli/issues/16)) ([ac1faf2](https://github.com/ueby/secrun-cli/commit/ac1faf2f909c6b382e35f9660d77bad5f20e4f8d))

## [0.2.1](https://github.com/ueby/secrun-cli/compare/v0.2.0...v0.2.1) (2026-11-28)

### Bug Fixes

* **install:** verifica tar e gzip antes do download e suporta Amazon Linux ([#12](https://github.com/ueby/secrun-cli/issues/12)) ([c1e5468](https://github.com/ueby/secrun-cli/commit/c1e5468f42415056b2b2e6aaa5fd9d422036ab40))

## [0.2.0](https://github.com/ueby/secrun-cli/compare/v0.1.0...v0.2.0) (2026-11-28)

### Features

* **install:** orienta sudo/-d quando falta permissão e avisa sobre o PATH ([#10](https://github.com/ueby/secrun-cli/issues/10)) ([b0dcaa1](https://github.com/ueby/secrun-cli/commit/b0dcaa12c8efb1e22c42b1c0524d56663796466a))

### Bug Fixes

* **aws:** falha rápido e com mensagem clara quando a região não está definida ([#9](https://github.com/ueby/secrun-cli/issues/9)) ([a3e9298](https://github.com/ueby/secrun-cli/commit/a3e9298265ad659cad5c54226d82b64bfac1fe8d))

## [0.1.0](https://github.com/ueby/secrun-cli/compare/v0.0.0...v0.1.0) (2026-11-27)

### Features

* secrun — injetor de segredos do AWS Secrets Manager para ECS/EKS ([d98dd0c](https://github.com/ueby/secrun-cli/commit/d98dd0c7f6a6878d2d7e53752af258bf6c9a127a))

## Escopo inicial (incluído na v0.1.0)

As entradas acima desta seção são geradas automaticamente pelo semantic-release a
partir de [Conventional Commits](https://www.conventionalcommits.org/pt-br/), a cada
release (veja o [CONTRIBUTING.md](CONTRIBUTING.md#releases)). O projeto adota
[Versionamento Semântico](https://semver.org/lang/pt-BR/).

O escopo inicial da primeira versão:

- Comando `secrun run [flags] -- <comando>`, que injeta segredos do AWS Secrets
  Manager no ambiente e substitui o processo via `exec`, preservando o PID 1.
- Múltiplos segredos via `--secret-id` (repetido ou separado por vírgula) ou
  `SECRUN_IDS`, com busca em paralelo e mesclagem ordenada (o último prevalece).
- AssumeRole cross-account opcional (`--role-arn`, `--external-id`), com
  `RoleSessionName` rastreável (`secrun-<hostname>`).
- Flags `--region`, `--prefix`, `--override`, `--timeout`, `--verbose` e
  `--allow-key`, todas com variável `SECRUN_*` equivalente (flag > env > padrão).
- Retry exponencial com timeout por tentativa e prazo total rígido.
- Normalização de valores JSON sem perda de precisão numérica.
- Segurança:
  - valores de segredos nunca aparecem em logs ou erros;
  - chaves inválidas (vazias, com `=` ou caracteres de controle) são rejeitadas
    sem serem citadas;
  - variáveis que alteram execução, identidade AWS ou tráfego (`LD_*`,
    `NODE_OPTIONS`, `PATH`, `HTTPS_PROXY`, `AWS_ACCESS_KEY_ID`...) são bloqueadas
    por padrão, com exceções explícitas via `--allow-key`;
  - variáveis `SECRUN_*` são removidas e não podem ser definidas por segredos;
  - certificados CA embutidos como fallback para imagens sem `ca-certificates`.
- Tratamento de sinais: SIGTERM/SIGINT antes do exec encerra com 143 sem
  iniciar a aplicação.
- Códigos de saída padronizados (1, 2, 126, 127, 143).
- `install.sh` POSIX (Debian, Ubuntu, Alpine, macOS): somente HTTPS, validação
  SHA-256, hash fixável (`-s`), validação de versão e instalação atômica.
- Binários para Linux (amd64, arm64, armv7, armv6, 386, ppc64le, s390x, riscv64)
  e macOS (amd64, arm64), e imagem `ghcr.io/ueby/secrun` multi-arch.
- Atestações de proveniência SLSA para binários e imagem; SBOM da imagem.
- CI com lint, testes em Linux amd64/arm64 e macOS, fuzzing, govulncheck,
  CodeQL, OpenSSF Scorecard e teste do instalador em Debian/Ubuntu/Alpine.
