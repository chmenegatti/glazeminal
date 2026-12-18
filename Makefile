BIN := bin/glazeminal
VERSION := $(shell cat VERSION)

.PHONY: ui build test dev clean icons install-desktop dist plugins install-plugins
ICON_SIZES := 16 32 48 64 128 256 512

ui:
	cd ui && pnpm install --frozen-lockfile && pnpm build

build: ui
	CGO_ENABLED=0 go build -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/glazeminal
	ln -sf glazeminal bin/glz

test:
	go vet ./...
	go test -race ./...
	cd plugins && go vet ./... && go test ./...
	cd ui && pnpm test --run

# plugins do repositório (Go padrão para wasip1); testplug só nos testes
PLUGINS := links fmt snippets
PLUGINS_DIR := $(or $(XDG_DATA_HOME),$(HOME)/.local/share)/glazeminal/plugins

plugins:
	@for p in $(PLUGINS); do \
		rm -rf plugins/dist/$$p && mkdir -p plugins/dist/$$p && \
		(cd plugins && GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o dist/$$p/plugin.wasm ./$$p) && \
		cp plugins/$$p/plugin.toml plugins/dist/$$p/ && \
		if [ -d plugins/$$p/panel ]; then cp -r plugins/$$p/panel plugins/dist/$$p/; fi || exit 1; \
	done

# cada plugin é trocado inteiro (arquivo velho de painel não fica para trás)
install-plugins: plugins
	mkdir -p $(PLUGINS_DIR)
	@for p in $(PLUGINS); do rm -rf $(PLUGINS_DIR)/$$p && cp -r plugins/dist/$$p $(PLUGINS_DIR)/ || exit 1; done

dev: build
	./$(BIN) -debug

# Regera os PNGs a partir do SVG (Chrome headless: o renderer SVG do
# ImageMagick não entende os gradientes).
icons:
	printf '<html><body style="margin:0"><img src="file://%s/assets/icons/glazeminal.svg" width=512 height=512></body></html>' "$(CURDIR)" > /tmp/glazeminal-icon.html
	google-chrome --headless=new --disable-gpu --hide-scrollbars --default-background-color=00000000 \
		--window-size=512,512 --screenshot=/tmp/glazeminal-icon.png file:///tmp/glazeminal-icon.html
	for s in $(ICON_SIZES); do \
		magick /tmp/glazeminal-icon.png -filter Lanczos -resize $${s}x$${s} assets/icons/glazeminal-$$s.png; done

# Instala binário, ícones e atalho no menu do usuário (~/.local).
install-desktop: build
	install -Dm755 $(BIN) $(HOME)/.local/bin/glazeminal
	@g=$(HOME)/.local/bin/glz; if [ ! -e $$g ] && [ ! -L $$g ]; then ln -s glazeminal $$g; \
	elif [ "$$(readlink $$g)" != glazeminal ]; then echo "aviso: $$g é de outro programa; não mexi"; fi
	for s in $(ICON_SIZES); do \
		install -Dm644 assets/icons/glazeminal-$$s.png \
			$(HOME)/.local/share/icons/hicolor/$${s}x$${s}/apps/glazeminal.png; done
	install -Dm644 assets/icons/glazeminal.svg $(HOME)/.local/share/icons/hicolor/scalable/apps/glazeminal.svg
	install -Dm644 assets/glazeminal.desktop $(HOME)/.local/share/applications/glazeminal.desktop
	-gtk-update-icon-cache -qt $(HOME)/.local/share/icons/hicolor # -t: ~/.local não tem index.theme
	-update-desktop-database -q $(HOME)/.local/share/applications

# Pacotes da release em dist/: tarball, .deb e SHA256SUMS.
dist: build
	scripts/dist.sh

clean:
	rm -rf bin dist ui/dist/assets ui/dist/index.html
