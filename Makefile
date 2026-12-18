.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1892-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1892 demo
grafico:
	./bin/ara1892 grafico assets/grafico.svg
serve:
	./bin/ara1892 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1892 grafico /tmp/ara1892-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1892-grafico-check.svg
	./bin/ara1892 demo > /dev/null
	./bin/ara1892 route exemplo/stages.json > /dev/null
clean:
	rm -f bin/.ara1892-bin
