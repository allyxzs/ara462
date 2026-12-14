.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara462-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara462 demo

grafico:
	./bin/ara462 grafico assets/grafico.svg

serve:
	./bin/ara462 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara462 grafico /tmp/ara462-grafico-check.svg
	diff assets/grafico.svg /tmp/ara462-grafico-check.svg
	./bin/ara462 demo > /dev/null

clean:
	rm -f bin/.ara462-bin
