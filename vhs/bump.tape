# ship bump: works out the next version from the commits and tags it.
Source vhs/settings.tape
Output docs/gifs/bump.gif
Set Height 440
Source vhs/project.tape

Type "ship bump --dry-run" Enter
Wait+Screen /Dry run complete/
Sleep 2s
Type "ship bump" Enter
Wait+Screen /Do you want to proceed/
Sleep 2s
Type "y"
Wait+Screen /Tag created/
Sleep 1s
Type "git tag" Enter
Sleep 3s
