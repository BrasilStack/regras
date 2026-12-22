# BS-006 — Motor regulatório MVP

## Plano

1. Definir contrato Go versionado e independente de transporte para regras declarativas sintéticas.
2. Validar estrutura, operadores e operandos por allowlist; nunca interpretar código, templates ou funções arbitrárias.
3. Resolver candidatos por jurisdição e instante de vigência (início inclusivo, fim exclusivo); falhar com erro explícito em empate/conflito.
4. Avaliar expressões determinísticas sobre valores JSON simples e produzir resultado, explicação e evidências referenciando regra, versão e premissas.
5. Cobrir fronteiras temporais, jurisdição, conflito, validação e operadores com testes offline e fixtures sintéticas.
6. Documentar limitações e executar os testes disponíveis.

## Escopo e contratos

Implementação MVP em Go, sem dependências externas. BS-001/002/004 não estão presentes neste checkout; os contratos usados aqui são locais e provisórios. Não se afirma compatibilidade binária ou semântica com essas dependências. O MVP aceita apenas predicados declarativos `eq`, `ne`, `gt`, `gte`, `lt`, `lte`, `exists`, `and`, `or` e `not`. Valores monetários são strings decimais exatas e comparados sem `float`; número JSON em ponto flutuante é rejeitado.

Regra sintética precisa de identificador, versão, jurisdição, intervalo de vigência, status `rascunho` ou `revisao_especialista`, fonte e ao menos uma condição. Nenhuma regra sintética pode declarar status validado/publicado neste MVP. Candidatos são filtrados por jurisdição exata e vigência; mais de um candidato ativo é conflito explícito, sem prioridade implícita.

## Evidência de aceite

- Determinismo: mesmas regras, entradas e instante resultam na mesma decisão e explicação.
- Seleção: início inclusivo/fim exclusivo e jurisdição exata.
- Conflitos: dois candidatos ativos retornam erro tipado com os IDs envolvidos.
- Explicação: decisão contém ID/versão, intervalo, jurisdição, expressão avaliada e evidências por condição.
- Segurança: AST fechado por allowlist; entrada inválida ou operador desconhecido falha sem execução arbitrária.
- Testes: casos sintéticos offline, incluindo fronteiras temporais e rejeições.

## Bloqueios e limites

Os contratos compartilhados em especificações continuam propostas em revisão, sem release versionada; logo esta interface é local e provisória, não afirma compatibilidade formal. O formato de evidência seguirá os campos publicados em `legislacao` (fonte de verdade permanece naquele repo). Não há fonte oficial associada às regras sintéticas; não usar para cálculo regulatório real. Antes de qualquer regra real, registrar URL oficial, vigência, hash, jurisdição, versão e status e obter revisão humana qualificada. Não foram inventadas normas, alíquotas ou endpoints.

## Resultados

- Implementados `rule.go`, `rule_test.go` e `go.mod`; README reescrito com uso, operadores, semântica temporal e limites.
- `go test ./...`: passou.
- `go test -race ./...`: passou.
- `go vet ./...`: passou.
- `git diff --check`: passou.
- Revisão independente solicitada. Sem commit, push, PR ou aceite humano.
- Findings tratados: explicações por predicado, tipos numéricos estritos, validação de evidências, vigência aberta documentada/testada e imports completos no exemplo.
- Limite: RFC de contratos ainda está proposta sem release; contrato deste repo é provisório. Fixture e regra são sintéticas.
