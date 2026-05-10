package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

func main() {
	debug := flag.Bool("debug", false, "print debug data")
	fg := flag.Bool("fg", false, "stay in foreground")
	flag.Parse()

	daemonPipe := os.Getenv("_ZIPFS_DAEMON_PIPE")
	if !*fg && daemonPipe == "" {
		// Parent process: start the child and wait for signal
		executable, err := os.Executable()
		if err != nil {
			log.Fatal(err)
		}

		r, w, err := os.Pipe()
		if err != nil {
			log.Fatal(err)
		}

		attr := &os.ProcAttr{
			Dir:   ".",
			Env:   append(os.Environ(), "_ZIPFS_DAEMON_PIPE=3"),
			Files: []*os.File{os.Stdin, os.Stdout, os.Stderr, w},
			Sys: &syscall.SysProcAttr{
				Setsid: true,
			},
		}

		process, err := os.StartProcess(executable, os.Args, attr)
		if err != nil {
			log.Fatal(err)
		}
		w.Close()

		// Wait for child to signal success or failure
		buf := make([]byte, 1024)
		n, _ := r.Read(buf)
		if n > 0 {
			msg := string(buf[:n])
			if msg == "OK" {
				os.Exit(0)
			} else {
				fmt.Fprintf(os.Stderr, "Mount failed: %s\n", msg)
				os.Exit(1)
			}
		}

		// If we get here, child closed pipe without sending anything (likely crashed)
		process.Wait()
		os.Exit(1)
	}

	// Child process or foreground mode
	var pipeWrite *os.File
	if daemonPipe != "" {
		pipeWrite = os.NewFile(3, "pipe")
		// Redirect output to /dev/null if daemonized
		if f, err := os.OpenFile(os.DevNull, os.O_RDWR, 0); err == nil {
			syscall.Dup2(int(f.Fd()), int(os.Stdin.Fd()))
			syscall.Dup2(int(f.Fd()), int(os.Stdout.Fd()))
			syscall.Dup2(int(f.Fd()), int(os.Stderr.Fd()))
		}
	}
	if flag.NArg() < 2 {
		fmt.Printf("Usage:\n  %s [options] ZIP-FILE MOUNT-POINT\n", os.Args[0])
		os.Exit(2)
	}

	zipPath := flag.Arg(0)
	mountPoint := flag.Arg(1)

	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		log.Fatal(err)
	}
	// We keep the reader open for the duration of the mount.
	defer reader.Close()

	root := &ZipRoot{
		zr: &reader.Reader,
	}

	opts := &fs.Options{
		MountOptions: fuse.MountOptions{
			Debug:  *debug,
			FsName: "zipfs",
			Name:   "zipfs",
		},
	}
	
	// The tree will be populated in root.OnAdd when the filesystem is mounted.

	server, err := fs.Mount(mountPoint, root, opts)
	if err != nil {
		if pipeWrite != nil {
			fmt.Fprintf(pipeWrite, "%v", err)
		}
		log.Fatalf("Mount fail: %v\n", err)
	}

	if pipeWrite != nil {
		fmt.Fprint(pipeWrite, "OK")
		pipeWrite.Close()
	}
	
	log.Printf("Mounted %s on %s", zipPath, mountPoint)

	// Handle signals for clean unmount.
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		log.Printf("Received signal, unmounting...")
		err := server.Unmount()
		if err != nil {
			log.Printf("Unmount failed: %v", err)
		}
	}()

	server.Wait()
	log.Printf("Exiting.")
}
