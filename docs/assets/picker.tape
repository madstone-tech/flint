Output docs/assets/picker.gif

Require bash

Set Shell "bash"
Set FontSize 24
Set Width 1100
Set Height 620
Set TypingSpeed 40ms

Hide
Type "export HOME=$(mktemp -d)"
Enter
Type "export AWS_CONFIG_FILE=$PWD/internal/cli/testdata/aws/config"
Enter
Type "export AWS_SHARED_CREDENTIALS_FILE=$PWD/internal/cli/testdata/aws/credentials"
Enter
Type "export AWS_EC2_METADATA_DISABLED=true"
Enter
Type "export TERM=xterm-256color"
Enter
Type "export PS1='$ '"
Enter
Type "clear"
Enter
Show

Type "flint > /dev/null"
Sleep 500ms
Enter
Sleep 1s

Type "prod"
Sleep 700ms

Down
Sleep 300ms
Down
Sleep 300ms
Up
Sleep 300ms
Enter
Sleep 1s