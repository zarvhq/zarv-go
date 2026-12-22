# Zarv Go

[![CI](https://github.com/zarvhq/zarv-go/actions/workflows/ci.yml/badge.svg)](https://github.com/zarvhq/zarv-go/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/zarvhq/zarv-go)](https://goreportcard.com/report/github.com/zarvhq/zarv-go)
[![GoDoc](https://pkg.go.dev/badge/github.com/zarvhq/zarv-go)](https://pkg.go.dev/github.com/zarvhq/zarv-go)

Biblioteca de módulos compartilhados em Go para projetos Zarv.

## 📦 Instalação

```bash
go get github.com/zarvhq/zarv-go
```

## 📚 Documentação

### ☁️ [Google Cloud Platform (GCP)](docs/gcp.md)

Clientes para serviços do Google Cloud Platform.

**Pacotes disponíveis:**

#### GCS (Google Cloud Storage)
```go
import "github.com/zarvhq/zarv-go/pkg/gcp/gcs"
```
Upload/download de objetos e geração de signed URLs.

#### Document AI
```go
import "github.com/zarvhq/zarv-go/pkg/gcp/documentai"
```
Processamento de documentos com IA.

#### Pub/Sub
```go
import "github.com/zarvhq/zarv-go/pkg/gcp/pubsub"
```
Publicação e consumo de mensagens em tópicos e subscriptions.

**Funcionalidades:**
- Suporte a Workload Identity
- Graceful shutdown
- Processamento concorrente
- Serialização automática JSON
- Panic recovery

**[📖 Ver documentação completa →](docs/gcp.md)**

---

### 📥 [Ingestion](pkg/ingestion/README.md)

Envio de eventos ao gateway de ingestão, que grava cada um na sua tabela `bronze`.

```go
import "github.com/zarvhq/zarv-go/pkg/ingestion"
```

**Funcionalidades:**
- Configuração por `ZARV_INGESTION_URL` e `ZARV_INGESTION_KEY`, validada na partida
- Novas tentativas seguras, respeitando `Retry-After`
- Recusas do gateway como erros tipados, inclusive dentro de um 202
- Uma linha de log por falha, sem registro nem chave

**[📖 Ver documentação completa →](pkg/ingestion/README.md)**

### Cache (Redis and Memcached)

One client per store, one contract between them.

```go
import (
    "github.com/zarvhq/zarv-go/pkg/cache"
    "github.com/zarvhq/zarv-go/pkg/redis"
)

rdb, err := redis.New(redis.FromEnv()) // *redis.Client of go-redis, TLS and AUTH set up
if err != nil {
    // fatal, or log and run without a cache: the caller decides
}
c := cache.BestEffort(redis.NewCache(rdb, "billing:"), nil) // an outage reads as a miss
```

- `pkg/redis`: `Config` and `FromEnv` (`REDIS_URL`, `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_DB`, `REDIS_TLS`, `REDIS_TLS_CA`, `REDIS_TLS_REJECT_UNAUTHORIZED`), short timeouts and a sized pool by default, a bad CA PEM refused instead of downgraded, errors that never carry the URL or password. `New` returns the go-redis client itself, so scripts, pub/sub and pipelines keep working.
- `pkg/memcache`: `FromEnv` (`MEMCACHED_ADDRS`), a key prefix (the instance is shared), keys kept inside Memcached's rules (long or spaced keys are hashed) and TTLs converted the way Memcached reads them.
- `pkg/cache`: the `Cache` contract (`Get`, `Set`, `Add`, `Delete`; JSON values, a TTL on every entry), `BestEffort` to fail open, and `Memory` for tests and single-pod fallbacks.

---

### National id (CPF and CNPJ)

```go
import "github.com/zarvhq/zarv-go/pkg/nationalid"

doc, kind, err := nationalid.Parse("12.ABC.345/01DE-35") // "12ABC34501DE35", nationalid.Company, nil
```

Validates a CPF or a CNPJ with the Receita Federal's check digits, the alphanumeric CNPJ included,
and returns it without mask and in upper case. Every service validates through this package, so
they all accept and refuse the same documents. `IsCPF`, `IsCNPJ`, `IsValid` and `Normalize` cover
the cases that do not need the parsed value.

## 🤝 Contribuindo

1. Faça um fork do projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

## 📝 Versionamento

Este projeto segue o [Semantic Versioning](https://semver.org/). Para as versões disponíveis, veja as [tags neste repositório](https://github.com/zarvhq/zarv-go/tags).

### Publicando uma nova versão

Para criar uma nova release:

```bash
# Criar e enviar uma tag seguindo semantic versioning
git tag v1.0.0
git push origin v1.0.0
```

O GitHub Actions automaticamente:
- Valida o formato da tag
- Executa os testes
- Cria a release no GitHub
- Publica o módulo

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.

## 🔗 Links

- [Documentação Go](https://pkg.go.dev/github.com/zarvhq/zarv-go)
- [Issues](https://github.com/zarvhq/zarv-go/issues)
- [Pull Requests](https://github.com/zarvhq/zarv-go/pulls)
