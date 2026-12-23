<!-- brasilstack-brand:start -->
<p align="center"><img src="assets/branding/header.svg" alt="Regras | BrasilStack" width="100%"></p>
<p align="center"><img src="assets/branding/badge-projeto.svg" alt="Projeto: BrasilStack"> <img src="assets/branding/badge-idioma.svg" alt="Idioma: PT-BR"> <img src="assets/branding/badge-area.svg" alt="Domínio: Plataforma"> <img src="assets/branding/badge-tipo.svg" alt="Tipo: Produto"> <img src="assets/branding/badge-open-source.svg" alt="Open source: Apache-2.0"></p>
<!-- brasilstack-brand:end -->

# Regras — motor declarativo

Biblioteca Go experimental para avaliar predicados declarativos sintéticos com jurisdição, período de vigência e evidências rastreáveis. Não contém regras legais e não deve ser usada para apuração ou decisão regulatória real.

## Uso

```go
import (
    "encoding/json"
    "time"

    "github.com/BrasilStack/regras"
)

regra := regras.Rule{
    ID: "exemplo-sintetico", Version: "1.0",
    Jurisdiction: regras.Jurisdiction{Country: "BR", Level: "federal"},
    ValidFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
    Status: "rascunho",
    Evidence: []regras.Evidence{{
        ID: "fixture-sintetica", URL: "https://example.invalid/fixture",
        Jurisdiction: regras.Jurisdiction{Country: "BR", Level: "federal"},
        SourceType: "other", Title: "Fixture fictícia", QueriedAt: "2026-01-01T00:00:00Z",
        EffectivePeriod: regras.EffectivePeriod{Status: "not-applicable"},
        LicenseStatus: "not-applicable", VerificationStatus: "unverified", Synthetic: true,
    }},
    When: regras.Expr{Op: "gte", Path: "valor", Value: json.Number("10.00")},
}
decisao, err := regras.Evaluate("req-1", []regras.Rule{regra}, regra.Jurisdiction,
    time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
    map[string]any{"valor": json.Number("12.50")})
```

`Evaluate` valida as regras fornecidas, filtra por jurisdição exata e intervalo `[validFrom, validTo)`, e exige um único candidato ativo. Empates retornam `RULE_CONFLICT`; ausência retorna `RULE_NOT_FOUND`. A saída registra contrato, regra/versão, decisão, explicação e evidências.

## Expressões aceitas

`eq`, `ne`, `gt`, `gte`, `lt`, `lte`, `exists`, `and`, `or` e `not`. O AST é uma allowlist fechada; não há parser de código ou execução de funções. Caminhos usam propriedades separadas por ponto. Comparações numéricas são feitas com `math/big.Rat`; valores `float32/float64` são rejeitados, use `json.Number` para números decimais. Strings são comparadas somente com strings, lexicalmente; tipos diferentes geram erro.

`ValidTo == nil` significa vigência sem data final. As explicações retornam um registro para cada predicado folha (e um registro agregado para `not`).

Regras só aceitam estados `rascunho` e `revisao_especialista`; esta biblioteca não valida nem publica regras. Evidências usam campos alinhados ao modelo de `legislacao`, mas schemas dos repos ainda são propostas sem release versionada. Este contrato local `1.0` é provisório e não declara compatibilidade formal.

## Testes

```sh
go test ./...
go test -race ./...
go vet ./...
```

Antes de adicionar qualquer regra real, registre fonte oficial, versão, vigência, jurisdição, hash e licença, e obtenha revisão humana qualificada. Não use dados pessoais ou documentos reais em fixtures.

## Licença

Código aberto sob a [Apache License 2.0](LICENSE). A licença não concede direito de uso das marcas BrasilStack; materiais de terceiros seguem as próprias licenças.
