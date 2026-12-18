.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2064-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2064 demo
grafico:
	./bin/ara2064 grafico assets/grafico.svg
serve:
	./bin/ara2064 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2064 grafico /tmp/ara2064-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2064-grafico-check.svg
	./bin/ara2064 demo > /dev/null
	./bin/ara2064 plan exemplo/school.json > /dev/null
clean:
	rm -f bin/.ara2064-bin
