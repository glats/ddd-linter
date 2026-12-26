package shellbad

import "os/exec" // want `\[deny-imports\] no external processes`

func Run() *exec.Cmd { return exec.Command("ls") }
