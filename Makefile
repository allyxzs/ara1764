.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1764-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1764 demo
grafico:
	./bin/ara1764 grafico assets/grafico.svg
serve:
	./bin/ara1764 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1764 grafico /tmp/ara1764-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1764-grafico-check.svg
	./bin/ara1764 demo > /dev/null
	./bin/ara1764 score exemplo/ends.json > /dev/null
clean:
	rm -f bin/.ara1764-bin
