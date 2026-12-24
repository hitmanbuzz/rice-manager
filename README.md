# Rice Manager

This is linux dotfile/rice managing program<br>
It is use for installing `packages` and execute shell commands

## Build

Requirement: `Make`

```
make build
```

## Usage:

You can check out `test_config.yaml` for format on how to write your own config

```
rice_manager <config-yaml-file>
```

## Guide

### Package

It will use the package manager you put on the config<br>
For example, on `Arch` pacman is the package manager so we put the prefix (without the package name) command for the pacman<br>
`sudo pacman -S --needed --noconfirm`

And the program will insert the `package` name to the suffix (front) and will result in this format:<br>
`sudo pacman -S --needed --noconfirm <package>`

You can put any package manager name as long it exists on your system<br>
Like `apt`, `pacman`, `flatpak`, etc but you need to make sure you put a correct `prefix` command allowed by the package manager

### Pre and Post

There is also `pre_cmd` and `post_cmd` which will execute in this form:

`pre_cmd`: execute before `pkg_cmd`<br>
`post_cmd`: execute after `pkg_cmd`

So, with this you can execute certain commands before or after installing packages

Both `pre_cmd` and `post_cmd` have same format of array structures<br>
And each structure has multiple `cmds` which all make a task<br>
Those `cmds` are join before executing by the program

example: `cd /tmp`, `mkdir dumb`

The above 2 `cmds` will not execute separetely but join so it will first go to dir `/tmp` then create a dir call `dumb` in it.

### NOTE:

By default, `enable` field on these 3 will be `true` even if you remove that field<br>
You need to explicity put `false` to mark it as false
