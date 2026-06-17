package utils

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// содержит полный результат выполнения внешней команды
type RunResult struct {
	Command  string
	Stdout   string
	Stderr   string
	ExitCode int
	Err      error
}

// Success returns true if the command completed without errors
func (r RunResult) Success() bool {
	return r.Err == nil && r.ExitCode == 0
}

// выполняет команду с выводом прогресса в консоль.
func Run(name string, args ...string) RunResult {
	return RunWithDisplay(buildCmdStr(name, args), name, args...)
}

// выполняет команду с безопасной строкой отображения.
// Используется, когда реальные аргументы содержат секреты или временные файлы.
func RunWithDisplay(display string, name string, args ...string) RunResult {
	fmt.Printf("  [INFO] Выполнение: %s\n", display)

	outBytes, errBytes, exitCode, err := runCmd(name, args)

	result := RunResult{
		Command:  display,
		Stdout:   strings.TrimSpace(string(outBytes)),
		Stderr:   strings.TrimSpace(string(errBytes)),
		ExitCode: exitCode,
		Err:      err,
	}

	if err != nil {
		fmt.Printf("  [ERROR] Команда завершилась с кодом %d.\n", exitCode)
		if result.Stderr != "" {
			fmt.Printf("  [ERROR] Stderr: %s\n", result.Stderr)
		}
	} else {
		if result.Stdout != "" {
			fmt.Printf("  [INFO] Вывод: %s\n", result.Stdout)
		}
	}

	return result
}

// выполняет команду без какого-либо вывода в консоль
func RunSilent(name string, args ...string) RunResult {
	outBytes, errBytes, exitCode, err := runCmd(name, args)
	return RunResult{
		Command:  buildCmdStr(name, args),
		Stdout:   strings.TrimSpace(string(outBytes)),
		Stderr:   strings.TrimSpace(string(errBytes)),
		ExitCode: exitCode,
		Err:      err,
	}
}

func RunCapture(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

func RunWithInput(display string, input []byte, name string, args ...string) RunResult {
	fmt.Printf("  [INFO] Выполнение: %s\n", display)

	cmd := exec.Command(name, args...)
	cmd.Stdin = bytes.NewReader(input)

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	result := RunResult{
		Command:  display,
		Stdout:   strings.TrimSpace(outBuf.String()),
		Stderr:   strings.TrimSpace(errBuf.String()),
		ExitCode: exitCode,
		Err:      err,
	}

	if err != nil {
		fmt.Printf("  [ERROR] Команда завершилась с кодом %d.\n", exitCode)
		if result.Stderr != "" {
			fmt.Printf("  [ERROR] Stderr: %s\n", result.Stderr)
		}
	} else if result.Stdout != "" {
		fmt.Printf("  [INFO] Вывод: %s\n", result.Stdout)
	}

	return result
}

func IsCommandAvailable(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func runCmd(name string, args []string) (stdout, stderr []byte, exitCode int, err error) {
	cmd := exec.Command(name, args...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err = cmd.Run()
	stdout = outBuf.Bytes()
	stderr = errBuf.Bytes()
	exitCode = 0

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}
	return
}

func buildCmdStr(name string, args []string) string {
	if len(args) == 0 {
		return name
	}
	return name + " " + strings.Join(args, " ")
}
