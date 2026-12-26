package poppler

import "os/exec"

func Run() *exec.Cmd { return exec.Command("pdftotext") }
