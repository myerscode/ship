# ship changelog show: prints entries from CHANGELOG.md as markdown or JSON.
Source vhs/settings.tape
Output docs/gifs/changelog-show.gif
Set Height 640
Source vhs/project.tape

Hide
Type "ship changelog --auto-approve --silent && clear" Enter
Sleep 1s
Show

Type "ship changelog show --latest" Enter
Sleep 3s
Type "clear && ship changelog show 1.0.0..1.1.0 --format json | head -24" Enter
Sleep 4s
