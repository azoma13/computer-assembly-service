# DO NOT EDIT
FROM golang:1.26.3-alpine AS builder

LABEL ORGANIZATION="kst"

RUN apk update && apk add --no-cache ca-certificates jq unzip curl && update-ca-certificates

ENV GOBIN="/usr/local/bin"

# https://github.com/mvdan/gofumpt/releases
ENV GOFUMPT_VERSION=0.10.0
# https://github.com/golangci/golangci-lint/releases
ENV GOLANGCI_LINT_VERSION=2.9.0
# https://github.com/go-task/task/releases
ENV TASK_VERSION=3.48.0
# https://github.com/daixiang0/gci/releases
ENV GCI_VERSION=0.14.0
# https://github.com/swaggo/gin-swagger/releases
ENV SWAG_VERSION=1.6.6
# https://github.com/protocolbuffers/protobuf/releases
ENV PROTOC_VERSION=35.0
# https://pkg.go.dev/google.golang.org/protobuf?tab=versions
ENV PROTOC_GEN_GO_VERSION=1.36.11
# https://pkg.go.dev/google.golang.org/grpc/cmd/protoc-gen-go-grpc?tab=versions
ENV PROTOC_GEN_GO_GRPC=1.6.2


# Установка task
RUN curl -sfLk "https://github.com/go-task/task/releases/download/v${TASK_VERSION}/task_linux_amd64.tar.gz" -o /tmp/task.tar.gz && \
    cd /tmp && tar -xzf task.tar.gz && \
    mv task "${GOBIN}/task" && chmod +x "${GOBIN}/task"

# Установка gofumpt
RUN curl -sfLk "https://github.com/mvdan/gofumpt/releases/download/v${GOFUMPT_VERSION}/gofumpt_v${GOFUMPT_VERSION}_linux_amd64" -o "${GOBIN}/gofumpt" && \
    chmod +x "${GOBIN}/gofumpt"

# Установка golang-lint 
RUN curl -sfLk "https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCI_LINT_VERSION}/golangci-lint-${GOLANGCI_LINT_VERSION}-linux-amd64.tar.gz" -o /tmp/golangci-lint.tar.gz && \
    cd /tmp && tar -xzf golangci-lint.tar.gz && \
    mv ./golangci-lint-${GOLANGCI_LINT_VERSION}-linux-amd64/golangci-lint "${GOBIN}/golangci-lint" && \
    chmod +x "${GOBIN}/golangci-lint"

# Установка gci
RUN go install github.com/daixiang0/gci@v${GCI_VERSION}

# Установка go-swagger 
RUN go install github.com/swaggo/swag/cmd/swag@v${SWAG_VERSION}

# Установка protoc 
RUN curl -sfLk "https://github.com/protocolbuffers/protobuf/releases/download/v${PROTOC_VERSION}/protoc-${PROTOC_VERSION}-linux-x86_64.zip" -o /tmp/protoc.zip && \
    unzip /tmp/protoc.zip -d /usr/local && \
    rm /tmp/protoc.zip
    
# Установка protoc-gen-go
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v${PROTOC_GEN_GO_VERSION}
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v${PROTOC_GEN_GO_GRPC}

# Очистка временных файлов
RUN rm -rf /tmp/*

# Рабочая директория
WORKDIR $GOBIN
