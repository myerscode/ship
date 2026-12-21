# ship release: bump, changelog, commit and tag in one step.
Source vhs/settings.tape
Output docs/gifs/release.gif
Set Height 600
Source vhs/project.tape

Type "ship release --dry-run" Enter
Wait+Screen /Dry run complete/
Sleep 3s
Type "clear && ship release" Enter
Wait+Screen /Do you want to proceed/
Sleep 2s
Type "y"
Wait+Screen /Release completed/
Sleep 1s
Type "git log --oneline -3 && git tag" Enter
Sleep 4s
