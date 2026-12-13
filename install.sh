#!/usr/bin/env bash
# install.sh — Installa zettelnote sul sistema.
# Guido Cauli <guido.cauli@gmail.com>
#
# Uso:
#   ./install.sh              Installa in ~/.local/bin (default)
#   ./install.sh --system     Installa in /usr/local/bin (richiede root)
#   ./install.sh --prefix DIR Installa DIR/zettelnote
#   ./install.sh --uninstall  Rimuove il binario installato
#   ./install.sh --version    Mostra la versione del pacchetto
#
# Se non specificato, usa il binario più recente in dist/v*/ per la piattaforma corrente.
set -euo pipefail

APP="zettelnote"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DIST_DIR="${SCRIPT_DIR}/dist"

# ── Rileva piattaforma ──
detect_platform() {
    local os arch
    os="$(uname -s | tr '[:upper:]' '[:lower:]')"
    arch="$(uname -m)"
    case "$arch" in
        x86_64)        arch="amd64" ;;
        aarch64|arm64) arch="arm64" ;;
        *)             die "Architettura non supportata: $arch" ;;
    esac
    case "$os" in
        linux)  os="linux" ;;
        darwin) os="darwin" ;;
        *)      die "Sistema non supportato: $os" ;;
    esac
    echo "${os}/${arch}"
}

die() { echo "ERRORE: $*" >&2; exit 1; }
info() { echo "  $*"; }

# ── Trova il binario più recente ──
find_binary() {
    local platform="$1"
    local suffix="${platform%%/*}-${platform##*/}"
    local binname="${APP}-${suffix}"

    # Cerca in dist/v*/ dalla versione più alta.
    local candidate=""
    if [[ -d "$DIST_DIR" ]]; then
        candidate=$(find "$DIST_DIR" -name "$binname" -type f 2>/dev/null | sort -V | tail -1)
    fi

    # Fallback: build dal sorgente.
    if [[ -z "$candidate" || ! -x "$candidate" ]]; then
        info "Binario non trovato in dist/, compilo dal sorgente..."
        if ! command -v go &>/dev/null; then
            die "Go non installato. Installa Go o fornisci un binario in dist/."
        fi
        local version
        version=$(grep -oP 'var version = "\K[^"]+' "${SCRIPT_DIR}/main.go" 2>/dev/null || echo "0.0.0")
        info "Versione sorgente: ${version}"
        local tmpdir
        tmpdir=$(mktemp -d)
        trap 'rm -rf "$tmpdir"' EXIT
        (cd "$SCRIPT_DIR" && CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=${version}" -o "${tmpdir}/${binname}" .)
        candidate="${tmpdir}/${binname}"
        # Salva in dist per le prossime volte.
        mkdir -p "${DIST_DIR}/v${version}"
        cp "$candidate" "${DIST_DIR}/v${version}/${binname}"
    fi

    echo "$candidate"
}

# ── Determina la directory di installazione ──
install_dir=""
mode="install"

while [[ $# -gt 0 ]]; do
    case "$1" in
        --system|-s)
            install_dir="/usr/local/bin"
            shift ;;
        --prefix|-p)
            [[ $# -ge 2 ]] || die "--prefix richiede una directory"
            install_dir="$2"
            shift 2 ;;
        --uninstall|-u)
            mode="uninstall"
            shift ;;
        --version|-V)
            echo "${APP} installer"
            grep -oP 'var version = "\K[^"]+' "${SCRIPT_DIR}/main.go" 2>/dev/null || echo "sconosciuta"
            exit 0 ;;
        --help|-h)
            sed -n '2,14p' "$0" | sed 's/^# //'
            exit 0 ;;
        *)
            die "Argomento sconosciuto: $1 (usa --help)" ;;
    esac
done

# Default: ~/.local/bin
if [[ -z "$install_dir" ]]; then
    install_dir="${HOME}/.local/bin"
fi

# ── Uninstall ──
if [[ "$mode" == "uninstall" ]]; then
    target="${install_dir}/${APP}"
    if [[ -x "$target" ]]; then
        info "Rimuovo ${target}..."
        rm -f "$target"
        info "Fatto."
    else
        info "Nessuna installazione trovata in ${install_dir}/${APP}"
    fi
    exit 0
fi

# ── Install ──
platform=$(detect_platform)
info "Piattaforma: ${platform}"

binary=$(find_binary "$platform")
[[ -f "$binary" ]] || die "Binario non trovato"

# Versione del binario.
bin_version=$("$binary" --version 2>/dev/null | head -1 || echo "sconosciuta")
info "Binario: ${binary}"
info "Versione: ${bin_version}"

# Crea la directory se serve.
if [[ ! -d "$install_dir" ]]; then
    info "Creo ${install_dir}..."
    mkdir -p "$install_dir"
fi

target="${install_dir}/${APP}"

# Backup dell'eventuale versione precedente.
if [[ -f "$target" ]]; then
    old_version=$("$target" --version 2>/dev/null | head -1 || echo "sconosciuta")
    info "Versione precedente: ${old_version}"
    backup="${target}.bak"
    cp "$target" "$backup"
    info "Backup: ${backup}"
fi

# Copia e rendi eseguibile.
# Usa mv invece di cp: sovrascrive anche se il binario è in esecuzione
# (unlink+rename atomico, il processo vecchio continua col vecchio inode).
tmp_target="${target}.new.$$"
cp "$binary" "$tmp_target"
chmod +x "$tmp_target"
mv -f "$tmp_target" "$target"
info "Installato: ${target}"

# Verifica.
if "$target" --version &>/dev/null; then
    info "Verifica: $("$target" --version | head -1)"
else
    die "Il binario installato non risponde a --version"
fi

# Controlla se la directory è nel PATH.
if ! echo "$PATH" | tr ':' '\n' | grep -qx "$install_dir"; then
    echo
    echo "  ATTENZIONE: ${install_dir} non è nel PATH."
    echo "  Aggiungi questa riga al tuo ~/.bashrc o ~/.zshrc:"
    echo
    echo "    export PATH=\"${install_dir}:\$PATH\""
    echo
fi

echo
info "Installazione completata. Lancia con: ${APP}"