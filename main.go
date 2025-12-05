// sgit.go
package main

import (
    "fmt"
    "io/ioutil"
    "os"
    "os/exec"
    "strings"
)

// model
func generateCommitMessage(diff string) string {
    if strings.Contains(diff, "fix") {
        return "fix: 修复问题"
    }
    if strings.Contains(diff, "add") || strings.Contains(diff, "new") {
        return "feat: 添加新功能"
    }
    return "chore: 常规更新"
}

// git diff --cached
func getStagedDiff() (string, error) {
    cmd := exec.Command("git", "diff", "--cached")
    out, err := cmd.Output()
    if err != nil {
        return "", err
    }
    return string(out), nil
}

// handle hook
func handleHook(commitFile string) error {
    diff, err := getStagedDiff()
    if err != nil {
        return err
    }
    if diff == "" {
        return nil // no staged changes
    }

    msg := generateCommitMessage(diff)

    // read original commit message
    content, err := ioutil.ReadFile(commitFile)
    if err != nil {
        return err
    }

    // write AI suggestion to commit message file
    newContent := fmt.Sprintf("%s\n\n%s", msg, string(content))
    return ioutil.WriteFile(commitFile, []byte(newContent), 0644)
}

func main() {
    args := os.Args
    if len(args) > 1 && args[1] == "--hook" && len(args) > 2 {
        commitFile := args[2]
        err := handleHook(commitFile)
        if err != nil {
            fmt.Println("sgit hook error:", err)
            os.Exit(1)
        }
    } else {
        fmt.Println("sgit: CLI usage or future commands")
    }
}
