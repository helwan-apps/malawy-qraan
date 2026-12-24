# Maintainer: local build
pkgname=malawy-qraan
pkgver=1.0.0
pkgrel=2
pkgdesc='Quran reader, prayer times, adhan, Hijri calendar and Quran radio'
arch=('x86_64' 'aarch64')
url='https://github.com/CHANGE-ME/malawy-qraan'
license=('MIT')
depends=('webkit2gtk-4.1' 'gtk3' 'mpv' 'libnotify')
makedepends=('go' 'gcc' 'pkgconf' 'unzip')
optdepends=('noto-fonts: Arabic UI font' 'ttf-amiri: Quranic font' 'ttf-scheherazade-new: Quranic font alternative' 'pipewire: voice recording (pw-record)' 'ffmpeg: media tools')
options=('!lto')

_is_project() {
  [[ -f "$1/go.mod" && -d "$1/frontend" && -d "$1/internal" && -d "$1/packaging" ]]
}

prepare() {
  local candidate archive extracted source_root=''
  local -a roots=("$startdir" "$HOME/Downloads" "$HOME/Desktop" "$HOME")

  # First: look for an already extracted project, including nested folders.
  for candidate_root in "${roots[@]}"; do
    [[ -d "$candidate_root" ]] || continue
    while IFS= read -r -d '' candidate; do
      if _is_project "${candidate%/go.mod}"; then
        source_root="${candidate%/go.mod}"
        break 2
      fi
    done < <(find "$candidate_root" -maxdepth 5 -type f -name go.mod -print0 2>/dev/null)
  done

  # Second: locate and unpack a project archive if no folder was found.
  if [[ -z "$source_root" ]]; then
    extracted="$srcdir/source-unpacked"
    mkdir -p "$extracted"
    for candidate_root in "${roots[@]}"; do
      [[ -d "$candidate_root" ]] || continue
      while IFS= read -r -d '' archive; do
        case "$archive" in
          *.zip) unzip -oq "$archive" -d "$extracted" || continue ;;
          *.tar.gz|*.tgz) tar -xzf "$archive" -C "$extracted" || continue ;;
          *.tar.xz) tar -xJf "$archive" -C "$extracted" || continue ;;
          *.tar.bz2) tar -xjf "$archive" -C "$extracted" || continue ;;
          *.tar) tar -xf "$archive" -C "$extracted" || continue ;;
          *) continue ;;
        esac
        while IFS= read -r -d '' candidate; do
          if _is_project "${candidate%/go.mod}"; then
            source_root="${candidate%/go.mod}"
            break 3
          fi
        done < <(find "$extracted" -maxdepth 7 -type f -name go.mod -print0 2>/dev/null)
      done < <(find "$candidate_root" -maxdepth 3 -type f \( -name 'malawy-qraan*.zip' -o -name 'malawy-qraan*.tar' -o -name 'malawy-qraan*.tar.gz' -o -name 'malawy-qraan*.tgz' -o -name 'malawy-qraan*.tar.xz' -o -name 'malawy-qraan*.tar.bz2' \) -print0 2>/dev/null)
    done
  fi

  if [[ -z "$source_root" ]]; then
    error 'لم أجد ملفات المشروع. ضع مجلد المشروع أو أرشيف malawy-qraan بجوار PKGBUILD أو داخل Downloads.'
    return 1
  fi

  rm -rf "$srcdir/build"
  mkdir -p "$srcdir/build"
  cp -a "$source_root"/. "$srcdir/build/"
  cd "$srcdir/build"
  export GOPATH="$srcdir/gopath"
  go mod tidy
  go mod download
}

build() {
  cd "$srcdir/build"
  export GOPATH="$srcdir/gopath" CGO_ENABLED=1
  go build -trimpath -modcacherw -tags 'desktop,production,webkit2_41' \
    -ldflags '-s -w -linkmode external' -o malawy-qraan .
}

package() {
  cd "$srcdir/build"
  install -Dm755 malawy-qraan "$pkgdir/usr/bin/malawy-qraan"
  install -Dm644 packaging/malawy-qraan.service "$pkgdir/usr/lib/systemd/user/malawy-qraan.service"
  install -Dm644 packaging/malawy-qraan.desktop "$pkgdir/usr/share/applications/malawy-qraan.desktop"
  install -Dm644 packaging/malawy-qraan-tray.desktop "$pkgdir/etc/xdg/autostart/malawy-qraan-tray.desktop"
  install -Dm644 packaging/malawy-qraan.svg "$pkgdir/usr/share/icons/hicolor/scalable/apps/malawy-qraan.svg"
}
