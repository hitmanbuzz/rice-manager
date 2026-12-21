package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/goccy/go-yaml"
)

// https://gist.github.com/JBlond/2fea43a3049b38287e5e9cefc87b2124

// BRIGHT FG COLOR VERSION
const (
	RESET_COLOR  = "\033[0m"
	RED_COLOR    = "\033[91m"
	GREEN_COLOR  = "\033[92m"
	YELLOW_COLOR = "\033[93m"
	BLUE_COLOR   = "\033[94m"
	PURPLE_COLOR = "\033[95m"
	CYAN_COLOR   = "\033[96m"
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
}

func exec_cmd(cmd string) error {
	c := exec.Command("sh", "-ec", cmd)

	currDir, err := os.Getwd()
	if err != nil {
		return err
	}

	c.Dir = currDir
	c.Stdin = os.Stdin

	// TODO: log stdout and stderr to file (log file)
	// c.Stdout = os.Stdout
	// c.Stderr = os.Stderr

	// NOTE: store sucess and failed cmds (task) to database (sqlite)

	err = c.Run()
	if err != nil {
		return err
	}

	return nil
}

func (m *Manager) handleCmd(cmd []Cmd, cmd_type string) {
	if len(cmd) == 0 {
		fmt.Printf("[%sWARN%s] %s: no cmds to execute\n", YELLOW_COLOR, RESET_COLOR, cmd_type)
		return
	}

	fmt.Println("╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦")
	fmt.Printf("[%sSTARTING%s] %s\n", PURPLE_COLOR, RESET_COLOR, cmd_type)
	fmt.Println("╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩")
	for i := range len(cmd) {
		if cmd[i].Enable == nil {
			defaultEnable := true
			cmd[i].Enable = &defaultEnable
		}

		if *cmd[i].Enable == false {
			fmt.Printf("[%sSKIP%s] %s: %s\n", BLUE_COLOR, RESET_COLOR, cmd_type, cmd[i].Name)
			continue
		}

		if len(cmd[i].Cmds) == 0 {
			fmt.Printf("[%sWARN%s] %s: %s => no cmds to execute\n", YELLOW_COLOR, RESET_COLOR, cmd_type, cmd[i].Name)
			continue
		}

		cmds := strings.Join(cmd[i].Cmds, "\n")

		fmt.Printf("[EXECUTING] %s - %s\n", cmd_type, cmd[i].Name)
		err := exec_cmd(cmds)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[%sERROR%s] %s: %s => `%s`\n", RED_COLOR, RESET_COLOR, cmd_type, cmd[i].Name, strings.TrimSpace(cmds))
		}

		fmt.Printf("[%sDONE%s] %s: %s\n", GREEN_COLOR, RESET_COLOR, cmd_type, cmd[i].Name)
	}

	fmt.Println()
}

func (m *Manager) handlePkg() {
	if len(m.PkgCmd) == 0 {
		fmt.Printf("[%sWARN%s] PKG_CMD: no pkg_manager\n", YELLOW_COLOR, RESET_COLOR)
		return
	}

	for i := range len(m.PkgCmd) {
		if m.PkgCmd[i].Enable == nil {
			defaultEnable := true
			m.PkgCmd[i].Enable = &defaultEnable
		}

		if *m.PkgCmd[i].Enable == false {
			fmt.Printf("[%sSKIP%s] PKG_CMD: %s\n", BLUE_COLOR, RESET_COLOR, m.PkgCmd[i].Name)
			continue
		}

		if len(m.PkgCmd[i].Pkgs) == 0 {
			fmt.Printf("[%sWARN%s] PKG_CMD: %s => no packages to install\n", YELLOW_COLOR, RESET_COLOR, m.PkgCmd[i].Name)
			continue
		}

		fmt.Println("╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦╦")
		fmt.Printf("[%sSTARTING%s] PKG_CMD - %s\n", PURPLE_COLOR, RESET_COLOR, strings.ToUpper(m.PkgCmd[i].Name))
		fmt.Println("╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩╩")

		for _, pkg := range m.PkgCmd[i].Pkgs {
			cmd := fmt.Sprintf("%s %s", m.PkgCmd[i].Cmd, pkg)

			fmt.Println("―――――――――――――――――――――――――――――――――")
			fmt.Printf("[INSTALLING] %s: %s\n", m.PkgCmd[i].Name, pkg)
			err := exec_cmd(cmd)
			if err != nil {
				fmt.Fprintf(os.Stderr, "[ERROR] PKG_CMD: %s => `%s`\n", m.PkgCmd[i].Name, cmd)
				continue
			}

			fmt.Printf("[%sINSTALLED%s] PKG_CMD: %s => %s\n", GREEN_COLOR, RESET_COLOR, m.PkgCmd[i].Name, pkg)
			fmt.Println("―――――――――――――――――――――――――――――――――")
		}

		fmt.Println()
	}

	fmt.Println()
}

func (m *Manager) Run() {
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
