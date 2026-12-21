# Hidden setup shared by every recording: the binary built at the repository
# root stands in for an installed ship, an empty HOME keeps the recorder's own
# ~/.ship.yaml and git config out of the picture, and vhs/demo-repo.sh builds the
# sample project the commands run in.
Hide
Type "export PATH=$PWD:$PATH HOME=/tmp/ship-demo-home && rm -rf $HOME && mkdir -p $HOME && vhs/demo-repo.sh /tmp/ship-demo && cd /tmp/ship-demo && clear" Enter
Sleep 1s
Show
Sleep 500ms
