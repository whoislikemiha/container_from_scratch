# Container From Scratch

A simple Linux container implementation in Go, demonstrating the core technologies behind containerization: namespaces, cgroups, and chroot.


## What This Does

Creates isolated container environments using Linux kernel features:
- **Process isolation** - Container sees only its own processes 
- **Hostname isolation** - Custom hostname separate from host 
- **Filesystem isolation** - Separate root filesystem 
- **Resource limits** - Memory capped at ~1MB 

## Prerequisites

- Linux system with cgroups v2 (most modern distros)
- Go 1.16+
- Root privileges (required for namespaces)
- Ubuntu root filesystem at `./ubuntu_fs/`

### Setting Up ubuntu_fs

```bash
# Option 1: Using Docker
mkdir ubuntu_fs
docker export $(docker create ubuntu) | sudo tar -C ubuntu_fs -xf -

# Option 2: Manual minimal setup
mkdir -p ubuntu_fs/{bin,proc,mytemp,usr/bin,etc}
# Then copy necessary binaries
```

## Usage

```bash
# Run a shell inside the container
sudo go run main.go run /bin/bash

# Run a specific command
sudo go run main.go run /bin/ls
```

Inside the container, try:
```bash
hostname          # Shows "container"
ps aux            # Shows only container processes
cat /proc/self/cgroup  # Shows cgroup assignment
```

## How It Works

The program uses a **self-exec pattern** where the binary re-executes itself with different arguments. We do this because Linux namespaces can only be applied when creating a new process, not to an already-running one.

### 1. Parent Process (`run()`)
When you execute `sudo go run main.go run /bin/bash`:
- Re-executes itself via `/proc/self/exe` with the `init` argument
- The new process starts inside the isolated namespaces:
  - `CLONE_NEWPID` - Isolated process tree (container sees only its processes)
  - `CLONE_NEWUTS` - Separate hostname
  - `CLONE_NEWNS` - Isolated mounts

### 2. Container Init Process (`initContainer()`)
The re-executed process runs with the `init` argument and becomes PID 1 in the container:
- **Cgroups** (`configureCgroups()`): Creates unique cgroup with ~1MB memory limit
- **Hostname**: Sets hostname to "container"
- **Chroot**: Changes root to `ubuntu_fs/` directory
- **Mounts**: Sets up `/proc` and `tmpfs` filesystems with automatic cleanup
- **Execution**: Runs your command (e.g., `/bin/bash`) inside the isolated environment

### 3. Cleanup
- Uses `defer` to automatically unmount filesystems on exit
- Cgroups auto-cleaned by kernel when process exits


## Limitations

This is an educational project demonstrating core containerization concepts. 

Production containers like Docker also have:
- Network namespaces
- User namespaces (security)
- Layer filesystem (OverlayFS)
- Image management
- Volume mounting
- Much more...


## References

- [Linux Namespaces](https://man7.org/linux/man-pages/man7/namespaces.7.html)
- [Control Groups v2](https://www.kernel.org/doc/html/latest/admin-guide/cgroup-v2.html)
- [chroot](https://man7.org/linux/man-pages/man2/chroot.2.html)
