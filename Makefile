BIN := bin/glazeminal
VERSION := $(shell cat VERSION)

.PHONY: ui build test dev clean icons install-desktop dist plugins install-plugins
ICON_SIZES := 16 32 48 64 128 256 512

ui:
	cd ui && pnpm install --frozen-lockfile && pnpm build

build: ui plugins
	CGO_ENABLED=0 go build -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/glazeminal
	ln -sf glazeminal bin/glz

test:
	go vet ./...
	go test -race ./...
	cd plugins && go vet ./... && go test ./...
	cd ui && pnpm test --run

# catálogo: cada pasta de plugins/ (menos _kit, dist e testplug) vai para
# internal/catalog/dist, que entra no executável. .wasm (Go padrão para
# wasip1; só quem tem main.go) em gzip; o kit comum vai para cada painel.
PLUGINS := $(filter-out _kit _lib dist testplug,$(notdir $(patsubst %/,%,$(wildcard plugins/*/))))
CATALOG := internal/catalog/dist
PLUGINS_DIR := $(or $(XDG_DATA_HOME),$(HOME)/.local/share)/glazeminal/plugins

plugins:
	@for p in $(PLUGINS); do \
		rm -rf $(CATALOG)/$$p && mkdir -p $(CATALOG)/$$p && \
		if [ -f plugins/$$p/main.go ]; then \
			(cd plugins && GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o ../$(CATALOG)/$$p/plugin.wasm ./$$p) && \
			gzip -9n $(CATALOG)/$$p/plugin.wasm; \
		fi && \
		cp plugins/$$p/plugin.toml $(CATALOG)/$$p/ && \
		if [ -d plugins/$$p/panel ]; then cp -r plugins/$$p/panel $(CATALOG)/$$p/ && cp plugins/_kit/* $(CATALOG)/$$p/panel/; fi && \
		for f in plugins/_lib/*.js; do \
			if grep -qs "src=\"$$(basename $$f)\"" plugins/$$p/panel/index.html; then cp $$f $(CATALOG)/$$p/panel/ || exit 1; fi; \
		done || exit 1; \
	done

# para desenvolver: instala todos com a marca do catálogo (cada plugin é
# trocado inteiro: arquivo velho de painel não fica para trás)
install-plugins: plugins
	mkdir -p $(PLUGINS_DIR)
	@for p in $(PLUGINS); do \
		rm -rf $(PLUGINS_DIR)/$$p && cp -r $(CATALOG)/$$p $(PLUGINS_DIR)/ && \
		if [ -f $(PLUGINS_DIR)/$$p/plugin.wasm.gz ]; then gunzip $(PLUGINS_DIR)/$$p/plugin.wasm.gz; fi && \
		sed -n 's/^version *= *"\(.*\)"/\1/p' plugins/$$p/plugin.toml > $(PLUGINS_DIR)/$$p/.catalog || exit 1; \
	done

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
