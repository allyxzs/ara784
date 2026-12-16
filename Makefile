.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara784-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara784 demo

grafico:
	./bin/ara784 grafico assets/grafico.svg

serve:
	./bin/ara784 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara784 grafico /tmp/ara784-grafico-check.svg
	diff assets/grafico.svg /tmp/ara784-grafico-check.svg
	./bin/ara784 demo > /dev/null

clean:
	rm -f bin/.ara784-bin
