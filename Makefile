.PHONY: build
build:
	go build -o bin/hosted-app-dashboard ./src

.PHONY: run
run: build
	./bin/hosted-app-dashboard

.PHONY: clean
clean:
	rm -f bin/hosted-app-dashboard

	