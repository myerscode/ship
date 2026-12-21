# ship changelog: writes CHANGELOG.md from the tagged releases, then validates it.
Source vhs/settings.tape
Output docs/gifs/changelog.gif
Set Height 720
Source vhs/project.tape

Type "ship changelog" Enter
Wait+Screen /Do you want to proceed/
Sleep 2s
Type "y"
Wait+Screen /Changelog updated/
Sleep 1s
Type "clear && cat CHANGELOG.md" Enter
Sleep 4s
Type "clear && ship changelog --validate" Enter
Wait+Screen /No issues found/
Sleep 3s
