# El alumno escribe el problema, las opciones y el ADR; la IA ejecuta dentro
# de estos contratos. `just test` es el mismo comando que exige el ruleset.
test:
    go test ./...

vet:
    go vet ./...

fmt-check:
    test -z "$(gofmt -l .)"
