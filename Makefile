.PHONY: all build32 test clean install

BINARY_NAME=zipfs
BINARY_NAME_386=zipfs.386

all: build

build:
	go build -o $(BINARY_NAME) .

build32:
	GOARCH=386 go build -o $(BINARY_NAME_386) .

test:
	go test -v .

clean:
	rm -f $(BINARY_NAME) $(BINARY_NAME_386)

install: build
	install -d $(DESTDIR)/usr/local/bin/
	install -m 755 $(BINARY_NAME) $(DESTDIR)/usr/local/bin/
