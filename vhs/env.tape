# ship env: every setting with its current value, default and where it came from.
Source vhs/settings.tape
Output docs/gifs/env.gif
Set Height 1000
Source vhs/project.tape

Type "SHIP_PUSH=true ship env" Enter
Wait+Screen /Source Legend/
Sleep 5s
