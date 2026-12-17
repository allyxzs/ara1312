.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1312-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1312 demo
grafico:
	./bin/ara1312 grafico assets/grafico.svg
serve:
	./bin/ara1312 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1312 grafico /tmp/ara1312-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1312-grafico-check.svg
	./bin/ara1312 demo > /dev/null
	./bin/ara1312 audit exemplo/registros.json > /dev/null
clean:
	rm -f bin/.ara1312-bin
