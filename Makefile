.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1384-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1384 demo
grafico:
	./bin/ara1384 grafico assets/grafico.svg
serve:
	./bin/ara1384 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1384 grafico .grafico-check.svg
	diff assets/grafico.svg .grafico-check.svg
	rm -f .grafico-check.svg
	./bin/ara1384 demo > /dev/null
	./bin/ara1384 create exemplo/familia.json > /dev/null
clean:
	rm -f bin/.ara1384-bin .grafico-check.svg
