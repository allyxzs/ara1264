.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1264-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1264 demo
grafico:
	./bin/ara1264 grafico assets/grafico.svg
serve:
	./bin/ara1264 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1264 grafico /tmp/ara1264-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1264-grafico-check.svg
	./bin/ara1264 demo > /dev/null
	./bin/ara1264 simulate exemplo/cenario.json > /dev/null
clean:
	rm -f bin/.ara1264-bin
