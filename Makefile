.PHONY: build build-win clean

build:
	go build -o c2p ./cmd/cry2parse

build-win:
	GOOS=windows GOARCH=amd64 go build -o c2p.exe ./cmd/cry2parse

clean:
	rm -f c2p c2p.exe
