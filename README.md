# zettelnote

**[🇮🇹 Italiano](README.it.md)** | **[🇬🇧 English](README.en.md)**

---

## 🇮🇹 Italiano

### Cos'è

**zettelnote** è un client Zettelkasten da terminale (TUI) con browser a due pannelli, editor markdown con syntax highlighting, backlinks navigabili, ricerca istantanea stile fzf e rendering markdown con glamour.

### Avvio rapido

```bash
git clone https://github.com/guidocauli/zettelnote.git
cd zettelnote
bash build.sh 0.5.4
bash install.sh
zettelnote ~/my-notes
```

### Installazione

| Metodo | Comando |
|--------|---------|
| **Da sorgenti** | `git clone … && bash build.sh && bash install.sh` |
| **Binario precompilato** | Scarica da [Releases](https://github.com/guidocauli/zettelnote/releases) |
| **Build manuale** | `CGO_ENABLED=0 go build -ldflags "-s -w" -o zettelnote .` |

Documentazione completa: **[README.it.md](README.it.md)**

---

## 🇬🇧 English

### What is it

**zettelnote** is a terminal Zettelkasten client (TUI) with a two-panel browser, markdown editor with syntax highlighting, navigable backlinks, instant fzf-style search, and glamour markdown rendering.

### Quick start

```bash
git clone https://github.com/guidocauli/zettelnote.git
cd zettelnote
bash build.sh 0.5.4
bash install.sh
zettelnote ~/my-notes
```

### Installation

| Method | Command |
|--------|---------|
| **From source** | `git clone … && bash build.sh && bash install.sh` |
| **Pre-built binary** | Download from [Releases](https://github.com/guidocauli/zettelnote/releases) |
| **Manual build** | `CGO_ENABLED=0 go build -ldflags "-s -w" -o zettelnote .` |

Full documentation: **[README.en.md](README.en.md)**

---

## License / Licenza

GPL-3.0 — see [LICENSE](LICENSE)

---

**Autore / Author:** Guido Cauli &lt;guido.cauli@gmail.com&gt;