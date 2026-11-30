DIST := dist
LDFLAGS := -ldflags=-s -w

.PHONY: all build-linux build-windows clean

all: build-linux build-windows

build-linux:
	mkdir -p $(DIST)
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o $(DIST)/scan-gateway-linux-amd64 .

build-windows:
	mkdir -p $(DIST)
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o $(DIST)/scan-gateway-windows-amd64.exe .

clean:
	rm -rf $(DIST)
