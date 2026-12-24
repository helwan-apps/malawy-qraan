# Build from the local folder:  makepkg -si
# Go modules (and go.sum) are fetched automatically during prepare().
pkgname=malawy-qraan
pkgver=1.0.0
pkgrel=2
pkgdesc='Quran reader, prayer times for any country, adhan, Hijri calendar and Quran radio'
arch=('x86_64' 'aarch64')
url='https://github.com/CHANGE-ME/malawy-qraan'
license=('MIT')
depends=('webkit2gtk-4.1' 'gtk3' 'mpv' 'libnotify')
makedepends=('go' 'gcc' 'pkgconf')
optdepends=('noto-fonts: Arabic UI font' 'ttf-amiri: Quranic font (AUR/other repos)' 'ttf-scheherazade-new: Quranic font alternative' 'pipewire: voice recording (pw-record)' 'ffmpeg: visual comparison with the reciter')
options=('!lto')

prepare() {
  rm -rf "$srcdir/build"; mkdir -p "$srcdir/build"
  cd "$startdir"
  cp -r ./*.go go.mod wails.json frontend internal packaging "$srcdir/build/"
  [ -f go.sum ] && cp go.sum "$srcdir/build/"
  cd "$srcdir/build"
  export GOPATH="$srcdir/gopath"
  go mod tidy
  go mod download
}

build() {
  cd "$srcdir/build"
  export GOPATH="$srcdir/gopath" CGO_ENABLED=1
  go build -trimpath -modcacherw -tags "desktop,production,webkit2_41" \
    -ldflags "-s -w -linkmode external" -o malawy-qraan .
}

package() {
  cd "$srcdir/build"
  install -Dm755 malawy-qraan "$pkgdir/usr/bin/malawy-qraan"
  install -Dm644 packaging/malawy-qraan.service "$pkgdir/usr/lib/systemd/user/malawy-qraan.service"
  install -Dm644 packaging/malawy-qraan.desktop "$pkgdir/usr/share/applications/malawy-qraan.desktop"
  install -Dm644 packaging/malawy-qraan-tray.desktop "$pkgdir/etc/xdg/autostart/malawy-qraan-tray.desktop"
  install -Dm644 packaging/malawy-qraan.svg "$pkgdir/usr/share/icons/hicolor/scalable/apps/malawy-qraan.svg"
}
