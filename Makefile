TAGS    := desktop,production,webkit2_41
PREFIX  ?= /usr

.PHONY: tidy build run install clean
tidy:
	go mod tidy
build: tidy
	CGO_ENABLED=1 go build -trimpath -tags "$(TAGS)" -ldflags "-s -w" -o malawy-qraan .
run: tidy
	CGO_ENABLED=1 go run -tags "$(TAGS)" .
install: build
	install -Dm755 malawy-qraan $(DESTDIR)$(PREFIX)/bin/malawy-qraan
	install -Dm644 packaging/malawy-qraan.service $(DESTDIR)$(PREFIX)/lib/systemd/user/malawy-qraan.service
	install -Dm644 packaging/malawy-qraan.desktop $(DESTDIR)$(PREFIX)/share/applications/malawy-qraan.desktop
	install -Dm644 packaging/malawy-qraan-tray.desktop $(DESTDIR)/etc/xdg/autostart/malawy-qraan-tray.desktop
	install -Dm644 packaging/malawy-qraan.svg $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps/malawy-qraan.svg
clean:
	rm -rf malawy-qraan pkg src *.pkg.tar.*
