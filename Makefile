# ARA 1252 Pricing Dashboard — Go, standard library only.
.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1252-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1252 demo
grafico:
	./bin/ara1252 grafico assets/grafico.svg
serve:
	./bin/ara1252 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1252 grafico /tmp/ara1252-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1252-grafico-check.svg
	./bin/ara1252 demo > /dev/null
	./bin/ara1252 panel exemplo/dados.json > /dev/null
clean:
	rm -f bin/.ara1252-bin
