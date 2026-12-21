# Shared look for every ship recording. Sourced first by each tape; the tape then
# sets its own Output and Height. Run tapes from the repository root after
# building ship there:
#
#   go build -o ship . && vhs vhs/release.tape    # or: make gifs
#
# The font is named so a local recording matches CI, where the VHS action
# installs JetBrains Mono; install it locally with
# `brew install --cask font-jetbrains-mono`.
Set Shell bash
Set FontFamily "JetBrains Mono"
Set FontSize 14
Set Width 1200
Set Theme "Catppuccin Mocha"
Set Padding 16
Set WindowBar Colorful
Set BorderRadius 8
Set CursorBlink false
Set TypingSpeed 40ms
Set Framerate 24
Set WaitTimeout 20s
