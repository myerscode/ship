# ship init: the interactive wizard writes a .ship.yaml for the project.
Source vhs/settings.tape
Output docs/gifs/init.gif
Set Height 560
Source vhs/project.tape

Type "ship init" Enter
Wait+Screen /Push tags/
Sleep 1s
Type "n"
Wait+Screen /Auto-approve/
Sleep 1s
Type "n"
Wait+Screen /separate release commits/
Sleep 1s
Type "y"
Wait+Screen /Created .ship.yaml/
Sleep 1s
Type "cat .ship.yaml" Enter
Sleep 4s
