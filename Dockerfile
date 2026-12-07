FROM golang:1.27-bookworm

ARG LARAVEL_CLI_VERSION=0.5.1

RUN apt-get update \
 && apt-get install -y --no-install-recommends curl git ca-certificates xz-utils \
 && rm -rf /var/lib/apt/lists/*

# Node.js 22 (o npm do Debian é antigo demais para o starter kit)
COPY --from=node:22-bookworm /usr/local/bin/node /usr/local/bin/node
COPY --from=node:22-bookworm /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
 && ln -s /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx \
 && node --version && npm --version

# Laravel CLI (binário oficial do release no GitHub)
RUN mkdir -p /opt/laravel-cli \
 && curl -fsSL "https://github.com/laravel/cli-releases/releases/download/v${LARAVEL_CLI_VERSION}/laravel-cli-x86_64-unknown-linux-gnu.tar.xz" \
    | tar -xJ -C /opt/laravel-cli --strip-components=1 \
 && ln -s /opt/laravel-cli/laravel /usr/local/bin/laravel \
 && laravel --version

# O código é montado do host com outro dono; sem isso o Go não consegue ler o .git ao compilar
RUN git config --system --add safe.directory /app

WORKDIR /app
CMD ["sleep", "infinity"]
