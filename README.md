```
 ██████╗  ██████╗     ██████╗  ██████╗  ██████╗ ██████╗
██╔════╝ ██╔═══██╗   ██╔══██╗██╔═══██╗██╔═══██╗██╔══██╗
██║  ███╗██║   ██║   ██████╔╝██║   ██║██║   ██║██████╔╝
██║   ██║██║   ██║   ██╔═══╝ ██║   ██║██║   ██║██╔═══╝
╚██████╔╝╚██████╔╝   ██║     ╚██████╔╝╚██████╔╝██║
 ╚═════╝  ╚═════╝    ╚═╝      ╚═════╝  ╚═════╝ ╚═╝
```

A terminal word-chain puzzle game. Start from a random word and reach **poop** by changing one letter at a time. Every step must be a real word. No move limit. The joy is in the 45-step walk of shame.

## Install

### Via Go

```sh
go install github.com/jameynakama/gopoop/cmd/gopoop@latest
```

### Via Brew

```sh
brew tap jameynakama/tap
brew trust jameynakama/tap
brew install gopoop
```

Then just run:

```sh
gopoop

# if on macOS, you must remove this from the quarantine (i'm not paying them $100 for this)
xattr -d com.apple.quarantine $(which gopoop)
gopoop
```

## How to play

Each turn, type a word that differs from your current word by exactly one letter. Invalid guesses don't count as turns. Keep going until you reach the target.

```
▶ [f][l][e][w]     ← your current word
  [f][l][e][d]
  [f][l][e][d]     ← matching letters highlighted
  ...
  [p][o][o][p]     ← you win
```

## Options

- **Difficulty** -- Easy, Medium, or Hard controls how far your starting word is from the target
- **Word length** -- 4, 5, or 6 letters
- **Custom target** -- type any valid word and the game rebuilds around it

## Sharing

After a game, select **Share** to see a copyable summary:

```
gopoop  ·  medium  ·  flew → poop  ·  9 turns (+2)

⬛⬛⬛⬛
⬛⬛⬛⬛
🟣⬛⬛⬛
🟣🟣⬛⬛
🟣🟣⬛🟣
🟣🟣🟣🟣
```

## Build from source

```sh
git clone https://github.com/jameynakama/gopoop
cd gopoop
just words  # need `just` installed, or simply do what the "words" command does in your shell
go build -o bin/gopoop ./cmd/gopoop
```

## Tech

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), and [Bubbles](https://github.com/charmbracelet/bubbles) from the [Charm](https://charm.sh) ecosystem.
