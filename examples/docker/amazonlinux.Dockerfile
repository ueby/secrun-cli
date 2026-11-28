# syntax=docker/dockerfile:1
#
# Imagem Amazon Linux 2023 com o secrun instalado via install.sh.
#
#   docker build -f examples/docker/amazonlinux.Dockerfile -t minha-app .
#
# A imagem de container do Amazon Linux não traz tar nem gzip (as AMIs de EC2
# trazem). Eles são instalados só para a instalação e removidos em seguida;
# o curl (curl-minimal) e os certificados já vêm na imagem.
# Amazon Linux 2 (fim do suporte em 06/2026): troque dnf por yum.

FROM amazonlinux:2023

ARG SECRUN_VERSION=v0.2.0
# Opcional: fixe o SHA-256 do arquivo da sua arquitetura (veja checksums.txt).
ARG SECRUN_SHA256=""

RUN set -eux; \
    dnf install -y tar gzip; \
    curl -fsSL --proto '=https' \
      "https://github.com/ueby/secrun-cli/releases/download/${SECRUN_VERSION}/install.sh" \
      | SECRUN_INSTALL_SHA256="${SECRUN_SHA256}" sh -s -- -v "${SECRUN_VERSION}"; \
    dnf remove -y tar gzip; \
    dnf clean all; \
    rm -rf /var/cache/dnf

WORKDIR /app
COPY . .

# Forma "exec" (array JSON): o secrun é o PID 1 e, após o exec, a aplicação
# herda o PID 1 e recebe o SIGTERM diretamente.
ENTRYPOINT ["secrun", "run", "--"]
CMD ["./server"]
