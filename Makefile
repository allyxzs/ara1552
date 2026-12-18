.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1552-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1552 demo
grafico:
	./bin/ara1552 grafico assets/grafico.svg
serve:
	./bin/ara1552 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1552 grafico /tmp/ara1552-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1552-grafico-check.svg
	./bin/ara1552 demo > /dev/null
	./bin/ara1552 watch exemplo/budget.json > /dev/null
clean:
	rm -f bin/.ara1552-bin
