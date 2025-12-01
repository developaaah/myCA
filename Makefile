APP_NAME ?= myCA
PKG ?= .
BINDIR ?= ./bin
CGO_ENABLED ?= 0

.PHONY: all clean linux darwin windows \
        linux-amd64 linux-arm64 linux-386 \
        darwin-amd64 darwin-arm64 \
        windows-amd64 windows-arm64 windows-386 \
        local

all: linux darwin windows

clean:
	rm -rf $(BINDIR)

local:
	@mkdir -p ${BINDIR}
	go build -o ${BINDIR}/${APP_NAME} ${PKG}

###
# Linux
###
linux: linux-amd64 linux-arm64 linux-386

linux-amd64:
	@mkdir -p $(BINDIR)
	env GOOS=linux GOARCH=amd64 CGO_ENABLED=$(CGO_ENABLED) go build -o $(BINDIR)/$(APP_NAME)_linux-amd64 $(PKG)

linux-arm64:
	@mkdir -p $(BINDIR)
	env GOOS=linux GOARCH=arm64 CGO_ENABLED=$(CGO_ENABLED) go build -o $(BINDIR)/$(APP_NAME)_linux-arm64 $(PKG)

linux-386:
	@mkdir -p $(BINDIR)
	env GOOS=linux GOARCH=386 CGO_ENABLED=$(CGO_ENABLED) go build -o $(BINDIR)/$(APP_NAME)_linux-arm64 $(PKG)

###
# macOS (Darwin)
###
darwin: darwin-amd64 darwin-arm64

darwin-amd64:
	@mkdir -p $(BINDIR)
	env GOOS=darwin GOARCH=amd64 CGO_ENABLED=$(CGO_ENABLED) go build -o $(BINDIR)/$(APP_NAME)_darwin-amd64 $(PKG)

darwin-arm64:
	@mkdir -p $(BINDIR)
	env GOOS=darwin GOARCH=arm64 CGO_ENABLED=$(CGO_ENABLED) go build -o $(BINDIR)/$(APP_NAME)_darwin-arm64 $(PKG)

###
# Windows
###
windows: windows-amd64 windows-arm64 windows-386

windows-amd64:
	@mkdir -p $(BINDIR)
	env GOOS=windows GOARCH=amd64 CGO_ENABLED=$(CGO_ENABLED) go build -o $(BINDIR)/$(APP_NAME)_windows-amd64.exe $(PKG)

windows-arm64:
	@mkdir -p $(BINDIR)
	env GOOS=windows GOARCH=arm64 CGO_ENABLED=$(CGO_ENABLED) go build -o $(BINDIR)/$(APP_NAME)_windows-arm64.exe $(PKG)

windows-386:
	@mkdir -p $(BINDIR)
	env GOOS=windows GOARCH=386 CGO_ENABLED=$(CGO_ENABLED) go build -o $(BINDIR)/$(APP_NAME)_windows-386.exe $(PKG)