package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
)

type PkgCmd struct {
	Name   string   `yaml:"name"`
	Cmd    string   `yaml:"cmd"`
	Enable *bool    `yaml:"enable"`
	Pkgs   []string `yaml:"pkgs"`
}

type Cmd struct {
	Name   string   `yaml:"name"`
	Enable *bool    `yaml:"enable"`
	Cmds   []string `yaml:"cmds"`
}

type Manager struct {
	PkgCmd  []PkgCmd `yaml:"pkg_cmd"`
	PreCmd  []Cmd    `yaml:"pre_cmd"`
	PostCmd []Cmd    `yaml:"post_cmd"`

	f       *os.File
	homeDir string
}

const (
	LOG_FILE = "rice_manager.log"

	RED_COLOR    = "\033[31m"
	GREEN_COLOR  = "\033[32m"
	YELLOW_COLOR = "\033[33m"
	BLUE_COLOR   = "\033[34m"
	PURPLE_COLOR = "\033[35m"
	CYAN_COLOR   = "\033[36m"
	RESET_COLOR  = "\033[0m"
)

// (stdoutText, fileText)
func FormatText(c string, header string, msg string) (string, string) {
	stdoutText := fmt.Sprintf("[%s%s%s] %s", c, header, RESET_COLOR, msg)
	fileText := fmt.Sprintf("[%s] %s", header, msg)
	return stdoutText, fileText
}

// write on file and stdout
func (m *Manager) Write(fileText string, stdoutText string) {
	var output strings.Builder

	if fileText == "\n" {
		output.WriteString(fileText)
	} else {
		now := time.Now().Local().Format("Jan 2, 2006 - 3:04 PM")
		fmt.Fprintf(&output, "%s: %s", now, fileText)
	}

	fmt.Printf("%s", stdoutText)
	m.f.WriteString(output.String())
}

func (m *Manager) exec_cmd(cmd string) error {
	c := exec.Command("sh", "-ec", cmd)

	currDir, err := os.Getwd()
	if err != nil {
		return err
	}

	c.Dir = currDir
	c.Stdin = os.Stdin

	c.Stdout = m.f
	c.Stderr = m.f

	// NOTE: store sucess and failed cmds (task) to database (sqlite)

	err = c.Run()
	if err != nil {
		return err
	}

	return nil
}

func (m *Manager) handleCmd(cmd []Cmd, cmd_type string) {
	if len(cmd) == 0 {
		stdoutText, fileText := FormatText(YELLOW_COLOR, "WARN", fmt.Sprintf("%s: no cmds to execute", cmd_type))
		m.Write(fileText, stdoutText)
		return
	}

	stdoutText, fileText := FormatText(YELLOW_COLOR, "STARTING", fmt.Sprintf("%s\n", cmd_type))
	m.Write(fileText, stdoutText)

	for i := range len(cmd) {
		if cmd[i].Enable == nil {
			defaultEnable := true
			cmd[i].Enable = &defaultEnable
		}

		if *cmd[i].Enable == false {
			stdoutText, fileText := FormatText(CYAN_COLOR, "SKIP", fmt.Sprintf("%s: %s\n", cmd_type, cmd[i].Name))
			m.Write(fileText, stdoutText)
			continue
		}

		if len(cmd[i].Cmds) == 0 {
			stdoutText, fileText := FormatText(CYAN_COLOR, "SKIP", fmt.Sprintf("%s: %s => no cmds to execute\n", cmd_type, cmd[i].Name))
			m.Write(fileText, stdoutText)
			continue
		}

		var cmds strings.Builder

		for _, c := range cmd[i].Cmds {
			var new_cmd strings.Builder

			for i := range len(c) {
				if c[i] == '~' {
					new_cmd.WriteString(m.homeDir)
				} else {
					new_cmd.WriteByte(c[i])
				}
			}

			cmds.WriteString(new_cmd.String())
			cmds.WriteByte('\n')
		}

		stdoutText, fileText := FormatText(PURPLE_COLOR, "EXECUTING", fmt.Sprintf("%s: %s\n", cmd_type, cmd[i].Name))
		m.Write(fileText, stdoutText)
		err := m.exec_cmd(cmds.String())
		if err != nil {
			var allCmds strings.Builder

			isStart := true
			for i, taskChar := range cmds.String() {
				if taskChar == '\n' {
					allCmds.WriteString("'")

					if i != len(cmds.String())-1 {
						allCmds.WriteString(", ")
					}

					isStart = true
				} else {
					if isStart {
						allCmds.WriteByte('\'')
						isStart = false
					}

					allCmds.WriteRune(taskChar)
				}
			}

			stdoutText, fileText := FormatText(RED_COLOR, "ERROR", fmt.Sprintf("%s: %s => [%s]\n", cmd_type, cmd[i].Name, allCmds.String()))
			m.Write(fileText, stdoutText)
			continue
		}

		stdoutText, fileText = FormatText(GREEN_COLOR, "DONE", fmt.Sprintf("%s: %s\n", cmd_type, cmd[i].Name))
		m.Write(fileText, stdoutText)
	}

	m.Write("\n", "\n")
}

func (m *Manager) handlePkg() {
	if len(m.PkgCmd) == 0 {
		stdoutText, fileText := FormatText(YELLOW_COLOR, "WARN", "PKG_CMD: no pkg_manager\n")
		m.Write(fileText, stdoutText)
		return
	}

	for i := range len(m.PkgCmd) {
		if m.PkgCmd[i].Enable == nil {
			defaultEnable := true
			m.PkgCmd[i].Enable = &defaultEnable
		}

		if *m.PkgCmd[i].Enable == false {
			stdoutText, fileText := FormatText(CYAN_COLOR, "SKIP", fmt.Sprintf("PKG_CMD: %s\n\n", m.PkgCmd[i].Name))
			m.Write(fileText, stdoutText)
			continue
		}

		if len(m.PkgCmd[i].Pkgs) == 0 {
			stdoutText, fileText := FormatText(YELLOW_COLOR, "WARN", fmt.Sprintf("PKG_CMD: %s => no packages to install \n", m.PkgCmd[i].Name))
			m.Write(fileText, stdoutText)
			continue
		}

		stdoutText, fileText := FormatText(PURPLE_COLOR, "STARTING", fmt.Sprintf("PKG_CMD: %s\n", m.PkgCmd[i].Name))
		m.Write(fileText, stdoutText)

		for _, pkg := range m.PkgCmd[i].Pkgs {
			cmd := fmt.Sprintf("%s %s", m.PkgCmd[i].Cmd, pkg)

			stdoutText, fileText := FormatText(PURPLE_COLOR, "STARTING", fmt.Sprintf("%s: %s\n", m.PkgCmd[i].Name, pkg))
			m.Write(fileText, stdoutText)

			err := m.exec_cmd(cmd)
			if err != nil {
				stdoutText, fileText := FormatText(RED_COLOR, "ERROR", fmt.Sprintf("PKG_CMD: %s => %s\n", m.PkgCmd[i].Name, cmd))
				m.Write(fileText, stdoutText)
				continue
			}

			stdoutText, fileText = FormatText(PURPLE_COLOR, "INSTALLED", fmt.Sprintf("PKG_CMD: %s => %s\n", m.PkgCmd[i].Name, pkg))
			m.Write(fileText, stdoutText)
		}

		m.Write("\n", "\n")
	}
}

func (m *Manager) Run() {
	f, err := os.OpenFile(LOG_FILE, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		// NOTE: we don't exit the program since logging is not necessarily required for the program to work
		fmt.Fprintf(os.Stderr, "[WARN] failed to open log file: %v\n", err)
	}

	m.f = f
	defer f.Close()

	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[ERROR] no user home dir found: %v\n", err)
		os.Exit(69)
	}

	m.homeDir = homeDir

	// run cmd
	m.handleCmd(m.PreCmd, "PRE_CMD")
	m.handlePkg()
	m.handleCmd(m.PostCmd, "POST_CMD")
}

func main() {
	args := os.Args

	if len(args) == 1 || len(args) > 2 {
		fmt.Fprintf(os.Stderr, "invalid args: rice_manager <cfg-file-path>\n")
		return
	}

	cfgPath := args[1]

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid cfg yaml file path: %s\n", cfgPath)
		return
	}

	var m Manager
	err = yaml.UnmarshalWithOptions(data, &m, yaml.DisallowUnknownField())
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse cfg yaml file: %v\n", err)
		return
	}

	m.Run()
}
