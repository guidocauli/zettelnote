# zettelnote

**[🇮🇹 Italiano](README.it.md)** | **[🇬🇧 English](README.en.md)**

TUI Zettelkasten per il terminale — browser a due pannelli, editor markdown con syntax highlighting, backlinks navigabili, ricerca istantanea e rendering glamour.

Terminal Zettelkasten TUI — two-panel browser, markdown editor with syntax highlighting, navigable backlinks, instant search and glamour rendering.

---

## Quick start / Avvio rapido

```bash
git clone https://github.com/guidocauli/zettelnote.git
cd zettelnote
bash build.sh 0.5.4
bash install.sh
zettelnote ~/my-notes
```

## Installazione / Installation

| Metodo | Comando |
|--------|---------|
| **Da sorgenti** | `git clone … && bash build.sh && bash install.sh` |
| **Binario precompilato** | Scarica da [Releases](https://github.com/guidocauli/zettelnote/releases) |
| **Build manuale** | `CGO_ENABLED=0 go build -ldflags "-s -w" -o zettelnote .` |

Per la guida completa all'installazione su Linux, macOS e Windows, consulta:

- **[README.it.md](README.it.md)** — documentazione completa in italiano
- **[README.en.md](README.en.md)** — full documentation in English

## Licenza / License

GPL-3.0 — vedi [LICENSE](LICENSE) / see [LICENSE](LICENSE)

---

**Autore / Author:** Guido Cauli &lt;guido.cauli@gmail.com&gt;