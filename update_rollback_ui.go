package main

import (
	"os"
	"os/exec"
)

// Reopen only after both application and data rollback have succeeded and the
// transaction has released its storage locks. Headless/CI helpers remain quiet.
func reopenAfterVerifiedRollback(target string, chat bool, detail string) {
	if os.Getenv("GITHUB_ACTIONS") == "true" || contains(os.Args, "--no-browser") {
		return
	}
	loadLanguage()
	presentRollbackNotice(detail)
	args := []string{"--advisor", "--update-restored"}
	if chat {
		args[0] = "--chat"
	}
	c := exec.Command(target, args...)
	configureUpdateProcess(c)
	if c.Start() == nil {
		_ = c.Process.Release()
	}
}
