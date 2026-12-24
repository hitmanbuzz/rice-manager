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

const LOG_FILE = "rice_manager.log"

// write on file and stdout
func (m *Manager) Write(msg string) {
	var output strings.Builder

	if msg == "\n" {
		output.WriteString(msg)
	} else {
		now := time.Now().Local().Format("Jan 2, 2006 - 3:04 PM")
		fmt.Fprintf(&output, "%s: %s", now, msg)
	}

	fmt.Printf("%s", msg)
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
		m.Write(fmt.Sprintf("[WARN] %s: no cmds to execute\n", cmd_type))
		return
	}

	m.Write(fmt.Sprintf("[STARTING] %s\n", cmd_type))

	for i := range len(cmd) {
		if cmd[i].Enable == nil {
			defaultEnable := true
			cmd[i].Enable = &defaultEnable
		}

		if *cmd[i].Enable == false {
			m.Write(fmt.Sprintf("[SKIP] %s: %s\n", cmd_type, cmd[i].Name))
			continue
		}

		if len(cmd[i].Cmds) == 0 {
			m.Write(fmt.Sprintf("[WARN] %s: %s => no cmds to execute\n", cmd_type, cmd[i].Name))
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

		m.Write(fmt.Sprintf("[EXECUTING] %s - %s\n", cmd_type, cmd[i].Name))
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

			m.Write(fmt.Sprintf("[ERROR] %s: %s => [%s]\n", cmd_type, cmd[i].Name, allCmds.String()))
			continue
		}

		m.Write(fmt.Sprintf("[DONE] %s: %s\n", cmd_type, cmd[i].Name))
	}

	m.Write("\n")
}

func (m *Manager) handlePkg() {
	if len(m.PkgCmd) == 0 {
		m.Write("[WARN] PKG_CMD: no pkg_manager\n")
		return
	}

	for i := range len(m.PkgCmd) {
		if m.PkgCmd[i].Enable == nil {
			defaultEnable := true
			m.PkgCmd[i].Enable = &defaultEnable
		}

		if *m.PkgCmd[i].Enable == false {
			m.Write(fmt.Sprintf("[SKIP] PKG_CMD: %s\n\n", m.PkgCmd[i].Name))
			continue
		}

		if len(m.PkgCmd[i].Pkgs) == 0 {
			m.Write(fmt.Sprintf("[WARN] PKG_CMD: %s => no packages to install\n", m.PkgCmd[i].Name))
			continue
		}

		m.Write(fmt.Sprintf("[STARTING] PKG_CMD - %s\n", strings.ToUpper(m.PkgCmd[i].Name)))

		for _, pkg := range m.PkgCmd[i].Pkgs {
			cmd := fmt.Sprintf("%s %s", m.PkgCmd[i].Cmd, pkg)

			m.Write(fmt.Sprintf("[INSTALLING] %s: %s\n", m.PkgCmd[i].Name, pkg))

			err := m.exec_cmd(cmd)
			if err != nil {
				m.Write(fmt.Sprintf("[ERROR] PKG_CMD: %s => `%s`\n", m.PkgCmd[i].Name, cmd))
				continue
			}

			m.Write(fmt.Sprintf("[INSTALLED] PKG_CMD: %s => %s\n", m.PkgCmd[i].Name, pkg))
		}

		m.Write("\n")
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
