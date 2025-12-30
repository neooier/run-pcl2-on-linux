GO ?= go
BINDIR ?= dist

.PHONY: all server client-windows client-linux clean0

all: server client-windows client-linux



server:
	$(GO) build -o $(BINDIR)/server ./cmd/server

client-linux:
	$(GO) build -o $(BINDIR)/client ./cmd/client

client-windows:
	GOOS=windows GOARCH=amd64 $(GO) build -o $(BINDIR)/java.exe ./cmd/client
	mkdir -p $(BINDIR)
	cp $(BINDIR)/java.exe $(BINDIR)/javaw.exe
	cp $(BINDIR)/java.exe $(BINDIR)/javac.exe

clean:
	rm -rf $(BINDIR)
