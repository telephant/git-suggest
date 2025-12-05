#!/bin/bash
HOOK_DIR=".git/hooks"
SGIT_PATH="/usr/local/bin/sgit"

mkdir -p $HOOK_DIR
echo "#!/bin/sh" > $HOOK_DIR/prepare-commit-msg
echo "exec $SGIT_PATH --hook \"\$1\"" >> $HOOK_DIR/prepare-commit-msg
chmod +x $HOOK_DIR/prepare-commit-msg

echo "sgit hook installed successfully!"
