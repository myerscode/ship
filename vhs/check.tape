# ship check: lists commits since the last tag that break the conventional commit format.
Source vhs/settings.tape
Output docs/gifs/check.gif
Set Height 320
Source vhs/project.tape

Type "git log --oneline v1.1.0..HEAD" Enter
Sleep 2s
Type "ship check" Enter
Wait+Screen /do not follow/
Sleep 4s
