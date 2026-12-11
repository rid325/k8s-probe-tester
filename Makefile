.PHONY: test vet build clean

test:
	go test -race -v ./...

vet:
	go vet ./...

build:
	go build -o bin/k8s-probe-tester ./cmd/k8s-probe-tester

clean:
	rm -rf bin/
