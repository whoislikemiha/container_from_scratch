package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

func main() {
	switch os.Args[1] {
	case "run":
		run()
	case "init":
		initContainer()
	default:
		log.Fatal("Unknown command, Use 'go run main.go run <command_name>', ie. 'run /bin/bash'.")
	}

}

func run() {
	log.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())

	// /proc directory has information on all running processes
	cmd := exec.Command("/proc/self/exe", append([]string{"init"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Cloneflags setup for linux
	// CLONE_NEWUTS - namespace to isolate hostname
	// CLONE_NEWPID - namespace to isolate processes
	// CLONE_NEWNS - namespace to isolate mounts
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
	}

	handle(cmd.Run())
}

func initContainer() {
	log.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())

	configureCgroups()

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	handle(syscall.Sethostname([]byte("container")))
	handle(syscall.Chroot("./ubuntu_fs"))
	handle(os.Chdir("/"))

	// Mount /proc for the container to has separate processes, checked with running 'ps'.
	handle(syscall.Mount("proc", "proc", "proc", 0, ""))
	defer syscall.Unmount("proc", 0)

	// Mount a temporary filesystem
	handle(syscall.Mount("tmpfs", "mytemp", "tmpfs", 0, ""))
	defer syscall.Unmount("mytemp", 0)

	handle(cmd.Run())

}

func configureCgroups() {
	// cgroup v2 location (unified hierarchy)
	cgroups := "/sys/fs/cgroup/"

	container := filepath.Join(cgroups, fmt.Sprintf("container_%d", time.Now().UnixNano()))
	os.Mkdir(container, 0755)

	// Enable memory controller for child cgroups
	handle(os.WriteFile(filepath.Join(cgroups, "cgroup.subtree_control"), []byte("+memory"), 0644))

	// Limit memory to ~1MB
	handle(os.WriteFile(filepath.Join(container, "memory.max"), []byte("1000000"), 0644))

	pid := strconv.Itoa(os.Getpid())
	// Add current process to cgroup; child processes will inherit membership
	handle(os.WriteFile(filepath.Join(container, "cgroup.procs"), []byte(pid), 0644))
}

func handle(err error) {
	if err != nil {
		panic(err)
	}
}
