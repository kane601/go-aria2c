package aria2c

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os/exec"

	tools "github.com/kane601/go-ytools/utils"
)

var debug bool

func SetDebug(b bool) {
	debug = b
}

type ProcessSink func(filesize, downed, speed, eta int64)

func Download(ctx context.Context, url, dst string, sink ProcessSink) (err error) {
	err = download(ctx, url, dst, sink)
	if isRetryError(err) {
		tools.RemoveFile(dst)
		tools.RemoveFile(dst + ".aria2")
		err = download(ctx, url, dst, sink)
	}
	return
}

func download(ctx context.Context, url, dst string, sink ProcessSink) (err error) {
	tools.CreateDirs(tools.PathParent(dst))
	args := []string{
		"--console-log-level=error",
		"--enable-color=false",
		"--summary-interval=0",
		"--check-certificate=false",
		"--human-readable=false",
		"--truncate-console-readout=false",
		"--file-allocation=none",
		"--allow-overwrite=true",
		"-d", tools.PathParent(dst),
		"-o", tools.PathName(dst),
		"-c", url,
	}

	cmd := tools.CommandNoWin(tools.LocalPath("aria2c"), args...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}

	err = cmd.Start()
	if err != nil {
		return
	}

	isRunning := true
	ctx, cancleFun := context.WithCancel(ctx)
	isKill := false
	go func() {
		<-ctx.Done()
		if isRunning {
			isKill = true
			if !tools.SendCtrlCWait(cmd.Process) {
				fmt.Println("force kill aria2c")
				cmd.Process.Kill()
			}
		}
	}()

	success := false
	go func() {
		r := bufio.NewReader(stdout)
		for {
			line, e := readEntryLine(r)
			if debug {
				fmt.Println(line)
			}
			if e != nil {
				break
			}
			success = parseProcess(line, sink)
			if success {
				break
			}
		}
	}()

	err = cmd.Wait()
	isRunning = false
	cancleFun()

	if success && sink != nil {
		size := tools.FileSize(dst)
		sink(size, size, 0, 0)
	}

	if success && err != nil {
		fmt.Println(err)
		err = nil
	}

	if err != nil && !isKill {
		fmt.Println("airac2c cmd:", cmd.Args)
	}
	return
}

func DryRun(url string) (filesize int64, err error) {
	args := []string{
		"--console-log-level=error",
		"--enable-color=false",
		"--summary-interval=0",
		"--check-certificate=false",
		"--human-readable=false",
		"--truncate-console-readout=false",
		"--dry-run=true",
		"-c", url,
	}

	cmd := tools.CommandNoWin(tools.LocalPath("aria2c"), args...)

	by, err := cmd.Output()

	if len(by) > 0 {
		r := bufio.NewReader(bytes.NewReader(by))
		for {
			line, e := readEntryLine(r)
			if debug {
				fmt.Println(line)
			}
			if e != nil {
				break
			}
			parseProcess(line, func(size, _, _, _ int64) {
				if size > 0 {
					filesize = size
				}
			})
		}
	}

	if err == nil && filesize == 0 {
		filesize = tools.GetURLFileSize(url)
	}
	return
}

func IsNetError(err error) bool {
	if err == nil {
		return false
	}
	if ee, ok := err.(*exec.ExitError); ok {
		code := ee.ExitCode()
		if code == 2 || code == 3 || code == 4 || code == 5 || code == 6 {
			return true
		}
	}
	return false
}

func isRetryError(err error) bool {
	if err == nil {
		return false
	}
	if ee, ok := err.(*exec.ExitError); ok {
		code := ee.ExitCode()
		if code == 1 {
			return true
		}
	}
	return false
}

func IsLocalRuning() bool {
	return isProcessRuning(tools.LocalPath("aria2c"))
}
