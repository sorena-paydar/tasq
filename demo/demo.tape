# VHS tape that records demo/demo.gif for the README.
# Render with: make demo   (requires vhs: brew install vhs)
# Uses a throwaway TASQ_DATA_DIR seeded from demo/tasks.json so the
# recording never touches real task data.

Output demo/demo.gif

Set FontSize 16
Set Width 1100
Set Height 640
Set Padding 12
Set Theme "tokyonight"
Set TypingSpeed 60ms

Hide
Type "export TASQ_DATA_DIR=$(mktemp -d) && cp demo/tasks.json $TASQ_DATA_DIR/tasks.json && clear"
Enter
Sleep 500ms
Show

Type "tasq"
Sleep 800ms
Enter
Sleep 2.5s

# Open subtasks & notes on the Homebrew task (row 2) and finish
# its last subtask — the progress bar goes 66% -> 100%
Type "j"
Sleep 600ms
Tab
Sleep 2s
Type "j"
Sleep 400ms
Type "j"
Sleep 500ms
Type " "
Sleep 2s
Escape
Sleep 1.5s

# Toggle a task done and back
Type "j"
Sleep 400ms
Type "j"
Sleep 500ms
Type " "
Sleep 1.3s
Type " "
Sleep 800ms

# Fuzzy search
Type "/"
Sleep 600ms
Type "relea"
Sleep 1.5s
Escape
Sleep 800ms

# Create a new task
Type "n"
Sleep 1s
Type "Star tasq on GitHub"
Sleep 600ms
Down
Sleep 300ms
Type "tasq"
Sleep 400ms
Down
Sleep 300ms
Type "community"
Sleep 400ms
Down
Sleep 300ms
Right
Sleep 300ms
Right
Sleep 600ms
Enter
Sleep 1.2s

# Jump to the bottom to show the task that was just created
Type "G"
Sleep 1.8s
Type "g"
Sleep 800ms

# Cycle themes
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.5s

# Keybindings popup
Type "?"
Sleep 2.5s
Escape
Sleep 1.5s
